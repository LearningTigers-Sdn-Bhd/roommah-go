package actions

import (
	"context"
	"fmt"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions/core"
	"app/models"
)

type refundAllocation struct {
	PaymentID int64
	Amount    numeric.Decimal
}

func settleRefundAllocations(ctx context.Context, prop *models.Property, refund models.GatewayRefund, gatewayRef string) error {
	parts, err := db.Select[refundAllocation](ctx, `
		select payment_id, amount from gateway_refund_allocations where refund_id = ? and property_id = ?
		order by payment_id
	`, refund.ID, prop.ID)
	if err != nil {
		return err
	}
	var actor *models.User
	if refund.RequestedBy != nil {
		if user, err := model.Find[models.User](ctx, *refund.RequestedBy); err == nil {
			actor = &user
		}
	}
	ref := core.TrimOptional(new(strings.TrimSpace(gatewayRef)))
	if ref == nil {
		ref = refund.GatewayRefundID
	}
	for _, part := range parts {
		key := fmt.Sprintf("refund:curlec:%d", refund.ID)
		if len(parts) > 1 {
			key += fmt.Sprintf(":payment:%d", part.PaymentID)
		}
		if err := postCurlecRefundAllocation(ctx, prop, actor, part, ref, refund.Reason, key); err != nil {
			return err
		}
	}
	return nil
}

func postCurlecRefundAllocation(ctx context.Context, prop *models.Property, actor *models.User, part refundAllocation, ref, reason *string, key string) error {
	orig, err := db.SelectOne[models.Payment](ctx, "select * from payments where property_id = ? and id = ? for update", prop.ID, part.PaymentID)
	if err != nil {
		return err
	}
	folio, err := db.SelectOne[models.Folio](ctx, "select * from folios where property_id = ? and id = ? for update", prop.ID, orig.FolioID)
	if err != nil {
		return err
	}
	if _, ok, err := findRecordedPayment(ctx, prop.ID, folio.StayID, key); err != nil || ok {
		return err
	}
	_, err = writeRefundLedger(ctx, prop, actor, folio, orig, nil, models.PaymentOnline, nil, RefundPaymentInput{
		Amount: part.Amount, Reference: ref, Notes: reason, IdempotencyKey: key,
	}, key)
	return err
}
