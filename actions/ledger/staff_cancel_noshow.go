package ledger

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions/core"
	"app/models"
)

var (
	ErrReasonRequired    = errors.New("Enter a reason when waiving a policy fee.")
	ErrPolicyFeeChanged  = errors.New("The policy fee changed since you opened this form. Review the new fee and try again.")
	ErrArrivalNotReached = errors.New("A stay can only be marked no-show on or after its arrival date.")
)

type StaffCancelInput struct {
	DoNotCharge    bool
	Reason         string
	ExpectedFee    *numeric.Decimal
	RemoveAddOns   bool
	RefundCredit   bool
	IdempotencyKey string
}

type StaffNoShowInput struct {
	DoNotCharge  bool
	Reason       string
	ExpectedFee  *numeric.Decimal
	RemoveAddOns bool
}

type StaffCancelResult struct {
	Stay     models.Stay
	Fee      numeric.Decimal
	FeeGross numeric.Decimal
	Refunded numeric.Decimal
}

type staffCancelOutcome struct {
	result StaffCancelResult
	folio  models.Folio
	online []reservedOnlineRefund
}

// CancelStay cancels a confirmed stay, posts any policy cancellation fee as an immutable ledger line,
// optionally removes unposted add-ons, releases unit assignments, and optionally refunds remaining folio credit.
func CancelStay(ctx context.Context, prop *models.Property, actor *models.User, stayID int64, input StaffCancelInput) (StaffCancelResult, error) {
	outcome, err := db.TransactionValue(ctx, func(ctx context.Context) (staffCancelOutcome, error) {
		return cancelStayTx(ctx, prop, actor, stayID, input)
	})
	if err != nil {
		return StaffCancelResult{}, err
	}
	dispatchPostStayTransitionEffects(ctx, prop, actor, outcome.result.Stay, models.StayCancelled)
	for _, r := range outcome.online {
		if _, err := SubmitOnlineRefund(ctx, prop, actor, r.refund, r.gateway, outcome.folio); err != nil {
			return outcome.result, err
		}
	}
	return outcome.result, nil
}

func cancelStayTx(ctx context.Context, prop *models.Property, actor *models.User, stayID int64, input StaffCancelInput) (staffCancelOutcome, error) {
	stay, err := LockStay(ctx, prop.ID, stayID)
	if err != nil {
		return staffCancelOutcome{}, err
	}
	if !stay.Status.CanTransitionTo(models.StayCancelled) {
		return staffCancelOutcome{}, ErrStayTransitionInvalid
	}
	if err := EnsureBusinessDateOpen(ctx, prop.ID, prop.BusinessDate); err != nil {
		return staffCancelOutcome{}, err
	}
	reason := strings.TrimSpace(input.Reason)
	if input.DoNotCharge && reason == "" {
		return staffCancelOutcome{}, ErrReasonRequired
	}
	fee, withinFree, err := StayCancellationFee(ctx, prop, stay)
	if err != nil {
		return staffCancelOutcome{}, err
	}
	postsFee := !input.DoNotCharge && fee.Sign() > 0
	if postsFee && input.ExpectedFee != nil && !input.ExpectedFee.Equal(fee) {
		return staffCancelOutcome{}, ErrPolicyFeeChanged
	}
	var feeLineID *int64
	feeGross := numeric.FromInt(0).Round(2)
	if postsFee {
		_, line, gross, err := PostUnitPolicyFeeTx(ctx, prop, actor, stay, cancelFeeCode, "Cancellation fee", "cancel", fee)
		if err != nil {
			return staffCancelOutcome{}, err
		}
		feeLineID, feeGross = &line.ID, gross
	}
	removedAddOns, err := removeUnpostedStayAddOnsTx(ctx, stay.ID, input.RemoveAddOns)
	if err != nil {
		return staffCancelOutcome{}, err
	}
	releasedUnit, err := releaseStayUnitTx(ctx, &stay)
	if err != nil {
		return staffCancelOutcome{}, err
	}
	now := date.Now(ctx)
	stay.Status, stay.CancelledAt = models.StayCancelled, &now
	if err := model.Save(ctx, &stay); err != nil {
		return staffCancelOutcome{}, err
	}
	if err := CancelEndedStayFacilityBookingsTx(ctx, prop, actor, stay.ID); err != nil {
		return staffCancelOutcome{}, err
	}
	refundFolio, refunded, online, err := refundCancelledStayCreditTx(ctx, prop, actor, stay.ID, input, reason)
	if err != nil {
		return staffCancelOutcome{}, err
	}
	if err := RecordBookingWebhook(ctx, prop, stay, models.WebhookBookingCancelled); err != nil {
		return staffCancelOutcome{}, err
	}
	err = core.LogActivity(ctx, &prop.ID, actor, "reservation.unit_cancelled", "stay", stay.ID, map[string]any{
		"fee": fee.String(), "fee_gross": feeGross.String(), "fee_folio_line_id": feeLineID,
		"did_not_charge": input.DoNotCharge, "within_free_window": withinFree, "reason": reason,
		"refunded": refunded.String(), "removed_add_on_ids": removedAddOns, "released_unit_id": releasedUnit,
		"business_date": prop.BusinessDate.String(),
	})
	return staffCancelOutcome{
		result: StaffCancelResult{Stay: stay, Fee: fee, FeeGross: feeGross, Refunded: refunded},
		folio:  refundFolio, online: online,
	}, err
}

