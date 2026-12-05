package actions

import (
	"cmp"
	"context"
	"fmt"
	"slices"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions/core"
	"app/actions/ledger"
	"app/models"
	"app/services"
)

func refundLateBookingBasketTx(ctx context.Context, prop *models.Property, hold models.BookingHold, units []confirmedBookingUnit, payments []models.Payment, gateway *models.GatewayPayment) error {
	var parts []ledger.RefundAllocation
	for _, payment := range payments {
		if payment.ID != 0 {
			parts = append(parts, ledger.RefundAllocation{PaymentID: payment.ID, Amount: payment.Amount})
		}
	}
	key := fmt.Sprintf("booking-late:%d", hold.ID)
	refund, err := queueBookingBasketRefund(ctx, prop, *gateway, parts, key, "Payment arrived after the units became unavailable")
	if err != nil {
		return err
	}
	for _, unit := range units {
		if _, err := ledger.TransitionStayStatus(ctx, prop, nil, unit.Stay.ID, models.StayCancelled); err != nil {
			return err
		}
	}
	hold.Status = models.BookingExpired
	if err := model.Save(ctx, &hold); err != nil {
		return err
	}
	if err := logBookingHold(ctx, hold, "booking.late_payment_refund_requested"); err != nil {
		return err
	}
	if err := sendBookingCancellation(ctx, prop, units[0].Stay, key, gateway.Amount); err != nil {
		return err
	}
	return db.AfterCommit(ctx, func(ctx context.Context) error {
		return SubmitBookingRefund(ctx, refund.PropertyID, refund.ID)
	})
}

func queueBookingBasketRefund(ctx context.Context, prop *models.Property, gateway models.GatewayPayment, parts []ledger.RefundAllocation, key, reason string) (models.GatewayRefund, error) {
	if len(parts) == 0 || gateway.GatewayPaymentID == nil {
		return models.GatewayRefund{}, ledger.ErrNotRefundable
	}
	if service, _, _ := services.From(ctx).CurlecFor(models.GatewayMode(gateway.Mode)); service == nil {
		return models.GatewayRefund{}, ledger.ErrCurlecNotConfigured
	}
	if err := ledger.EnsureBusinessDateOpen(ctx, prop.ID, prop.BusinessDate); err != nil {
		return models.GatewayRefund{}, err
	}
	slices.SortFunc(parts, func(a, b ledger.RefundAllocation) int { return cmp.Compare(a.PaymentID, b.PaymentID) })

	refund := models.GatewayRefund{PropertyID: prop.ID, GatewayPaymentID: gateway.ID,
		IdempotencyKey: key, Status: models.GatewayRefundPending, Reason: &reason}
	for _, part := range parts {
		payment, err := lockBookingRefundAllocation(ctx, prop.ID, *gateway.GatewayPaymentID, part)
		if err != nil {
			return models.GatewayRefund{}, err
		}
		if refund.PaymentID == 0 {
			refund.PaymentID, refund.FolioID = payment.ID, payment.FolioID
		}
		refund.Amount = refund.Amount.Add(part.Amount)
	}
	if err := model.Create(ctx, &refund); err != nil {
		return refund, err
	}
	for _, part := range parts {
		if _, err := db.Exec(ctx, "insert into gateway_refund_parts (property_id, gateway_refund_id, payment_id, amount) values (?, ?, ?, ?)",
			prop.ID, refund.ID, part.PaymentID, part.Amount); err != nil {
			return refund, err
		}
	}
	return refund, core.LogActivity(ctx, &prop.ID, nil, "booking.refund_queued", "gateway_refund", refund.ID,
		map[string]any{"amount": refund.Amount.String(), "reason": reason})
}

func lockBookingRefundAllocation(ctx context.Context, propertyID int64, paymentRef string, part ledger.RefundAllocation) (models.Payment, error) {
	p, err := db.SelectOne[models.Payment](ctx, "select * from payments where property_id = ? and id = ? for update", propertyID, part.PaymentID)
	if err != nil {
		return p, err
	}
	if p.RefundOfID != nil || p.Method != models.PaymentOnline || p.Status != models.PaymentCompleted || p.Reference == nil || *p.Reference != paymentRef {
		return p, ledger.ErrNotRefundable
	}
	folio, err := db.SelectOne[models.Folio](ctx, "select * from folios where property_id = ? and id = ? for update", propertyID, p.FolioID)
	if err != nil {
		return p, err
	}
	if folio.Status != models.FolioOpen {
		return p, ledger.ErrFolioNotOpen
	}
	left, err := ledger.RemainingRefundableAmountTx(ctx, p)
	if err != nil {
		return p, err
	}
	if part.Amount.Sign() <= 0 || part.Amount.Cmp(left) > 0 {
		return p, ledger.ErrRefundExceedsPayment
	}
	return p, nil
}
