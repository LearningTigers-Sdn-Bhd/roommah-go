package ledger

import (
	"context"
	"errors"
	"fmt"

	"go.laravel.com/date"
	"go.laravel.com/model"

	"app/actions/core"
	"app/actions/inventory"
	"app/models"
)

var (
	ErrDayUseAuditPending = errors.New("Run the night audit before recording today's day use.")
	ErrDayUseWalkInDate   = errors.New("A day-use walk-in must use today's date.")
	ErrDayUseWalkInStatus = errors.New("Choose Still in house or Already checked out for a day-use walk-in.")
)

type DayUseWalkIn struct {
	Status           models.StayStatus
	EndTime          string
	PaymentMethodID  *int64
	PaymentReference *string
}

func prepareStaffDayUse(ctx context.Context, prop *models.Property, plan models.RatePlan, input CreateStayInput) (dayUseBooking, error) {
	walkIn := input.DayUseWalkIn
	if walkIn == nil {
		return prepareDayUse(ctx, prop, plan, input, "", false)
	}
	now := date.Now(ctx).In(core.PropertyLocation(ctx, prop.ID))
	today := core.PropertyToday(ctx, prop.ID)
	if today != prop.BusinessDate {
		return dayUseBooking{}, ErrDayUseAuditPending
	}
	if input.ArrivalDate != today {
		return dayUseBooking{}, ErrDayUseWalkInDate
	}
	if walkIn.Status != models.StayCheckedIn && walkIn.Status != models.StayCheckedOut {
		return dayUseBooking{}, ErrDayUseWalkInStatus
	}
	start, err := inventory.ParseLocalClock(input.StartTime)
	if err != nil {
		return dayUseBooking{}, inventory.ErrDayUseTimes
	}
	minutes := now.Hour()*60 + now.Minute()
	if walkIn.Status == models.StayCheckedOut {
		end, err := inventory.ParseLocalClock(walkIn.EndTime)
		if err != nil || end > minutes {
			return dayUseBooking{}, ErrDayUseEnd
		}
		return prepareDayUse(ctx, prop, plan, input, walkIn.EndTime, true)
	}
	return prepareDayUse(ctx, prop, plan, input, "", start < minutes)
}

func completeDayUseWalkInTx(ctx context.Context, prop *models.Property, actor *models.User, stay models.Stay, walkIn DayUseWalkIn) (models.Stay, error) {
	var err error
	stay, err = transitionStayStatusTx(ctx, prop, actor, stay.ID, models.StayCheckedIn, nil)
	if err != nil {
		return stay, err
	}
	start := dayUseTimestamp(ctx, prop.ID, stay.ArrivalDate, *stay.DayUseStart)
	if start.Before(*stay.CheckedInAt) {
		stay.CheckedInAt = &start
		if err := model.Save(ctx, &stay); err != nil {
			return stay, err
		}
	}
	if walkIn.Status == models.StayCheckedIn {
		return stay, nil
	}
	if err := collectDayUseWalkInPaymentTx(ctx, prop, actor, stay, walkIn); err != nil {
		return stay, err
	}
	end, _ := inventory.ParseLocalClock(walkIn.EndTime)
	departure := dayUseTimestamp(ctx, prop.ID, stay.ArrivalDate, end)
	stay.Status, stay.CheckedOutAt = models.StayCheckedOut, &departure
	setDayUseVacated(&stay, stay.ArrivalDate, end)
	if err := model.Save(ctx, &stay); err != nil {
		return stay, err
	}
	if err := runStayTransitionSideEffectsTx(ctx, prop, actor, stay, models.StayCheckedOut); err != nil {
		return stay, err
	}
	return stay, core.LogActivity(ctx, &prop.ID, actor, "reservation.status_changed", "stay", stay.ID,
		map[string]any{"from": models.StayCheckedIn, "to": models.StayCheckedOut, "as_of": departure})
}

func collectDayUseWalkInPaymentTx(ctx context.Context, prop *models.Property, actor *models.User, stay models.Stay, walkIn DayUseWalkIn) error {
	folio, err := FindOrCreateFolio(ctx, prop, &stay)
	if err != nil {
		return err
	}
	balance, err := FolioBalance(ctx, folio.ID)
	if err != nil || balance.IsZero() {
		return err
	}
	input := RecordPaymentInput{
		PaymentMethodID: walkIn.PaymentMethodID, Purpose: models.PurposeSettlement, Amount: balance,
		Reference: walkIn.PaymentReference, IdempotencyKey: fmt.Sprintf("dayuse-walk-in:%d", stay.ID),
	}
	method, kind, label, err := resolvePaymentMethod(ctx, prop.ID, input)
	if err != nil {
		return err
	}
	quote, err := QuotePayment(ctx, prop, method, balance)
	if err != nil {
		return err
	}
	if _, err := WritePaymentLedger(ctx, prop, actor, folio, stay.ID, method, kind, label, quote, input,
		prop.BusinessDate, "payment:"+input.IdempotencyKey); err != nil {
		return err
	}
	balance, err = FolioBalance(ctx, folio.ID)
	if err != nil {
		return err
	}
	if !balance.IsZero() {
		return ErrBalanceNotZero
	}
	return nil
}
