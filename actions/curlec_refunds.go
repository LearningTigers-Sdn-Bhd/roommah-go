package actions

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/httpclient"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/models"
	"app/services"
)

func requestOnlineRefund(
	ctx context.Context,
	prop *models.Property,
	actor *models.User,
	stayID int64,
	paymentID int64,
	input RefundPaymentInput,
) (PaymentResult, error) {
	key := strings.TrimSpace(input.IdempotencyKey)
	gr, gp, folio, replayed, err := reserveGatewayRefundTx(ctx, prop, actor, stayID, paymentID, key, input)
	if err != nil {
		return PaymentResult{}, err
	}
	if replayed {
		return PaymentResult{Folio: folio, PendingGatewayRefund: &gr, Replayed: true}, nil
	}

	return submitOnlineRefund(ctx, prop, actor, gr, gp, folio)
}

func submitOnlineRefund(ctx context.Context, prop *models.Property, actor *models.User, gr models.GatewayRefund, gp models.GatewayPayment, folio models.Folio) (PaymentResult, error) {
	amountSen, err := decimalToSen(gr.Amount)
	if err != nil {
		return PaymentResult{}, err
	}
	gateway, _, _ := services.From(ctx).CurlecFor(models.GatewayMode(gp.Mode))
	if gateway == nil {
		return PaymentResult{}, ErrCurlecNotConfigured
	}
	gwRes, gwErr := gateway.Refund(ctx, services.CurlecCreateRefundInput{
		PaymentID: *gp.GatewayPaymentID,
		AmountSen: amountSen,
		Receipt:   fmt.Sprintf("refund-%d-%d", gr.ID, gr.Attempts),
		Notes:     map[string]string{"app": "roommah", "gateway_refund_id": strconv.FormatInt(gr.ID, 10)},
	})
	if gwErr != nil {
		return PaymentResult{}, recordGatewayRefundError(ctx, prop, actor, gr.PaymentID, gr, gwErr)
	}

	return finalizeSubmittedGatewayRefundTx(ctx, prop, actor, folio, gr.ID, gwRes)
}

func reserveGatewayRefundTx(
	ctx context.Context,
	prop *models.Property,
	actor *models.User,
	stayID, paymentID int64,
	key string,
	input RefundPaymentInput,
) (models.GatewayRefund, models.GatewayPayment, models.Folio, bool, error) {
	type reserved struct {
		gr       models.GatewayRefund
		gp       models.GatewayPayment
		folio    models.Folio
		replayed bool
	}
	res, err := db.TransactionValue(ctx, func(ctx context.Context) (reserved, error) {
		if err := EnsureBusinessDateOpen(ctx, prop.ID, prop.BusinessDate); err != nil {
			return reserved{}, err
		}
		orig, err := lockPaymentForStay(ctx, prop.ID, stayID, paymentID)
		if err != nil {
			return reserved{}, err
		}
		if orig.RefundOfID != nil || orig.Status != models.PaymentCompleted {
			return reserved{}, ErrNotRefundable
		}
		if input.TargetMethodID != nil {
			return reserved{}, ErrOnlineRefundOnly
		}

		folio, err := lockActiveFolio(ctx, prop.ID, stayID)
		if err != nil {
			return reserved{}, err
		}
		if folio.ID != orig.FolioID || folio.Status != models.FolioOpen {
			return reserved{}, ErrFolioNotOpen
		}

		if existing, err := model.Query[models.GatewayRefund]().
			WhereEq("property_id", prop.ID).WhereEq("idempotency_key", key).First(ctx); err == nil {
			return reserved{gr: existing, folio: folio, replayed: true}, nil
		} else if !db.IsNotFound(err) {
			return reserved{}, err
		}

		gr, gp, err := createPendingGatewayRefundTx(ctx, prop.ID, actor, folio.ID, orig, key, input)
		if err != nil {
			return reserved{}, err
		}
		if gateway, _, _ := services.From(ctx).CurlecFor(models.GatewayMode(gp.Mode)); gateway == nil {
			return reserved{}, ErrCurlecNotConfigured
		}
		return reserved{gr: gr, gp: gp, folio: folio}, nil
	})
	return res.gr, res.gp, res.folio, res.replayed, err
}

