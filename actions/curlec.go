package actions

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/models"
	"app/services"
)

var (
	ErrCurlecNotConfigured = errors.New("Curlec sandbox credentials are not configured")
	ErrCurlecNothingDue    = errors.New("no positive balance or unposted room total is due for this stay")
	ErrCurlecBadSignature  = errors.New("invalid Curlec webhook signature")
)

type CurlecOrderResult struct {
	OrderID  string `json:"order_id"`
	KeyID    string `json:"key_id"`
	Amount   string `json:"amount"`
	Currency string `json:"currency"`
	Mode     string `json:"mode"`
}

type CurlecWebhookResult struct {
	EventID  string
	Replayed bool
	Applied  bool
}

func VerifyCurlecSignature(rawBody []byte, signature, secret string) bool {
	sig := strings.TrimSpace(signature)
	sec := strings.TrimSpace(secret)
	if sig == "" || sec == "" {
		return false
	}
	mac := hmac.New(sha256.New, []byte(sec))
	mac.Write(rawBody)
	expected := hex.EncodeToString(mac.Sum(nil))
	return subtle.ConstantTimeCompare([]byte(strings.ToLower(sig)), []byte(expected)) == 1
}

// CreateCurlecTestOrder creates a sandbox/test Curlec order whose amount is always calculated on the server.
func CreateCurlecTestOrder(ctx context.Context, prop *models.Property, actor *models.User, stayID int64) (CurlecOrderResult, error) {
	svc := services.From(ctx)
	if svc == nil || strings.TrimSpace(svc.CurlecTestKeyID) == "" || strings.TrimSpace(svc.CurlecTestKeySecret) == "" {
		return CurlecOrderResult{}, ErrCurlecNotConfigured
	}

	return db.TransactionValue(ctx, func(ctx context.Context) (CurlecOrderResult, error) {
		stay, err := lockStay(ctx, prop.ID, stayID)
		if err != nil {
			return CurlecOrderResult{}, err
		}
		if !stay.Status.HoldsInventory() {
			return CurlecOrderResult{}, ErrStayNotPostable
		}

		due, folioID, err := computeServerAmountDue(ctx, prop, &stay)
		if err != nil {
			return CurlecOrderResult{}, err
		}
		if due.Sign() <= 0 {
			return CurlecOrderResult{}, ErrCurlecNothingDue
		}

		var createdBy *int64
		if actor != nil {
			createdBy = new(actor.ID)
		}
		account := strings.TrimSpace(svc.CurlecAccount)
		if account == "" {
			account = "primary"
		}

		orderID := "order_test_" + randomHexToken(10)
		gp := models.GatewayPayment{
			PropertyID: prop.ID, StayID: stay.ID, FolioID: folioID,
			GatewayAccount: account, Mode: "test", OrderID: orderID,
			Amount: due.Round(2), Status: models.GatewayPaymentCreated, CreatedBy: createdBy,
		}
		if err := model.Create(ctx, &gp); err != nil {
			return CurlecOrderResult{}, err
		}

		err = LogActivity(ctx, new(prop.ID), actor, "curlec.order_created", "gateway_payment", gp.ID, map[string]any{
			"order_id": orderID, "amount": due.Round(2).String(), "mode": "test",
		})
		return CurlecOrderResult{
			OrderID: orderID, KeyID: svc.CurlecTestKeyID,
			Amount: due.Round(2).String(), Currency: prop.Currency, Mode: "test",
		}, err
	})
}

func computeServerAmountDue(ctx context.Context, prop *models.Property, stay *models.Stay) (numeric.Decimal, *int64, error) {
	stmt, err := BuildFolioStatement(ctx, prop, stay)
	if err != nil {
		return numeric.Decimal{}, nil, err
	}
	due, err := numeric.Parse(stmt.ProjectedTotal)
	if err != nil {
		return numeric.Decimal{}, nil, err
	}
	folio, hasFolio, err := loadActiveFolio(ctx, prop.ID, stay.ID)
	if err != nil {
		return numeric.Decimal{}, nil, err
	}
	if hasFolio {
		return due.Round(2), new(folio.ID), nil
	}
	return due.Round(2), nil, nil
}

type curlecWebhookEnvelope struct {
	Event   string `json:"event"`
	Payload struct {
		Order struct {
			Entity struct {
				ID string `json:"id"`
			} `json:"entity"`
		} `json:"order"`
		Payment struct {
			Entity struct {
				ID      string `json:"id"`
				OrderID string `json:"order_id"`
				Amount  *int64 `json:"amount"` // smallest currency unit (sen)
			} `json:"entity"`
		} `json:"payment"`
	} `json:"payload"`
}

