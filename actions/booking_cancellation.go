package actions

import (
	"context"
	"errors"
	"fmt"

	"go.laravel.com/db"
	"go.laravel.com/numeric"

	"app/actions/core"
	"app/actions/ledger"
	"app/models"
	"app/notifications"
)

var (
	ErrBookingContactProperty  = errors.New("This booking cannot be cancelled online. Contact the property for help.")
	ErrBookingRefundAttention  = errors.New("Your booking is cancelled. Contact the property for an update on your refund.")
	ErrBookingAlreadyCancelled = errors.New("This booking is already cancelled. Contact the property with any refund questions.")
)

type BookingCancellation struct {
	Fee    numeric.Decimal `json:"fee"`
	Refund numeric.Decimal `json:"refund"`
}

type BookingRefundChanged struct{ Cancellation BookingCancellation }

func (e *BookingRefundChanged) Error() string {
	return "Your refund amount has changed. Review it before confirming cancellation."
}

type bookingCancellationSettlement struct {
	refund  models.GatewayRefund
	preview BookingCancellation
}

func CancelDirectBooking(ctx context.Context, prop *models.Property, hold models.BookingHold, expected numeric.Decimal) (BookingCancellation, error) {
	settlement, err := db.TransactionValue(ctx, func(ctx context.Context) (bookingCancellationSettlement, error) {
		return cancelDirectBookingTx(ctx, prop, hold, expected)
	})
	if err != nil {
		return settlement.preview, err
	}
	if settlement.refund.ID != 0 {
		err := SubmitBookingRefund(ctx, settlement.refund.PropertyID, settlement.refund.ID)
		if err != nil {
			return settlement.preview, errors.Join(ErrBookingRefundAttention, err)
		}
	}
	return settlement.preview, nil
}

func cancelDirectBookingTx(ctx context.Context, prop *models.Property, hold models.BookingHold, expected numeric.Decimal) (bookingCancellationSettlement, error) {
	var result bookingCancellationSettlement
	if hold.Status != models.BookingConfirmed || hold.StayID == nil {
		return result, ErrBookingContactProperty
	}
	hold, err := lockBookingHold(ctx, hold)
	if err != nil {
		return result, err
	}
	units, err := loadConfirmedBookingUnits(ctx, hold, true)
	if err != nil {
		return result, err
	}
	plan, err := planBookingCancellation(ctx, prop, hold, units)
	if err != nil {
		return result, err
	}
	result.preview = plan.BookingCancellation
	if !expected.Equal(plan.Refund) {
		return result, &BookingRefundChanged{Cancellation: plan.BookingCancellation}
	}
	key := fmt.Sprintf("booking-cancel:%d", hold.ID)
	if plan.Refund.Sign() > 0 {
		result.refund, err = queueBookingBasketRefund(ctx, prop, plan.gateway, plan.allocations, key, "Guest cancelled their online booking")
		if err != nil {
			return result, err
		}
	}
	for _, line := range plan.lines {
		if err := cancelBookingUnit(ctx, prop, hold, key, line); err != nil {
			return result, err
		}
	}
	return result, sendBookingCancellation(ctx, prop, units[0].Stay, key, plan.Refund)
}

func cancelBookingUnit(ctx context.Context, prop *models.Property, hold models.BookingHold, key string, line cancellationLine) error {
	if line.Fee.Sign() > 0 {
		if _, err := ledger.PostManualCharge(ctx, prop, nil, line.stay.ID, ledger.ManualChargeInput{
			Description: "Cancellation fee", Quantity: 1, UnitAmount: line.feeBeforeTax,
			IdempotencyKey: fmt.Sprintf("%s:fee:%d", key, line.stay.ID), TaxOverride: line.feeTaxes,
		}); err != nil {
			return err
		}
	}
	if _, err := ledger.TransitionStayStatus(ctx, prop, nil, line.stay.ID, models.StayCancelled); err != nil {
		return err
	}
	return core.LogActivity(ctx, &prop.ID, nil, "booking.cancelled", "stay", line.stay.ID, map[string]any{
		"actor": bookingHoldActor(hold), "fee": line.Fee.String(), "refund": line.Refund.String(), "hold_id": hold.ID,
	})
}

func sendBookingCancellation(ctx context.Context, prop *models.Property, stay models.Stay, key string, refund numeric.Decimal) error {
	_, err := ledger.QueueGuestEmail(ctx, prop, nil, stay.ID, models.EmailBookingCancellation, ledger.GuestEmailOptions{
		IdempotencyKey: &key, Amount: prop.Currency + " " + refund.Round(2).String(),
	})
	if err != nil {
		return err
	}
	recipients, err := core.ActiveStaffWithPermission(ctx, prop.ID, models.PermReservationsManage, nil)
	if err != nil || len(recipients) == 0 {
		return err
	}
	payload := notifications.StaffEventPayload{
		PropertyName: prop.Name, Title: "Guest cancelled an online booking",
		Body:        fmt.Sprintf("Booking %s was cancelled. Expected refund %s %s.", stay.Reference, prop.Currency, refund.Round(2).String()),
		ActionLabel: "View stay", ActionURL: fmt.Sprintf("/p/%s/stays/%d", prop.Code, stay.ID),
	}
	return core.DispatchStaffNotification(ctx, prop.ID, nil, &stay.ID, models.NotifChannelBookingCancelled, recipients, payload, notifications.ChannelEvent{
		StayID: &stay.ID, StaffEventPayload: payload,
	})
}
