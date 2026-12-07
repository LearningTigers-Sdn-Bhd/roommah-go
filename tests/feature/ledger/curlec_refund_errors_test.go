package ledger_test

import (
	"errors"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions/gateway"
	"app/actions/ledger"
	"app/models"
	"app/tests"
)

func TestCurlecRefundTimeoutStaysPendingAndRefusalFails(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{
		"CURLEC_BASE_URL":            "https://curlec.fake.test",
		"CURLEC_TEST_KEY_ID":         "rzp_test_k",
		"CURLEC_TEST_KEY_SECRET":     "rzp_test_s",
		"CURLEC_TEST_WEBHOOK_SECRET": "whsec_t",
	}))
	httpclienttest.New(client).PreventStrayRequests().
		Respond("curlec.fake.test/v1/orders", httpclienttest.JSON(map[string]any{
			"id": "order_err_001", "amount": 40000, "currency": "MYR", "status": "created",
		})).
		Respond("curlec.fake.test/v1/payments/*/refund", httpclienttest.NewSequence(
			httpclienttest.Status(503),
			httpclienttest.JSON(map[string]any{"error": map[string]any{"description": "bad amount"}}).WithStatus(400),
		))

	ctx := client.Context()
	prop, owner, stay := seedStayForFolioTests(t, client)
	_, _ = db.Exec(ctx, "update taxes set enabled = false where property_id = ?", prop.ID)

	order, err := ledger.CreateCurlecTestOrder(ctx, &prop, &owner, stay.ID)
	if err != nil {
		t.Fatal(err)
	}
	stored, err := ledger.StoreCurlecWebhookEvent(ctx, "evt_err_paid",
		[]byte(`{"event":"order.paid","payload":{"payment":{"entity":{"id":"pay_err_1","order_id":"`+order.OrderID+`","amount":40000}}}}`))
	if err != nil {
		t.Fatal(err)
	}
	if err := gateway.ProcessCurlecEvent(ctx, stored.EventRowID); err != nil {
		t.Fatal(err)
	}
	online, err := model.Query[models.Payment]().WhereEq("method", "online").First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	refund := func(key, amount string) error {
		_, err := ledger.RefundPayment(ctx, &prop, &owner, stay.ID, online.ID, ledger.RefundPaymentInput{
			Amount: numeric.MustParse(amount), IdempotencyKey: key,
		})
		return err
	}

	// 503: the guest may be refunded already, so the row stays Pending and still holds the amount.
	if err := refund("timeout-1", "100.00"); !errors.Is(err, ledger.ErrCurlecRefundUnconfirmed) {
		t.Fatalf("expected ErrCurlecRefundUnconfirmed, got %v", err)
	}
	client.AssertDatabaseHas("gateway_refunds", db.Values{"idempotency_key": "timeout-1", "status": "pending"})
	if err := refund("over-1", "300.01"); !errors.Is(err, ledger.ErrRefundExceedsPayment) {
		t.Fatalf("expected ErrRefundExceedsPayment, got %v", err)
	}

	// 400: Curlec refused, so the row is Failed and frees the amount.
	if err := refund("refused-1", "50.00"); !errors.Is(err, ledger.ErrCurlecRefundFailed) {
		t.Fatalf("expected ErrCurlecRefundFailed, got %v", err)
	}
	client.AssertDatabaseHas("gateway_refunds", db.Values{"idempotency_key": "refused-1", "status": "failed"})
	client.AssertDatabaseHas("staff_notifications", db.Values{"user_id": owner.ID, "notification_type": "online_refund_needs_attention",
		"title": "Online refund of MYR 50.00 failed"})
	client.AssertDatabaseCount("staff_notifications", 1)
}
