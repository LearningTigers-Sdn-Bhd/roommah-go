package actions

import (
	"context"
	"errors"
	"fmt"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/models"
)

func refundLateBookingTx(ctx context.Context, prop *models.Property, hold models.BookingHold, stay models.Stay, gateway *models.GatewayPayment) error {
	payment, err := db.SelectOne[models.Payment](ctx, `
		select p.* from payments p join folio_lines fl on p.folio_line_id = fl.id
		where p.property_id = ? and p.folio_id = ? and fl.idempotency_key = ?
	`, prop.ID, gateway.FolioID, "curlec:"+gateway.OrderID)
	if err != nil {
		return err
	}
	key := fmt.Sprintf("booking-late:%d", hold.ID)
	refund, err := queueBookingRefundTx(ctx, prop, stay, payment.ID, gateway.Amount, key, "Payment arrived after the unit became unavailable")
	if err != nil {
		return err
	}
	stay, err = TransitionStayStatus(ctx, prop, nil, stay.ID, models.StayCancelled)
	if err != nil {
		return err
	}
	hold.Status = models.BookingExpired
	if err := model.Save(ctx, &hold); err != nil {
		return err
	}
	if err := logBookingHold(ctx, hold, "booking.late_payment_refund_requested"); err != nil {
		return err
	}
	if err := sendBookingCancellation(ctx, prop, stay, key, gateway.Amount); err != nil {
		return err
	}
	return db.AfterCommit(ctx, func(ctx context.Context) error {
		return SubmitBookingRefund(ctx, refund.PropertyID, refund.ID)
	})
}

func queueBookingRefundTx(ctx context.Context, prop *models.Property, stay models.Stay, paymentID int64, amount numeric.Decimal, key, reason string) (models.GatewayRefund, error) {
	refund, _, _, replayed, err := reserveGatewayRefundTx(ctx, prop, nil, stay.ID, paymentID, key,
		RefundPaymentInput{Amount: amount, IdempotencyKey: key, Notes: &reason})
	if err != nil || replayed {
		return refund, err
	}
	if _, err := db.Exec(ctx, "update gateway_refunds set attempts = 0 where id = ? and property_id = ?", refund.ID, prop.ID); err != nil {
		return refund, err
	}
	return refund, LogActivity(ctx, &prop.ID, nil, "booking.refund_queued", "gateway_refund", refund.ID,
		map[string]any{"amount": amount.String(), "reason": reason})
}

func SubmitBookingRefund(ctx context.Context, propertyID, refundID int64) error {
	refund, err := db.SelectOne[models.GatewayRefund](ctx, `
		update gateway_refunds set attempts = 1, updated_at = now()
		where property_id = ? and id = ? and status = 'pending' and attempts = 0
			and (idempotency_key like 'booking-cancel:%' or idempotency_key like 'booking-late:%')
		returning *
	`, propertyID, refundID)
	if db.IsNotFound(err) {
		return nil
	}
	if err != nil {
		return err
	}
	prop, err := model.Find[models.Property](ctx, propertyID)
	if err != nil {
		return err
	}
	gateway, err := model.Query[models.GatewayPayment]().WhereEq("property_id", propertyID).WhereEq("id", refund.GatewayPaymentID).First(ctx)
	if err != nil {
		return err
	}
	folio, err := model.Query[models.Folio]().WhereEq("property_id", propertyID).WhereEq("id", refund.FolioID).First(ctx)
	if err != nil {
		return err
	}
	_, err = submitOnlineRefund(ctx, &prop, nil, refund, gateway, folio)
	return err
}

func SubmitQueuedBookingRefunds(ctx context.Context) error {
	refunds, err := db.Select[models.GatewayRefund](ctx, `
		select * from gateway_refunds where status = 'pending' and attempts = 0
			and (idempotency_key like 'booking-cancel:%' or idempotency_key like 'booking-late:%')
		order by id limit 100
	`)
	if err != nil {
		return err
	}
	var result error
	for _, refund := range refunds {
		result = errors.Join(result, SubmitBookingRefund(ctx, refund.PropertyID, refund.ID))
	}
	return result
}