// MarkStayNoShow marks a confirmed stay on or after its arrival date as no-show, posts any no-show policy fee,
// optionally removes unposted add-ons, and releases unit assignments.
func MarkStayNoShow(ctx context.Context, prop *models.Property, actor *models.User, stayID int64, input StaffNoShowInput) (StaffCancelResult, error) {
	result, err := db.TransactionValue(ctx, func(ctx context.Context) (StaffCancelResult, error) {
		return markStayNoShowTx(ctx, prop, actor, stayID, input)
	})
	if err != nil {
		return StaffCancelResult{}, err
	}
	dispatchPostStayTransitionEffects(ctx, prop, actor, result.Stay, models.StayNoShow)
	return result, nil
}

func markStayNoShowTx(ctx context.Context, prop *models.Property, actor *models.User, stayID int64, input StaffNoShowInput) (StaffCancelResult, error) {
	stay, err := LockStay(ctx, prop.ID, stayID)
	if err != nil {
		return StaffCancelResult{}, err
	}
	if !stay.Status.CanTransitionTo(models.StayNoShow) {
		return StaffCancelResult{}, ErrStayTransitionInvalid
	}
	if err := EnsureBusinessDateOpen(ctx, prop.ID, prop.BusinessDate); err != nil {
		return StaffCancelResult{}, err
	}
	if prop.BusinessDate.Before(stay.ArrivalDate) {
		return StaffCancelResult{}, ErrArrivalNotReached
	}
	reason := strings.TrimSpace(input.Reason)
	if input.DoNotCharge && reason == "" {
		return StaffCancelResult{}, ErrReasonRequired
	}
	fee, err := StayNoShowFee(ctx, prop.ID, stay.ID)
	if err != nil {
		return StaffCancelResult{}, err
	}
	postsFee := !input.DoNotCharge && fee.Sign() > 0
	if postsFee && input.ExpectedFee != nil && !input.ExpectedFee.Equal(fee) {
		return StaffCancelResult{}, ErrPolicyFeeChanged
	}
	var feeLineID *int64
	feeGross := numeric.FromInt(0).Round(2)
	if postsFee {
		_, line, gross, err := PostUnitPolicyFeeTx(ctx, prop, actor, stay, noShowFeeCode, "No-show fee", "no_show", fee)
		if err != nil {
			return StaffCancelResult{}, err
		}
		feeLineID, feeGross = &line.ID, gross
	}
	removedAddOns, err := removeUnpostedStayAddOnsTx(ctx, stay.ID, input.RemoveAddOns)
	if err != nil {
		return StaffCancelResult{}, err
	}
	releasedUnit, err := releaseStayUnitTx(ctx, &stay)
	if err != nil {
		return StaffCancelResult{}, err
	}
	stay.Status = models.StayNoShow
	if err := model.Save(ctx, &stay); err != nil {
		return StaffCancelResult{}, err
	}
	if err := CancelEndedStayFacilityBookingsTx(ctx, prop, actor, stay.ID); err != nil {
		return StaffCancelResult{}, err
	}
	if err := RecordBookingWebhook(ctx, prop, stay, models.WebhookBookingNoShow); err != nil {
		return StaffCancelResult{}, err
	}
	err = core.LogActivity(ctx, &prop.ID, actor, "reservation.unit_no_show", "stay", stay.ID, map[string]any{
		"fee": fee.String(), "fee_gross": feeGross.String(), "fee_folio_line_id": feeLineID,
		"did_not_charge": input.DoNotCharge, "reason": reason,
		"removed_add_on_ids": removedAddOns, "released_unit_id": releasedUnit,
		"business_date": prop.BusinessDate.String(),
	})
	return StaffCancelResult{Stay: stay, Fee: fee, FeeGross: feeGross}, err
}

