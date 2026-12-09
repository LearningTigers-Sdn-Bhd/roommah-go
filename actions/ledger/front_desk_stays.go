package ledger

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions/core"
	"app/actions/housekeeping"
	"app/events"
	"app/models"
)

var (
	ErrUndoCheckInTooLate = errors.New("Check-in can only be undone during the same business date before night audit runs.")
	ErrNightAlreadyPosted = errors.New("Cannot undo check-in or remove nights that have already been posted.")
	ErrCheckOutNotEarly   = errors.New("This stay is not departing early; use regular check-out instead.")
	ErrArrivedToday       = errors.New("Cannot check out early on the arrival date; undo check-in instead.")
)

type EarlyCheckOutInput struct {
	DoNotCharge    bool
	Reason         string
	ExpectedFee    *numeric.Decimal
	RefundCredit   bool
	IdempotencyKey string
}

type EarlyCheckOutResult struct {
	Stay              models.Stay
	PreviousDeparture date.Date
	Fee               numeric.Decimal
	FeeGross          numeric.Decimal
	Refunded          numeric.Decimal
}

type earlyCheckOutOutcome struct {
	result EarlyCheckOutResult
	folio  models.Folio
	online []reservedOnlineRefund
}

// UndoCheckIn reverts a checked-in stay to confirmed during the same open business date before any night is posted.
func UndoCheckIn(ctx context.Context, prop *models.Property, actor *models.User, stayID int64, reason string) (models.Stay, error) {
	reason = strings.TrimSpace(reason)
	if reason == "" {
		return models.Stay{}, ErrReasonRequired
	}
	stay, err := db.TransactionValue(ctx, func(ctx context.Context) (models.Stay, error) {
		return undoCheckInTx(ctx, prop, actor, stayID, reason)
	})
	if err != nil {
		return models.Stay{}, err
	}
	_ = event.Dispatch(ctx, events.StayPasscodeSyncNeeded{PropertyID: prop.ID, StayID: stay.ID})
	return stay, nil
}

func undoCheckInTx(ctx context.Context, prop *models.Property, actor *models.User, stayID int64, reason string) (models.Stay, error) {
	stay, err := LockStay(ctx, prop.ID, stayID)
	if err != nil {
		return models.Stay{}, err
	}
	if stay.IsDayUse() {
		return models.Stay{}, ErrDayUseAction
	}
	if stay.Status != models.StayCheckedIn {
		return models.Stay{}, ErrStayTransitionInvalid
	}
	if err := EnsureBusinessDateOpen(ctx, prop.ID, prop.BusinessDate); err != nil {
		return models.Stay{}, err
	}
	bizDate, err := model.Query[models.BusinessDate]().WhereEq("property_id", prop.ID).WhereEq("date", prop.BusinessDate).First(ctx)
	if err != nil && !db.IsNotFound(err) {
		return models.Stay{}, err
	}
	if stay.CheckedInAt == nil || (err == nil && stay.CheckedInAt.Before(bizDate.OpenedAt)) {
		return models.Stay{}, ErrUndoCheckInTooLate
	}
	posted, err := db.SelectOne[bool](ctx, `
		select exists(
			select 1 from stay_nights sn
			join folio_lines fl on (fl.idempotency_key = 'night:' || sn.id or fl.idempotency_key like 'night:' || sn.id || ':%')
			where sn.stay_id = ?
		)
	`, stay.ID)
	if err != nil {
		return models.Stay{}, err
	}
	if posted {
		return models.Stay{}, ErrNightAlreadyPosted
	}
	checkedInAt := stay.CheckedInAt
	stay.Status, stay.CheckedInAt = models.StayConfirmed, nil
	stay.KioskCheckedInByID, stay.KioskCheckedInAt = nil, nil
	if err := model.Save(ctx, &stay); err != nil {
		return models.Stay{}, err
	}
	return stay, core.LogActivity(ctx, &prop.ID, actor, "reservation.unit_check_in_undone", "stay", stay.ID, map[string]any{
		"reason": reason, "checked_in_at": checkedInAt, "business_date": prop.BusinessDate.String(),
	})
}