func createPendingGatewayRefundTx(
	ctx context.Context,
	propertyID int64,
	actor *models.User,
	folioID int64,
	orig models.Payment,
	key string,
	input RefundPaymentInput,
) (models.GatewayRefund, models.GatewayPayment, error) {
	remaining, err := remainingRefundableAmountTx(ctx, orig)
	if err != nil {
		return models.GatewayRefund{}, models.GatewayPayment{}, err
	}
	amt := input.Amount.Round(2)
	if amt.Cmp(remaining) > 0 {
		return models.GatewayRefund{}, models.GatewayPayment{}, ErrRefundExceedsPayment
	}

	gp, err := findGatewayPaymentForRefundTx(ctx, propertyID, orig)
	if err != nil {
		return models.GatewayRefund{}, models.GatewayPayment{}, err
	}

	var reqBy *int64
	if actor != nil {
		reqBy = new(actor.ID)
	}
	gr := models.GatewayRefund{
		PropertyID: propertyID, FolioID: folioID, PaymentID: orig.ID,
		GatewayPaymentID: gp.ID, IdempotencyKey: key, Amount: amt,
		Status: models.GatewayRefundPending, Attempts: 1,
		Reason: trimOptional(input.Notes), RequestedBy: reqBy,
	}
	return gr, gp, model.Create(ctx, &gr)
}

func findGatewayPaymentForRefundTx(ctx context.Context, propertyID int64, orig models.Payment) (models.GatewayPayment, error) {
	if orig.Reference == nil || strings.TrimSpace(*orig.Reference) == "" {
		return models.GatewayPayment{}, ErrNotRefundable
	}
	gp, err := db.SelectOne[models.GatewayPayment](
		ctx, "select * from gateway_payments where property_id = ? and gateway_payment_id = ? for update",
		propertyID, strings.TrimSpace(*orig.Reference),
	)
	if db.IsNotFound(err) || (err == nil && gp.GatewayPaymentID == nil) {
		return models.GatewayPayment{}, ErrNotRefundable
	}
	return gp, err
}

func finalizeSubmittedGatewayRefundTx(
	ctx context.Context,
	prop *models.Property,
	actor *models.User,
	folio models.Folio,
	refundRowID int64,
	gwRes services.CurlecGatewayRefund,
) (PaymentResult, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (PaymentResult, error) {
		gr, err := db.SelectOne[models.GatewayRefund](ctx, "select * from gateway_refunds where id = ? for update", refundRowID)
		if err != nil {
			return PaymentResult{}, err
		}
		if strings.TrimSpace(gwRes.ID) != "" {
			gr.GatewayRefundID = new(strings.TrimSpace(gwRes.ID))
		}
		if strings.TrimSpace(gwRes.RawBody) != "" {
			gr.GatewayPayload = new(gwRes.RawBody)
		}
		if err := model.Save(ctx, &gr); err != nil {
			return PaymentResult{}, err
		}
		err = LogActivity(ctx, new(prop.ID), actor, "payment.online_refund_requested", "gateway_refund", gr.ID, map[string]any{
			"payment_id": gr.PaymentID, "gateway_refund_id": gr.GatewayRefundID, "amount": gr.Amount.String(),
		})
		return PaymentResult{Folio: folio, PendingGatewayRefund: &gr}, err
	})
}

func completeOnlineRefundWebhookTx(ctx context.Context, env curlecWebhookEnvelope, ev models.GatewayEvent) error {
	rawPayload := ev.Payload
	gr, found, err := locateGatewayRefundTx(ctx, env, ev)
	if err != nil || !found {
		return err
	}
	if gr.Status == models.GatewayRefundProcessed {
		return nil
	}

	prop, err := model.Find[models.Property](ctx, gr.PropertyID)
	if err != nil || !prop.AllowsGatewaySettlement() {
		return err
	}
	folio, err := db.SelectOne[models.Folio](ctx, "select * from folios where id = ? for update", gr.FolioID)
	if err != nil {
		return err
	}
	orig, err := db.SelectOne[models.Payment](ctx, "select * from payments where id = ? for update", gr.PaymentID)
	if err != nil {
		return err
	}

	var actor *models.User
	if gr.RequestedBy != nil {
		if u, err := model.Find[models.User](ctx, *gr.RequestedBy); err == nil {
			actor = &u
		}
	}

	lineKey := fmt.Sprintf("refund:curlec:%d", gr.ID)
	if _, ok, err := findRecordedPayment(ctx, prop.ID, folio.StayID, lineKey); err != nil {
		return err
	} else if !ok {
		gwRef := trimOptional(new(strings.TrimSpace(env.Payload.Refund.Entity.ID)))
		if gwRef == nil {
			gwRef = gr.GatewayRefundID
		}
		_, err = writeRefundLedger(ctx, &prop, actor, folio, orig, nil, models.PaymentOnline, nil, RefundPaymentInput{
			Amount: gr.Amount, Reference: gwRef, Notes: gr.Reason, IdempotencyKey: fmt.Sprintf("curlec:%d", gr.ID),
		}, lineKey)
		if err != nil {
			return err
		}
	}

	gr.Status = models.GatewayRefundProcessed
	if id := strings.TrimSpace(env.Payload.Refund.Entity.ID); id != "" {
		gr.GatewayRefundID = &id
	}
	gr.GatewayPayload = &rawPayload
	return model.Save(ctx, &gr)
}