func HandleCurlecTestWebhook(ctx context.Context, eventID string, rawBody []byte) (CurlecWebhookResult, error) {
	cleanEventID := strings.TrimSpace(eventID)
	var env curlecWebhookEnvelope
	if err := json.Unmarshal(rawBody, &env); err != nil {
		return CurlecWebhookResult{}, fmt.Errorf("parse curlec webhook: %w", err)
	}
	if cleanEventID == "" {
		cleanEventID = "evt_" + randomHexToken(10)
	}

	svc := services.From(ctx)
	account := "primary"
	if svc != nil && strings.TrimSpace(svc.CurlecAccount) != "" {
		account = strings.TrimSpace(svc.CurlecAccount)
	}

	return db.TransactionValue(ctx, func(ctx context.Context) (CurlecWebhookResult, error) {
		exists, err := db.SelectOne[bool](ctx, "select exists(select 1 from gateway_events where event_id = ?)", cleanEventID)
		if err != nil {
			return CurlecWebhookResult{}, err
		}
		if exists {
			return CurlecWebhookResult{EventID: cleanEventID, Replayed: true}, nil
		}

		ev := models.GatewayEvent{
			GatewayAccount: account, Mode: "test", EventID: cleanEventID,
			EventType: env.Event, Payload: string(rawBody),
		}
		if err := model.Create(ctx, &ev); err != nil {
			return CurlecWebhookResult{}, err
		}

		applied, err := processCurlecEventTx(ctx, env, string(rawBody))
		if err != nil {
			return CurlecWebhookResult{}, err
		}
		now := date.Now(ctx)
		ev.ProcessedAt = &now
		if err := model.Save(ctx, &ev); err != nil {
			return CurlecWebhookResult{}, err
		}
		return CurlecWebhookResult{EventID: cleanEventID, Applied: applied}, nil
	})
}

func processCurlecEventTx(ctx context.Context, env curlecWebhookEnvelope, rawPayload string) (bool, error) {
	orderID := strings.TrimSpace(env.Payload.Order.Entity.ID)
	if orderID == "" {
		orderID = strings.TrimSpace(env.Payload.Payment.Entity.OrderID)
	}
	if orderID == "" {
		return false, nil
	}

	gp, err := db.SelectOne[models.GatewayPayment](
		ctx, "select * from gateway_payments where order_id = ? and mode = 'test' for update", orderID,
	)
	if db.IsNotFound(err) {
		return false, nil
	}
	if err != nil {
		return false, err
	}

	switch env.Event {
	case "order.paid":
		paid := env.Payload.Payment.Entity.Amount
		if paid == nil || !numeric.New(*paid, 2).Equal(gp.Amount) {
			// Never post an amount the gateway did not confirm; leave the order for staff to check.
			gp.GatewayPayload = &rawPayload
			if err := model.Save(ctx, &gp); err != nil {
				return false, err
			}
			return false, LogActivity(ctx, new(gp.PropertyID), nil, "curlec.amount_mismatch", "gateway_payment", gp.ID, map[string]any{
				"order_id": gp.OrderID, "expected": gp.Amount.String(),
			})
		}
		return settleCurlecOrderPaidTx(ctx, &gp, env.Payload.Payment.Entity.ID, rawPayload)
	case "payment.failed":
		if gp.Status == models.GatewayPaymentCreated {
			gp.Status = models.GatewayPaymentFailed
			gp.GatewayPayload = &rawPayload
			return true, model.Save(ctx, &gp)
		}
		return false, nil
	default:
		return false, nil
	}
}

func settleCurlecOrderPaidTx(ctx context.Context, gp *models.GatewayPayment, gatewayPaymentID, rawPayload string) (bool, error) {
	if gp.Status == models.GatewayPaymentPaid {
		return false, nil
	}

	prop, err := model.Find[models.Property](ctx, gp.PropertyID)
	if err != nil {
		return false, err
	}
	stay, err := lockStay(ctx, prop.ID, gp.StayID)
	if err != nil {
		return false, err
	}
	folio, err := FindOrCreateFolio(ctx, &prop, &stay)
	if err != nil {
		return false, err
	}

	lineKey := "curlec:" + gp.OrderID
	if _, ok, err := findRecordedPayment(ctx, prop.ID, stay.ID, lineKey); err != nil || ok {
		return false, err
	}

	payRef := trimOptional(&gatewayPaymentID)
	quote := PaymentQuoteResult{BillAmount: gp.Amount, TotalToCollect: gp.Amount}
	res, err := writePaymentLedger(ctx, &prop, nil, folio, stay.ID, nil, models.PaymentOnline, "Online (Curlec Test)", quote, RecordPaymentInput{
		Purpose: models.PurposeAdvance, Amount: gp.Amount, Reference: payRef, IdempotencyKey: gp.OrderID,
	}, prop.BusinessDate, lineKey)
	if err != nil {
		return false, err
	}

	gp.FolioID = new(res.Folio.ID)
	gp.Status = models.GatewayPaymentPaid
	gp.GatewayPaymentID = payRef
	gp.GatewayPayload = &rawPayload
	return true, model.Save(ctx, gp)
}
