package booking

import (
	"context"
	"errors"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions/ledger"
	"app/models"
)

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
	_, err = ledger.SubmitOnlineRefund(ctx, &prop, nil, refund, gateway, folio)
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
