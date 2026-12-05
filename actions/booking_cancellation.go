package actions

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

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

type cancellationPlan struct {
	BookingCancellation
	payment      models.Payment
	feeBeforeTax numeric.Decimal
	feeTaxes     []models.Tax
}

func PreviewBookingCancellation(ctx context.Context, prop *models.Property, hold models.BookingHold, stay models.Stay) (BookingCancellation, error) {
	plan, err := planBookingCancellation(ctx, prop, hold, stay)
	return plan.BookingCancellation, err
}

func planBookingCancellation(ctx context.Context, prop *models.Property, hold models.BookingHold, stay models.Stay) (cancellationPlan, error) {
	if stay.Status == models.StayCancelled {
		return cancellationPlan{}, ErrBookingAlreadyCancelled
	}
	today := bookingToday(ctx, prop.ID)
	if stay.Status != models.StayConfirmed || !stay.ArrivalDate.After(today) {
		return cancellationPlan{}, ErrBookingContactProperty
	}
	var plan cancellationPlan
	gp, err := model.Query[models.GatewayPayment]().WhereEq("property_id", prop.ID).
		WhereEq("booking_hold_id", hold.ID).WhereEq("status", models.GatewayPaymentPaid).First(ctx)
	if db.IsNotFound(err) && hold.DueNow.Sign() == 0 {
		return plan, nil
	}
	if err != nil {
		return plan, err
	}
	plan.payment, err = db.SelectOne[models.Payment](ctx, `
		select pay.* from payments pay join folio_lines fl on fl.id = pay.folio_line_id
		where pay.property_id = ? and pay.folio_id = ? and fl.idempotency_key = ?
	`, prop.ID, gp.FolioID, "curlec:"+gp.OrderID)
	if err != nil {
		return plan, err
	}
	left, err := remainingRefundableAmountTx(ctx, plan.payment)
	if err != nil {
		return plan, err
	}
	if today.DaysUntil(stay.ArrivalDate) < hold.CancellationDays && hold.CancellationPercent.Sign() > 0 {
		if err := computeBookingCancellationFee(ctx, prop, hold, stay, &plan); err != nil {
			return plan, err
		}
	}
	if plan.Fee.Cmp(left) > 0 {
		return plan, ErrBookingContactProperty
	}
	plan.Refund = left.Sub(plan.Fee).Round(2)
	return plan, nil
}

func computeBookingCancellationFee(ctx context.Context, prop *models.Property, hold models.BookingHold, stay models.Stay, plan *cancellationPlan) error {
	if hold.AcceptedNights == nil {
		return ErrBookingContactProperty
	}
	var quote StayQuote
	if err := json.Unmarshal([]byte(*hold.AcceptedNights), &quote); err != nil {
		return err
	}
	plan.feeBeforeTax = quote.Total.Mul(hold.CancellationPercent).Div(numeric.FromInt(100), 2)
	taxes, err := taxesForStay(ctx, prop, stay)
	if err != nil {
		return err
	}
	plan.feeTaxes = make([]models.Tax, 0, len(taxes))
	for _, tax := range taxes {
		if !tax.CollectAtCheckIn {
			plan.feeTaxes = append(plan.feeTaxes, tax)
		}
	}
	result, err := CalculateTaxes(plan.feeBeforeTax, 1, plan.feeTaxes)
	if errors.Is(err, ErrInclusiveTaxExceedsAmount) {
		return ErrBookingContactProperty
	}
	plan.Fee = result.Gross
	return err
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
	stay, err := lockStay(ctx, prop.ID, *hold.StayID)
	if err != nil {
		return result, err
	}
	plan, err := planBookingCancellation(ctx, prop, hold, stay)
	if err != nil {
		return result, err
	}
	result.preview = plan.BookingCancellation
	if !expected.Equal(plan.Refund) {
		return result, &BookingRefundChanged{Cancellation: plan.BookingCancellation}
	}
	key := fmt.Sprintf("booking-cancel:%d", hold.ID)
	if plan.Refund.Sign() > 0 {
		result.refund, err = queueBookingRefundTx(ctx, prop, stay, plan.payment.ID, plan.Refund, key, "Guest cancelled their online booking")
		if err != nil {
			return result, err
		}
	}
	if plan.Fee.Sign() > 0 {
		if _, err := PostManualCharge(ctx, prop, nil, stay.ID, ManualChargeInput{
			Description: "Cancellation fee", Quantity: 1, UnitAmount: plan.feeBeforeTax, IdempotencyKey: key + ":fee", taxes: plan.feeTaxes,
		}); err != nil {
			return result, err
		}
	}
	stay, err = TransitionStayStatus(ctx, prop, nil, stay.ID, models.StayCancelled)
	if err != nil {
		return result, err
	}
	if err := LogActivity(ctx, &prop.ID, nil, "booking.cancelled", "stay", stay.ID, map[string]any{
		"actor": "guest", "fee": plan.Fee.String(), "refund": plan.Refund.String(),
	}); err != nil {
		return result, err
	}
	return result, sendBookingCancellation(ctx, prop, stay, key, plan.Refund)
}

func sendBookingCancellation(ctx context.Context, prop *models.Property, stay models.Stay, key string, refund numeric.Decimal) error {
	_, err := QueueGuestEmail(ctx, prop, nil, stay.ID, models.EmailBookingCancellation, GuestEmailOptions{
		IdempotencyKey: &key, Amount: prop.Currency + " " + refund.Round(2).String(),
	})
	if err != nil {
		return err
	}
	recipients, err := activeStaffWithPermission(ctx, prop.ID, models.PermReservationsManage, nil)
	if err != nil || len(recipients) == 0 {
		return err
	}
	payload := notifications.StaffEventPayload{
		PropertyName: prop.Name, Title: "Guest cancelled an online booking",
		Body:        fmt.Sprintf("Booking %s was cancelled. Expected refund %s %s.", stay.Reference, prop.Currency, refund.Round(2).String()),
		ActionLabel: "View stay", ActionURL: fmt.Sprintf("/p/%s/stays/%d", prop.Code, stay.ID),
	}
	return dispatchStaffNotification(ctx, prop.ID, nil, &stay.ID, models.NotifChannelBookingCancelled, recipients, payload, notifications.ChannelEvent{
		StayID: &stay.ID, StaffEventPayload: payload,
	})
}
