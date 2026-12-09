package ledger

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions/core"
	"app/integrations/curlec"
	"app/models"
	"app/services"
)

var (
	ErrCurlecNotConfigured = errors.New("Online payments are off: Curlec keys are not set.")
	ErrCurlecNothingDue    = errors.New("no positive balance or unposted room total is due for this stay")
	ErrCurlecBadSignature  = errors.New("invalid Curlec webhook signature")
	ErrCurlecRefundFailed  = errors.New("Curlec rejected the refund request")
	// The guest may already be refunded, so staff must not refund again.
	ErrCurlecRefundUnconfirmed = errors.New("Curlec did not confirm the refund. It stays pending until Curlec reports back; do not refund again.")
)

type CurlecOrderResult struct {
	AmountSen   int64  `json:"amount_sen,omitempty"`
	CallbackURL string `json:"callback_url,omitempty"`
	OrderID     string `json:"order_id"`
	KeyID       string `json:"key_id"`
	Amount      string `json:"amount"`
	Currency    string `json:"currency"`
	Mode        string `json:"mode"`
}

type CurlecWebhookStoreResult struct {
	EventRowID int64
	EventID    string
	Replayed   bool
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

func DecimalToSen(d numeric.Decimal) (int64, error) {
	scaled := d.Round(2).Mul(numeric.FromInt(100)).Round(0)
	return strconv.ParseInt(scaled.String(), 10, 64)
}

// CreateCurlecTestOrder creates a real Curlec order via the gateway interface using the server-calculated amount.
func CreateCurlecTestOrder(ctx context.Context, prop *models.Property, actor *models.User, stayID int64) (CurlecOrderResult, error) {
	svc := services.From(ctx)
	if !svc.CurlecConfigured() {
		return CurlecOrderResult{}, ErrCurlecNotConfigured
	}
	if err := EnsureBusinessDateOpen(ctx, prop.ID, prop.BusinessDate); err != nil {
		return CurlecOrderResult{}, err
	}

	stay, err := model.Query[models.Stay]().WhereEq("id", stayID).WhereEq("property_id", prop.ID).First(ctx)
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
	amountSen, err := DecimalToSen(due)
	if err != nil {
		return CurlecOrderResult{}, err
	}

	gwOrder, err := svc.Curlec.CreateOrder(ctx, curlec.CreateOrderInput{
		AmountSen: amountSen,
		Currency:  prop.Currency,
		Receipt:   fmt.Sprintf("stay-%d-%s", stay.ID, core.RandomHexToken(4)),
		Notes:     map[string]string{"app": "roommah", "stay_reference": stay.Reference},
	})
	if err != nil {
		return CurlecOrderResult{}, err
	}

	return saveCreatedCurlecOrder(ctx, prop, actor, stay.ID, folioID, svc, gwOrder.ID, due)
}

func saveCreatedCurlecOrder(
	ctx context.Context,
	prop *models.Property,
	actor *models.User,
	stayID int64,
	folioID *int64,
	svc *services.Services,
	orderID string,
	due numeric.Decimal,
) (CurlecOrderResult, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (CurlecOrderResult, error) {
		var createdBy *int64
		if actor != nil {
			createdBy = new(actor.ID)
		}
		account := strings.TrimSpace(svc.CurlecAccount)
		if account == "" {
			account = "primary"
		}
		gp := models.GatewayPayment{
			PropertyID: prop.ID, StayID: &stayID, FolioID: folioID,
			GatewayAccount: account, Mode: "test", OrderID: orderID,
			Amount: due.Round(2), Status: models.GatewayPaymentCreated, CreatedBy: createdBy,
		}
		if err := model.Create(ctx, &gp); err != nil {
			return CurlecOrderResult{}, err
		}
		err := core.LogActivity(ctx, new(prop.ID), actor, "curlec.order_created", "gateway_payment", gp.ID, map[string]any{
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

type CurlecWebhookEnvelope struct {
	Event   string `json:"event"`
	Payload struct {
		Order struct {
			Entity struct {
				ID string `json:"id"`
			} `json:"entity"`
		} `json:"order"`
		Payment struct {
			Entity struct {
				Currency string `json:"currency"`
				ID       string `json:"id"`
				OrderID  string `json:"order_id"`
				Amount   *int64 `json:"amount"`
			} `json:"entity"`
		} `json:"payment"`
		Refund struct {
			Entity struct {
				ID        string            `json:"id"`
				PaymentID string            `json:"payment_id"`
				Amount    *int64            `json:"amount"`
				Status    string            `json:"status"`
				Notes     map[string]string `json:"notes"`
			} `json:"entity"`
		} `json:"refund"`
	} `json:"payload"`
}

// StoreCurlecWebhookEvent persists the raw signed webhook payload idempotently so a queued job can process it.
func StoreCurlecWebhookEvent(ctx context.Context, eventID string, rawBody []byte) (CurlecWebhookStoreResult, error) {
	return StoreCurlecWebhookForMode(ctx, models.GatewayTest, eventID, rawBody)
}

func StoreCurlecWebhookForMode(ctx context.Context, mode models.GatewayMode, eventID string, rawBody []byte) (CurlecWebhookStoreResult, error) {
	var env CurlecWebhookEnvelope
	if err := json.Unmarshal(rawBody, &env); err != nil {
		return CurlecWebhookStoreResult{}, fmt.Errorf("parse curlec webhook: %w", err)
	}
	cleanEventID := strings.TrimSpace(eventID)
	if cleanEventID == "" {
		cleanEventID = "evt_" + core.RandomHexToken(10)
	}
	svc := services.From(ctx)
	account := "primary"
	if svc != nil && strings.TrimSpace(svc.CurlecAccount) != "" {
		account = strings.TrimSpace(svc.CurlecAccount)
	}

	return db.TransactionValue(ctx, func(ctx context.Context) (CurlecWebhookStoreResult, error) {
		existing, err := model.Query[models.GatewayEvent]().WhereEq("gateway_account", account).WhereEq("mode", mode).WhereEq("event_id", cleanEventID).First(ctx)
		if err == nil {
			return CurlecWebhookStoreResult{
				EventRowID: existing.ID, EventID: existing.EventID, Replayed: existing.ProcessedAt != nil,
			}, nil
		}
		if !db.IsNotFound(err) {
			return CurlecWebhookStoreResult{}, err
		}

		ev := models.GatewayEvent{
			GatewayAccount: account, Mode: string(mode), EventID: cleanEventID,
			EventType: env.Event, Payload: string(rawBody),
		}
		if err := model.Create(ctx, &ev); err != nil {
			return CurlecWebhookStoreResult{}, err
		}
		return CurlecWebhookStoreResult{EventRowID: ev.ID, EventID: ev.EventID, Replayed: false}, nil
	})
}

func SettleCurlecOrderPaidTx(ctx context.Context, gp *models.GatewayPayment, gatewayPaymentID, rawPayload string) error {
	if gp.Status == models.GatewayPaymentPaid {
		return nil
	}

	prop, err := model.Find[models.Property](ctx, gp.PropertyID)
	if err != nil {
		return err
	}
	stay, err := LockStay(ctx, prop.ID, *gp.StayID)
	if err != nil {
		return err
	}
	purpose := models.PurposeAdvance
	if gp.StayPaymentPurpose != nil {
		purpose = *gp.StayPaymentPurpose
	}
	res, err := postCurlecStayPayment(ctx, &prop, stay, gp.Amount, gp.OrderID, gatewayPaymentID, "curlec:"+gp.OrderID, purpose)
	if err != nil {
		return err
	}
	gp.FolioID = new(res.Folio.ID)
	gp.Status = models.GatewayPaymentPaid
	gp.GatewayPaymentID = core.TrimOptional(&gatewayPaymentID)
	gp.GatewayPayload = &rawPayload
	if err := model.Save(ctx, gp); err != nil {
		return err
	}
	if stay.ConciergeWalkInKey != nil && stay.KioskWalkInExpiresAt != nil && stay.Status == models.StayConfirmed {
		stay.KioskWalkInExpiresAt = nil
		if err := model.Save(ctx, &stay); err != nil {
			return err
		}
		return AnnounceGuestWalkInTx(ctx, &prop, stay)
	}
	return nil
}