// EarlyCheckOutStay shortens a checked-in stay to the current business date, posts any early departure fee,
// removes unused nights and future unposted add-ons, settles/closes the unit folio, and checks the stay out in one transaction.
func EarlyCheckOutStay(ctx context.Context, prop *models.Property, actor *models.User, stayID int64, input EarlyCheckOutInput) (EarlyCheckOutResult, error) {
	outcome, err := db.TransactionValue(ctx, func(ctx context.Context) (earlyCheckOutOutcome, error) {
		return earlyCheckOutStayTx(ctx, prop, actor, stayID, input)
	})
	if err != nil {
		return EarlyCheckOutResult{}, err
	}
	stay := outcome.result.Stay
	dispatchPostStayTransitionEffects(ctx, prop, actor, stay, models.StayCheckedOut)
	if outcome.result.PreviousDeparture.After(stay.DepartureDate) {
		_ = event.Dispatch(ctx, events.ChannelARIDirty{
			PropertyID: prop.ID, UnitTypeID: stay.UnitTypeID, Kind: models.ARIKindAvailability,
			From: stay.DepartureDate, To: outcome.result.PreviousDeparture.AddDays(-1),
		})
	}
	for _, r := range outcome.online {
		if _, err := SubmitOnlineRefund(ctx, prop, actor, r.refund, r.gateway, outcome.folio); err != nil {
			return outcome.result, err
		}
	}
	return outcome.result, nil
}

func earlyCheckOutStayTx(ctx context.Context, prop *models.Property, actor *models.User, stayID int64, input EarlyCheckOutInput) (earlyCheckOutOutcome, error) {
	stay, err := LockStay(ctx, prop.ID, stayID)
	if err != nil {
		return earlyCheckOutOutcome{}, err
	}
	newDeparture := prop.BusinessDate
	if err := validateEarlyCheckOutTx(ctx, prop, stay, newDeparture, input); err != nil {
		return earlyCheckOutOutcome{}, err
	}
	fee, err := StayEarlyDepartureFee(ctx, prop.ID, stay.ID, newDeparture)
	if err != nil {
		return earlyCheckOutOutcome{}, err
	}
	feeGross, feeLineID, err := applyEarlyDepartureFeeTx(ctx, prop, actor, stay, fee, input)
	if err != nil {
		return earlyCheckOutOutcome{}, err
	}
	if err := trimUnusedNightsAndAddOnsTx(ctx, stay.ID, newDeparture); err != nil {
		return earlyCheckOutOutcome{}, err
	}
	prevDeparture := stay.DepartureDate
	now := date.Now(ctx)
	stay.DepartureDate, stay.Status, stay.CheckedOutAt = newDeparture, models.StayCheckedOut, &now
	if err := model.Save(ctx, &stay); err != nil {
		return earlyCheckOutOutcome{}, err
	}
	folio, refunded, online, err := settleEarlyCheckOutFolioTx(ctx, prop, actor, stay, input)
	if err != nil {
		return earlyCheckOutOutcome{}, err
	}
	if err := housekeeping.CreateTurnoverTaskFromCheckout(ctx, prop, stay); err != nil {
		return earlyCheckOutOutcome{}, err
	}
	if err := recordStayTransitionWebhook(ctx, prop, stay, models.StayCheckedOut); err != nil {
		return earlyCheckOutOutcome{}, err
	}
	err = core.LogActivity(ctx, &prop.ID, actor, "reservation.unit_early_checked_out", "stay", stay.ID, map[string]any{
		"previous_departure": prevDeparture.String(), "new_departure": newDeparture.String(),
		"fee": fee.String(), "fee_gross": feeGross.String(), "fee_folio_line_id": feeLineID,
		"did_not_charge": input.DoNotCharge, "reason": strings.TrimSpace(input.Reason),
		"refunded": refunded.String(), "business_date": prop.BusinessDate.String(),
	})
	return earlyCheckOutOutcome{
		result: EarlyCheckOutResult{
			Stay: stay, PreviousDeparture: prevDeparture, Fee: fee, FeeGross: feeGross, Refunded: refunded,
		},
		folio: folio, online: online,
	}, err
}

