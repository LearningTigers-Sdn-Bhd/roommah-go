package ledger

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions/core"
	"app/integrations/curlec"
	"app/models"
	"app/services"
)

var ErrCurlecGuestOrderPending = errors.New("An earlier payment is still open for this stay. Ask your host to verify it before paying again.")
var ErrCurlecGuestPaymentPending = errors.New("Curlec has not confirmed this payment yet. Refresh your stay page before paying again.")
var ErrCurlecGuestOrderUnavailable = errors.New("Curlec could not open checkout. Try again or contact your host to pay.")

func StartCurlecGuestOrder(ctx context.Context, p *models.Property, stay models.Stay, amount numeric.Decimal, mode models.GatewayMode, purpose models.PaymentPurpose) (CurlecOrderResult, error) {
	if err := EnsureBusinessDateOpen(ctx, p.ID, p.BusinessDate); err != nil {
		return CurlecOrderResult{}, err
	}
	svc := services.From(ctx)
	gateway, keyID, _ := svc.CurlecFor(mode)
	if gateway == nil {
		return CurlecOrderResult{}, ErrCurlecNotConfigured
	}
	existing, err := model.Query[models.GatewayPayment]().WhereEq("property_id", p.ID).
		WhereEq("stay_id", stay.ID).WhereNotNull("stay_payment_purpose").
		WhereIn("status", []models.GatewayPaymentStatus{models.GatewayPaymentCreated, models.GatewayPaymentFailed}).
		OrderByDesc("id").First(ctx)
	if err == nil {
		if !existing.Amount.Equal(amount) || existing.Mode != string(mode) {
			if existing.Status != models.GatewayPaymentFailed {
				return CurlecOrderResult{}, ErrCurlecGuestOrderPending
			}
		} else {
			return guestOrderResult(p, existing, keyID)
		}
	} else if !db.IsNotFound(err) {
		return CurlecOrderResult{}, err
	}
	sen, err := DecimalToSen(amount)
	if err != nil {
		return CurlecOrderResult{}, err
	}
	order, err := gateway.CreateOrder(ctx, curlec.CreateOrderInput{
		AmountSen: sen, Currency: p.Currency, Receipt: fmt.Sprintf("stay-%d-%s", stay.ID, core.RandomHexToken(4)),
		Notes: map[string]string{"app": "roommah", "stay_reference": stay.Reference},
	})
	if err != nil || strings.TrimSpace(order.ID) == "" {
		return CurlecOrderResult{}, ErrCurlecGuestOrderUnavailable
	}

	gp := models.GatewayPayment{
		PropertyID: p.ID, StayID: &stay.ID, StayPaymentPurpose: &purpose, GatewayAccount: curlecAccount(svc),
		Mode: string(mode), OrderID: order.ID, Amount: amount, Status: models.GatewayPaymentCreated,
	}
	if err := model.Create(ctx, &gp); err != nil {
		return CurlecOrderResult{}, err
	}
	if err := core.LogActivity(ctx, &p.ID, nil, "concierge.payment_started", "gateway_payment", gp.ID,
		map[string]any{"order_id": gp.OrderID, "amount": gp.Amount.String(), "mode": mode}); err != nil {
		return CurlecOrderResult{}, err
	}
	return guestOrderResult(p, gp, keyID)
}

func curlecAccount(svc *services.Services) string {
	if account := strings.TrimSpace(svc.CurlecAccount); account != "" {
		return account
	}
	return "primary"
}

func guestOrderResult(p *models.Property, gp models.GatewayPayment, key string) (CurlecOrderResult, error) {
	amount, err := DecimalToSen(gp.Amount)
	return CurlecOrderResult{
		OrderID: gp.OrderID, KeyID: key, Amount: gp.Amount.String(), AmountSen: amount, Currency: p.Currency, Mode: gp.Mode,
	}, err
}

func ConfirmCurlecGuestOrder(ctx context.Context, p *models.Property, stayID int64, orderID, paymentID, signature string) error {
	account := curlecAccount(services.From(ctx))
	query := model.Query[models.GatewayPayment]().WhereEq("property_id", p.ID).WhereEq("stay_id", stayID).
		WhereEq("gateway_account", account).WhereEq("order_id", orderID).WhereNotNull("stay_payment_purpose")
	gp, err := query.First(ctx)
	if err != nil {
		return err
	}
	svc := services.From(ctx)
	secret := svc.CurlecTestKeySecret
	if gp.Mode == string(models.GatewayLive) {
		secret = svc.CurlecLiveKeySecret
	}
	if !VerifyCurlecSignature([]byte(gp.OrderID+"|"+paymentID), signature, secret) {
		return ErrCurlecBadSignature
	}
	if gp.Status == models.GatewayPaymentPaid {
		return nil
	}
	gateway, _, _ := svc.CurlecFor(models.GatewayMode(gp.Mode))
	if gateway == nil {
		return ErrCurlecNotConfigured
	}
	payment, err := gateway.FetchPayment(ctx, paymentID)
	if err != nil || !payment.Captured || payment.Status != "captured" || payment.ID != paymentID ||
		payment.OrderID != gp.OrderID || payment.Currency != p.Currency || !numeric.New(payment.Amount, 2).Equal(gp.Amount) {
		return ErrCurlecGuestPaymentPending
	}
	raw, err := json.Marshal(payment)
	if err != nil {
		return err
	}
	return db.Transaction(ctx, func(ctx context.Context) error {
		locked, err := db.SelectOne[models.GatewayPayment](ctx, "select * from gateway_payments where property_id = ? and id = ? for update", p.ID, gp.ID)
		if err != nil {
			return err
		}
		return SettleCurlecOrderPaidTx(ctx, &locked, payment.ID, string(raw))
	})
}
