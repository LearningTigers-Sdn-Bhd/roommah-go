package gateway

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions/booking"
	"app/actions/core"
	"app/actions/ledger"
	"app/models"
)

// ProcessCurlecEvent processes a stored gateway_events row idempotently (invoked by the queued job).
func ProcessCurlecEvent(ctx context.Context, eventRowID int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		ev, err := db.SelectOne[models.GatewayEvent](ctx, "select * from gateway_events where id = ? for update", eventRowID)
		if db.IsNotFound(err) || (err == nil && ev.ProcessedAt != nil) {
			return nil
		}
		if err != nil {
			return err
		}

		var env ledger.CurlecWebhookEnvelope
		if err := json.Unmarshal([]byte(ev.Payload), &env); err != nil {
			return fmt.Errorf("parse stored curlec event %d: %w", ev.ID, err)
		}

		if err := dispatchCurlecEventTx(ctx, env, ev); err != nil {
			return err
		}

		now := date.Now(ctx)
		ev.ProcessedAt = &now
		return model.Save(ctx, &ev)
	})
}

func dispatchCurlecEventTx(ctx context.Context, env ledger.CurlecWebhookEnvelope, ev models.GatewayEvent) error {
	switch env.Event {
	case "order.paid", "payment.failed":
		return processCurlecPaymentEventTx(ctx, env, ev)
	case "refund.processed":
		return ledger.CompleteOnlineRefundWebhookTx(ctx, env, ev)
	case "refund.failed":
		return ledger.FailOnlineRefundWebhookTx(ctx, env, ev)
	default:
		return nil
	}
}

func processCurlecPaymentEventTx(ctx context.Context, env ledger.CurlecWebhookEnvelope, ev models.GatewayEvent) error {
	rawPayload := ev.Payload
	orderID := strings.TrimSpace(env.Payload.Order.Entity.ID)
	if orderID == "" {
		orderID = strings.TrimSpace(env.Payload.Payment.Entity.OrderID)
	}
	if orderID == "" {
		return nil
	}

	gp, err := db.SelectOne[models.GatewayPayment](
		ctx, "select * from gateway_payments where order_id = ? and mode = ? and gateway_account = ? for update", orderID, ev.Mode, ev.GatewayAccount,
	)
	if db.IsNotFound(err) {
		return nil
	}
	if err != nil {
		return err
	}

	prop, err := model.Find[models.Property](ctx, gp.PropertyID)
	if err != nil || !prop.AllowsGatewaySettlement() {
		return err
	}

	if env.Event == "payment.failed" {
		if gp.BookingHoldID == nil && gp.Status == models.GatewayPaymentCreated {
			gp.Status = models.GatewayPaymentFailed
			gp.GatewayPayload = &rawPayload
			return model.Save(ctx, &gp)
		}
		return nil
	}

	paid := env.Payload.Payment.Entity.Amount
	if paid == nil || !numeric.New(*paid, 2).Equal(gp.Amount) ||
		((gp.BookingHoldID != nil || gp.StayPaymentPurpose != nil) && (env.Payload.Payment.Entity.Currency != prop.Currency ||
			env.Payload.Payment.Entity.OrderID != gp.OrderID || strings.TrimSpace(env.Payload.Payment.Entity.ID) == "")) {
		// Never post an amount the gateway did not confirm; leave the order for staff to check.
		gp.GatewayPayload = &rawPayload
		if err := model.Save(ctx, &gp); err != nil {
			return err
		}
		return core.LogActivity(ctx, new(gp.PropertyID), nil, "curlec.amount_mismatch", "gateway_payment", gp.ID, map[string]any{
			"order_id": gp.OrderID, "expected": gp.Amount.String(),
		})
	}
	if gp.BookingHoldID != nil {
		return booking.SettleBookingPaymentTx(ctx, &prop, &gp, env.Payload.Payment.Entity.ID, rawPayload)
	}
	return ledger.SettleCurlecOrderPaidTx(ctx, &gp, env.Payload.Payment.Entity.ID, rawPayload)
}