func validateEarlyCheckOutTx(ctx context.Context, prop *models.Property, stay models.Stay, newDeparture date.Date, input EarlyCheckOutInput) error {
	if stay.IsDayUse() {
		return ErrDayUseAction
	}
	if stay.Status != models.StayCheckedIn {
		return ErrStayTransitionInvalid
	}
	if err := EnsureBusinessDateOpen(ctx, prop.ID, prop.BusinessDate); err != nil {
		return err
	}
	if !newDeparture.Before(stay.DepartureDate) {
		return ErrCheckOutNotEarly
	}
	if !newDeparture.After(stay.ArrivalDate) {
		return ErrArrivedToday
	}
	if input.DoNotCharge && strings.TrimSpace(input.Reason) == "" {
		return ErrReasonRequired
	}
	postedUnused, err := db.SelectOne[bool](ctx, `
		select exists(
			select 1 from stay_nights sn
			join folio_lines fl on fl.idempotency_key = 'night:' || sn.id
			where sn.stay_id = ? and sn.date >= ?
		)
	`, stay.ID, newDeparture)
	if err != nil {
		return err
	}
	if postedUnused {
		return ErrNightAlreadyPosted
	}
	return nil
}

func applyEarlyDepartureFeeTx(ctx context.Context, prop *models.Property, actor *models.User, stay models.Stay, fee numeric.Decimal, input EarlyCheckOutInput) (numeric.Decimal, *int64, error) {
	zero := numeric.FromInt(0).Round(2)
	if input.DoNotCharge || fee.Sign() <= 0 {
		return zero, nil, nil
	}
	if input.ExpectedFee != nil && !input.ExpectedFee.Equal(fee) {
		return zero, nil, ErrPolicyFeeChanged
	}
	_, line, gross, err := PostUnitPolicyFeeTx(ctx, prop, actor, stay, earlyDepartureFeeCode, "Early departure fee", "early_departure", fee)
	if err != nil {
		return zero, nil, err
	}
	return gross, &line.ID, nil
}

func trimUnusedNightsAndAddOnsTx(ctx context.Context, stayID int64, newDeparture date.Date) error {
	if _, err := db.Exec(ctx, "delete from stay_nights where stay_id = ? and date >= ?", stayID, newDeparture); err != nil {
		return err
	}
	_, err := db.Exec(ctx, "delete from stay_add_ons where stay_id = ? and folio_line_id is null and service_date >= ?", stayID, newDeparture)
	return err
}

func settleEarlyCheckOutFolioTx(ctx context.Context, prop *models.Property, actor *models.User, stay models.Stay, input EarlyCheckOutInput) (models.Folio, numeric.Decimal, []reservedOnlineRefund, error) {
	zero := numeric.FromInt(0).Round(2)
	folio, err := lockActiveFolio(ctx, prop.ID, stay.ID)
	if db.IsNotFound(err) {
		return models.Folio{}, zero, nil, nil
	}
	if err != nil {
		return models.Folio{}, zero, nil, err
	}
	var refunded numeric.Decimal
	var online []reservedOnlineRefund
	if input.RefundCredit && folio.Status == models.FolioOpen {
		cancelInput := StaffCancelInput{RefundCredit: true, IdempotencyKey: input.IdempotencyKey}
		reason := strings.TrimSpace(input.Reason)
		if reason == "" {
			reason = "Early check-out"
		}
		_, refunded, online, err = refundCancelledStayCreditTx(ctx, prop, actor, stay.ID, cancelInput, reason)
		if err != nil {
			return folio, zero, nil, err
		}
	}
	balance, err := FolioBalance(ctx, folio.ID)
	if err != nil {
		return folio, zero, nil, err
	}
	if !balance.IsZero() {
		return folio, zero, nil, fmt.Errorf("%w (%s %s)", ErrBalanceNotZero, prop.Currency, balance.Round(2))
	}
	if folio.Status == models.FolioOpen && actor != nil {
		if err := closeSettledUnitFolioTx(ctx, prop, actor, folio); err != nil {
			return folio, zero, nil, err
		}
	}
	return folio, refunded, online, nil
}