func refundCancelledStayCreditTx(ctx context.Context, prop *models.Property, actor *models.User, stayID int64, input StaffCancelInput, reason string) (models.Folio, numeric.Decimal, []reservedOnlineRefund, error) {
	zero := numeric.FromInt(0).Round(2)
	if !input.RefundCredit {
		return models.Folio{}, zero, nil, nil
	}
	folio, err := lockActiveFolio(ctx, prop.ID, stayID)
	if db.IsNotFound(err) || (err == nil && folio.Status != models.FolioOpen) {
		return models.Folio{}, zero, nil, nil
	}
	if err != nil {
		return models.Folio{}, zero, nil, err
	}
	balance, err := FolioBalance(ctx, folio.ID)
	if err != nil || balance.Sign() >= 0 {
		return folio, zero, nil, err
	}
	credit := balance.Neg().Round(2)
	refundable, err := totalRefundableHeldTx(ctx, prop.ID, folio.ID)
	if err != nil || refundable.Sign() <= 0 {
		return folio, zero, nil, err
	}
	toRefund := credit
	if refundable.Cmp(toRefund) < 0 {
		toRefund = refundable
	}
	pool, err := creditRefundPool(ctx, prop.ID, folio.ID, toRefund)
	if err != nil {
		return folio, zero, nil, err
	}
	key := strings.TrimSpace(input.IdempotencyKey)
	if key == "" {
		key = fmt.Sprintf("cancel-refund:%d:%s", stayID, core.RandomHexToken(6))
	}
	refundReason := reason
	if refundReason == "" {
		refundReason = "Booking cancelled"
	}
	online, err := refundCreditParts(ctx, prop, actor, folio, pool, RefundPaymentInput{
		Amount: toRefund, Reason: &refundReason, IdempotencyKey: key,
	})
	return folio, toRefund, online, err
}

func totalRefundableHeldTx(ctx context.Context, propertyID, folioID int64) (numeric.Decimal, error) {
	payments, err := db.Select[models.Payment](ctx, `
		select * from payments where property_id = ? and folio_id = ? and refund_of_id is null and status = ?
	`, propertyID, folioID, models.PaymentCompleted)
	if err != nil {
		return numeric.Decimal{}, err
	}
	total := numeric.FromInt(0).Round(2)
	for _, p := range payments {
		avail, err := RemainingRefundableAmountTx(ctx, p)
		if err != nil {
			return numeric.Decimal{}, err
		}
		if avail.Sign() > 0 {
			total = total.Add(avail)
		}
	}
	return total.Round(2), nil
}

func removeUnpostedStayAddOnsTx(ctx context.Context, stayID int64, remove bool) ([]int64, error) {
	if !remove {
		return []int64{}, nil
	}
	return db.Select[int64](ctx, "delete from stay_add_ons where stay_id = ? and folio_line_id is null returning id", stayID)
}

func releaseStayUnitTx(ctx context.Context, stay *models.Stay) (*int64, error) {
	released := stay.UnitID
	if stay.IsDayUse() {
		return released, nil
	}
	stay.UnitID = nil
	stay.BedID = nil
	_, err := db.Exec(ctx, "update stay_nights set unit_id = null, bed_id = null where stay_id = ?", stay.ID)
	return released, err
}