func failOnlineRefundWebhookTx(ctx context.Context, env curlecWebhookEnvelope, ev models.GatewayEvent) error {
	rawPayload := ev.Payload
	gr, found, err := locateGatewayRefundTx(ctx, env, ev)
	if err != nil || !found {
		return err
	}
	if gr.Status != models.GatewayRefundPending {
		return nil
	}

	prop, err := model.Find[models.Property](ctx, gr.PropertyID)
	if err != nil || !prop.AllowsGatewaySettlement() {
		return err
	}

	reason := "Curlec reported refund failed"
	gr.Status = models.GatewayRefundFailed
	gr.FailureReason = &reason
	gr.GatewayPayload = &rawPayload
	if err := model.Save(ctx, &gr); err != nil {
		return err
	}
	return LogActivity(ctx, new(gr.PropertyID), nil, "curlec.refund_failed", "gateway_refund", gr.ID, map[string]any{
		"payment_id": gr.PaymentID, "gateway_refund_id": gr.GatewayRefundID, "amount": gr.Amount.String(),
	})
}

func locateGatewayRefundTx(ctx context.Context, env curlecWebhookEnvelope, ev models.GatewayEvent) (models.GatewayRefund, bool, error) {
	if gwID := strings.TrimSpace(env.Payload.Refund.Entity.ID); gwID != "" {
		gr, err := db.SelectOne[models.GatewayRefund](ctx, "select gr.* from gateway_refunds gr join gateway_payments gp on gp.id = gr.gateway_payment_id where gr.gateway_refund_id = ? and gp.mode = ? and gp.gateway_account = ? for update of gr", gwID, ev.Mode, ev.GatewayAccount)
		if err == nil {
			return gr, true, nil
		}
		if !db.IsNotFound(err) {
			return models.GatewayRefund{}, false, err
		}
	}
	if rawID := strings.TrimSpace(env.Payload.Refund.Entity.Notes["gateway_refund_id"]); rawID != "" {
		if id, err := strconv.ParseInt(rawID, 10, 64); err == nil {
			gr, err := db.SelectOne[models.GatewayRefund](ctx, "select gr.* from gateway_refunds gr join gateway_payments gp on gp.id = gr.gateway_payment_id where gr.id = ? and gp.mode = ? and gp.gateway_account = ? for update of gr", id, ev.Mode, ev.GatewayAccount)
			if err == nil {
				return gr, true, nil
			}
			if !db.IsNotFound(err) {
				return models.GatewayRefund{}, false, err
			}
		}
	}
	return models.GatewayRefund{}, false, nil
}

func remainingRefundableAmountTx(ctx context.Context, orig models.Payment) (numeric.Decimal, error) {
	refunded, err := db.SelectOne[numeric.Decimal](
		ctx, "select coalesce(sum(amount), 0) from payments where refund_of_id = ?", orig.ID,
	)
	if err != nil {
		return numeric.Decimal{}, err
	}
	pending, err := db.SelectOne[numeric.Decimal](
		ctx, "select coalesce(sum(amount), 0) from gateway_refunds where payment_id = ? and status = 'pending'", orig.ID,
	)
	if err != nil {
		return numeric.Decimal{}, err
	}
	return orig.Amount.Sub(refunded).Sub(pending).Round(2), nil
}

// recordGatewayRefundError marks the refund Failed only when Curlec clearly refused it (a permanent 4xx).
// A timeout, connection error or 5xx may still have refunded the guest, so the row stays Pending: it keeps
// counting against the refundable amount and the refund webhook settles it.
// shortcut: a Pending row whose request never reached Curlec stays Pending; add a reconcile that looks the
// refund up by receipt before go-live.
func recordGatewayRefundError(
	ctx context.Context,
	prop *models.Property,
	actor *models.User,
	paymentID int64,
	gr models.GatewayRefund,
	gwErr error,
) error {
	msg := gwErr.Error()
	if len(msg) > 480 {
		msg = msg[:480]
	}
	var statusErr *httpclient.StatusError
	refused := errors.As(gwErr, &statusErr) && statusErr.Permanent()

	status, event, userErr := models.GatewayRefundPending, "curlec.refund_unconfirmed", ErrCurlecRefundUnconfirmed
	if refused {
		status, event, userErr = models.GatewayRefundFailed, "curlec.refund_failed", ErrCurlecRefundFailed
	}
	if _, err := db.Exec(ctx, "update gateway_refunds set status = ?, failure_reason = ?, updated_at = now() where id = ? and property_id = ? and status = 'pending'",
		status, msg, gr.ID, prop.ID); err != nil {
		return errors.Join(userErr, err)
	}
	if err := LogActivity(ctx, new(prop.ID), actor, event, "gateway_refund", gr.ID, map[string]any{
		"payment_id": paymentID, "amount": gr.Amount.String(), "error": msg,
	}); err != nil {
		return errors.Join(userErr, err)
	}
	if refused {
		return fmt.Errorf("%w: %v", userErr, gwErr)
	}
	return userErr
}
