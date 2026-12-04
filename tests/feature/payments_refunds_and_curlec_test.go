package feature_test

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/webtest"

	"app/actions"
	"app/models"
	"app/tests"
)

func TestPaymentMethodSurchargeAndTaxMatchesEstatellNumbers(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	prop, owner, stay := seedStayForFolioTests(t, client)

	// Enable a single 8% exclusive SST tax on the property so math matches Estatell's RM 105.40 example.
	_, _ = db.Exec(ctx, "update taxes set enabled = false where property_id = ?", prop.ID)
	if _, err := actions.CreateTax(ctx, &prop, &owner, actions.TaxInput{
		Name: "Service tax 8%", Code: "SST8", RateType: models.TaxRatePercent, Rate: numeric.MustParse("8.0000"),
		IsInclusive: false, Enabled: true,
	}); err != nil {
		t.Fatalf("create tax: %v", err)
	}

	surchargeItem, err := actions.CreateChargeItem(ctx, &prop, &owner, actions.ChargeItemInput{
		Name: "Card Fee", Code: "CRDFEE", Category: models.CatFee,
		ChargingUnit: models.ChargingPerItem, AllowOverride: true, Active: true,
	})
	if err != nil {
		t.Fatalf("create surcharge item: %v", err)
	}

	fixedCard, err := actions.CreatePaymentMethod(ctx, &prop, &owner, actions.PaymentMethodInput{
		Name: "Visa Fixed", Code: "VISAF", Type: models.MethodCard,
		SurchargeType: models.SurchargeFixed, SurchargeValue: numeric.MustParse("5.00"),
		SurchargeChargeItemID: new(surchargeItem.ID), RequiresReference: true, Active: true,
	})
	if err != nil {
		t.Fatalf("create fixed card method: %v", err)
	}

	payURL := "/p/" + prop.Code + "/stays/" + itoa(stay.ID) + "/payments"
	folioURL := "/p/" + prop.Code + "/stays/" + itoa(stay.ID) + "/folio"

	// Missing reference is refused when requires_reference is true.
	client.ActingAs(&owner).From(folioURL).Post(payURL, url.Values{
		"payment_method_id": {itoa(fixedCard.ID)}, "purpose": {"settlement"},
		"amount": {"100.00"}, "idempotency_key": {"card-noref"},
	}).AssertInvalid("reference")

	// Fixed RM 5.00 surcharge + 8% SST RM 0.40 on RM 100.00 bill => total collected 105.40, balance -100.00.
	client.ActingAs(&owner).Post(payURL, url.Values{
		"payment_method_id": {itoa(fixedCard.ID)}, "purpose": {"settlement"},
		"amount": {"100.00"}, "reference": {"AUTH-9988"}, "idempotency_key": {"card-fixed-1"},
	}).AssertRedirect(folioURL)

	pay, err := model.Query[models.Payment]().WhereEq("property_id", prop.ID).First(ctx)
	if err != nil {
		t.Fatalf("load payment: %v", err)
	}
	if pay.Amount.Round(2).String() != "105.40" || pay.SurchargeLineID == nil {
		t.Fatalf("expected total collected 105.40 with surcharge line, got amount=%s surcharge=%v", pay.Amount.String(), pay.SurchargeLineID)
	}
	assertBalance(t, ctx, pay.FolioID, "-100.00")

	// Percent surcharge 2.00% on RM 100.00 => fee 2.00 + 8% SST 0.16 => total 102.16.
	pctCard, _ := actions.CreatePaymentMethod(ctx, &prop, &owner, actions.PaymentMethodInput{
		Name: "Master Pct", Code: "MCTP", Type: models.MethodCard,
		SurchargeType: models.SurchargePercent, SurchargeValue: numeric.MustParse("2.00"),
		SurchargeChargeItemID: new(surchargeItem.ID), RequiresReference: true, Active: true,
	})
	q, err := actions.QuotePayment(ctx, &prop, &pctCard, numeric.MustParse("100.00"))
	if err != nil {
		t.Fatalf("quote pct: %v", err)
	}
	if q.Surcharge.String() != "2.00" || q.SurchargeTax.String() != "0.16" || q.TotalToCollect.String() != "102.16" {
		t.Fatalf("unexpected percent quote: %+v", q)
	}
}

func TestRefundsOtherMethodRulesAndCashOnlyRestriction(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	prop, owner, stay := seedStayForFolioTests(t, client)
	frontDesk := createStaffWithRole(t, client, prop, models.RoleOperations)

	cashMethod, _ := model.Query[models.PaymentMethodConfig]().WhereEq("property_id", prop.ID).WhereEq("type", models.MethodCash).First(ctx)
	cardMethod, _ := model.Query[models.PaymentMethodConfig]().WhereEq("property_id", prop.ID).WhereEq("type", models.MethodCard).First(ctx)
	bankMethod, _ := model.Query[models.PaymentMethodConfig]().WhereEq("property_id", prop.ID).WhereEq("type", models.MethodBankTransfer).First(ctx)

	ref := "CARD-001"
	recorded, err := actions.RecordPayment(ctx, &prop, &owner, stay.ID, actions.RecordPaymentInput{
		PaymentMethodID: new(cardMethod.ID), Purpose: models.PurposeAdvance,
		Amount: numeric.MustParse("200.00"), Reference: &ref, IdempotencyKey: "pay-card-1",
	})
	if err != nil {
		t.Fatalf("record card payment: %v", err)
	}

	folioURL := "/p/" + prop.Code + "/stays/" + itoa(stay.ID) + "/folio"
	refundURL := "/p/" + prop.Code + "/stays/" + itoa(stay.ID) + "/payments/" + itoa(recorded.Payment.ID) + "/refunds"

	// Front desk can refund to original method, but not to another method.
	client.ActingAs(&frontDesk).From(folioURL).Post(refundURL, url.Values{
		"amount": {"50.00"}, "payment_method_id": {itoa(bankMethod.ID)}, "reason": {"Guest asked"}, "idempotency_key": {"ref-fd-other"},
	}).AssertInvalid("payment_method_id")

	client.ActingAs(&frontDesk).Post(refundURL, url.Values{
		"amount": {"50.00"}, "idempotency_key": {"ref-fd-same"},
	}).AssertRedirect(folioURL)

	// Card payment can never be refunded in cash, even by owner with payment.refund-other-method.
	client.ActingAs(&owner).From(folioURL).Post(refundURL, url.Values{
		"amount": {"50.00"}, "payment_method_id": {itoa(cashMethod.ID)}, "reason": {"Cash request"}, "idempotency_key": {"ref-cash-bad"},
	}).AssertInvalid("payment_method_id")

	// Owner refunding Card -> Bank Transfer requires a reason, then succeeds and issues sequential RFN-.
	client.ActingAs(&owner).From(folioURL).Post(refundURL, url.Values{
		"amount": {"100.00"}, "payment_method_id": {itoa(bankMethod.ID)}, "idempotency_key": {"ref-noreason"},
	}).AssertInvalid("reason")

	client.ActingAs(&owner).Post(refundURL, url.Values{
		"amount": {"100.00"}, "payment_method_id": {itoa(bankMethod.ID)}, "reason": {"Card expired"}, "idempotency_key": {"ref-bank-ok"},
	}).AssertRedirect(folioURL)

	// Over-refund beyond remaining RM 50.00 is refused.
	client.ActingAs(&owner).From(folioURL).Post(refundURL, url.Values{
		"amount": {"50.01"}, "idempotency_key": {"ref-over"},
	}).AssertInvalid("amount")

	client.AssertDatabaseHas("payments", db.Values{
		"refund_of_id":  recorded.Payment.ID,
		"refund_number": "RFN-" + prop.Code + "-00002",
		"method":        "bank_transfer",
		"refund_reason": "Card expired",
	})
	logs, _ := model.Query[models.ActivityLog]().WhereEq("property_id", prop.ID).WhereEq("event", "payment.refunded").Count(ctx)
	if logs != 2 {
		t.Fatalf("expected 2 payment.refunded logs, got %d", logs)
	}
}

func TestSameDayVoidPaymentAndNextDayRefusal(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	prop, owner, stay := seedStayForFolioTests(t, client)

	pay1, err := actions.RecordCashPayment(ctx, &prop, &owner, stay.ID, actions.RecordPaymentInput{
		Purpose: models.PurposeAdvance, Amount: numeric.MustParse("120.00"), IdempotencyKey: "void-pay-1",
	})
	if err != nil {
		t.Fatalf("record pay1: %v", err)
	}
	pay2, err := actions.RecordCashPayment(ctx, &prop, &owner, stay.ID, actions.RecordPaymentInput{
		Purpose: models.PurposeAdvance, Amount: numeric.MustParse("80.00"), IdempotencyKey: "void-pay-2",
	})
	if err != nil {
		t.Fatalf("record pay2: %v", err)
	}

	folioURL := "/p/" + prop.Code + "/stays/" + itoa(stay.ID) + "/folio"
	void1URL := "/p/" + prop.Code + "/stays/" + itoa(stay.ID) + "/payments/" + itoa(pay1.Payment.ID) + "/voids"
	void2URL := "/p/" + prop.Code + "/stays/" + itoa(stay.ID) + "/payments/" + itoa(pay2.Payment.ID) + "/voids"

	// Same-day void succeeds and writes payment.voided activity log.
	client.ActingAs(&owner).Post(void1URL, url.Values{
		"notes": {"Wrong amount"}, "idempotency_key": {"void-1"},
	}).AssertRedirect(folioURL)

	client.AssertDatabaseHas("payments", db.Values{
		"refund_of_id": pay1.Payment.ID, "voided": true, "amount": "120.00",
	})
	// Second void on already-voided payment fails.
	client.ActingAs(&owner).From(folioURL).Post(void1URL, url.Values{
		"idempotency_key": {"void-1-again"},
	}).AssertInvalid("void")

	// Advance business date -> same-day void on yesterday's payment is refused.
	if _, err := actions.RunNightAudit(ctx, &prop, &owner, models.AuditTriggerManual, false, ""); err != nil {
		t.Fatalf("advance date: %v", err)
	}
	client.ActingAs(&owner).From(folioURL).Post(void2URL, url.Values{
		"idempotency_key": {"void-2-late"},
	}).AssertInvalid("void")

	logs, _ := model.Query[models.ActivityLog]().
		WhereEq("property_id", prop.ID).WhereEq("event", "payment.voided").WhereEq("causer_id", owner.ID).Count(ctx)
	if logs != 1 {
		t.Fatalf("expected 1 payment.voided log, got %d", logs)
	}
}

func TestCurlecSandboxServerAmountSignedWebhookAndIdempotency(t *testing.T) {
	const webhookSecret = "whsec_test_sandbox_secret_999"
	client := tests.New(t, laraveltest.Env(map[string]string{
		"CURLEC_TEST_KEY_ID":         "rzp_test_roommah_123",
		"CURLEC_TEST_KEY_SECRET":     "rzp_test_secret_456",
		"CURLEC_TEST_WEBHOOK_SECRET": webhookSecret,
	}))
	ctx := client.Context()
	prop, owner, stay := seedStayForFolioTests(t, client)
	_, _ = db.Exec(ctx, "update taxes set enabled = false where property_id = ?", prop.ID)

	// Browser sends tampered amount "1.00"; server ignores it and computes exact RM 400.00 due.
	orderRes := client.ActingAs(&owner).Post("/p/"+prop.Code+"/stays/"+itoa(stay.ID)+"/curlec-orders", url.Values{
		"amount": {"1.00"},
	})
	orderRes.AssertStatus(201)

	var created actions.CurlecOrderResult
	if err := json.Unmarshal([]byte(orderRes.Body), &created); err != nil {
		t.Fatalf("decode curlec order: %v", err)
	}
	if created.Amount != "400.00" || created.Mode != "test" || created.KeyID != "rzp_test_roommah_123" {
		t.Fatalf("unexpected curlec order: %+v", created)
	}

	curlecPaid := func(amountSen string) string {
		return `{"event":"order.paid","payload":{"order":{"entity":{"id":"` + created.OrderID + `"}},"payment":{"entity":{"id":"pay_test_777","order_id":"` + created.OrderID + `","amount":` + amountSen + `}}}}`
	}
	payload := curlecPaid("40000")

	// Bad signature returns 400 and writes nothing.
	client.WithHeader("X-Razorpay-Signature", "bad-sig").
		WithHeader("X-Razorpay-Event-Id", "evt_bad_1").
		PostJSON("/api/webhooks/curlec/test", json.RawMessage(payload)).
		AssertStatus(400)
	client.AssertDatabaseCount("gateway_events", 0)
	client.AssertDatabaseCount("payments", 0)

	// A signed event whose paid amount differs from the order posts nothing.
	postSignedCurlec(client, webhookSecret, "evt_short_1", curlecPaid("100")).AssertOK()
	client.AssertDatabaseCount("payments", 0)
	client.AssertDatabaseHas("gateway_payments", db.Values{"order_id": created.OrderID, "status": "created"})

	// Valid HMAC-SHA256 signature stores raw payload and posts online payment once.
	postSignedCurlec(client, webhookSecret, "evt_paid_1", payload).AssertOK()
	client.AssertDatabaseCount("gateway_events", 2)
	client.AssertDatabaseHas("gateway_payments", db.Values{
		"order_id": created.OrderID, "mode": "test", "status": "paid", "gateway_payment_id": "pay_test_777",
	})
	client.AssertDatabaseHas("payments", db.Values{
		"property_id": prop.ID, "method": "online", "amount": "400.00", "reference": "pay_test_777",
	})

	// Duplicate webhook delivery with same event_id is idempotent no-op.
	postSignedCurlec(client, webhookSecret, "evt_paid_1", payload).AssertOK()
	client.AssertDatabaseCount("gateway_events", 2)
	client.AssertDatabaseCount("payments", 1)

	assertOnlineRefundRefused(t, client, &prop, &owner, stay.ID)
}

func postSignedCurlec(client *laraveltest.Client, secret, eventID, payload string) *webtest.Response {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(payload))
	return client.WithHeader("X-Razorpay-Signature", hex.EncodeToString(mac.Sum(nil))).
		WithHeader("X-Razorpay-Event-Id", eventID).
		PostJSON("/api/webhooks/curlec/test", json.RawMessage(payload))
}

// No gateway refund exists yet, so an online payment cannot be refunded to itself.
func assertOnlineRefundRefused(t *testing.T, client *laraveltest.Client, prop *models.Property, owner *models.User, stayID int64) {
	t.Helper()
	online, err := model.Query[models.Payment]().WhereEq("method", "online").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	_, err = actions.RefundPayment(client.Context(), prop, owner, stayID, online.ID, actions.RefundPaymentInput{
		Amount: numeric.MustParse("10.00"), IdempotencyKey: "online-refund-1",
	})
	if !errors.Is(err, actions.ErrOnlineRefundNotBuilt) {
		t.Fatalf("expected ErrOnlineRefundNotBuilt, got %v", err)
	}
}

func TestPaymentRefundAndCurlecRoutesEnforcePermissionsAndIsolation(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{
		"CURLEC_TEST_KEY_ID":     "rzp_test_1",
		"CURLEC_TEST_KEY_SECRET": "rzp_test_sec",
	}))
	ctx := client.Context()
	propA, ownerA, stayA := seedStayForFolioTests(t, client)
	propB, ownerB, _ := seedStayForFolioTests(t, client)

	payA, err := actions.RecordCashPayment(ctx, &propA, &ownerA, stayA.ID, actions.RecordPaymentInput{
		Purpose: models.PurposeAdvance, Amount: numeric.MustParse("50.00"), IdempotencyKey: "perm-pay-a",
	})
	if err != nil {
		t.Fatalf("record payA: %v", err)
	}

	cleaner := createStaffWithRole(t, client, propA, models.RoleCleaning)
	client.ActingAs(&cleaner).Post("/p/"+propA.Code+"/stays/"+itoa(stayA.ID)+"/curlec-orders", nil).AssertStatus(403)
	client.ActingAs(&cleaner).Post("/p/"+propA.Code+"/stays/"+itoa(stayA.ID)+"/payments/"+itoa(payA.Payment.ID)+"/refunds", url.Values{
		"amount": {"10.00"}, "idempotency_key": {"c-ref"},
	}).AssertStatus(403)
	client.ActingAs(&cleaner).Post("/p/"+propA.Code+"/stays/"+itoa(stayA.ID)+"/payments/"+itoa(payA.Payment.ID)+"/voids", url.Values{
		"idempotency_key": {"c-void"},
	}).AssertStatus(403)

	client.ActingAs(&ownerB).Post("/p/"+propB.Code+"/stays/"+itoa(stayA.ID)+"/curlec-orders", nil).AssertStatus(404)
	client.ActingAs(&ownerB).Post("/p/"+propB.Code+"/stays/"+itoa(stayA.ID)+"/payments/"+itoa(payA.Payment.ID)+"/refunds", url.Values{
		"amount": {"10.00"}, "idempotency_key": {"b-ref"},
	}).AssertStatus(404)
	client.ActingAs(&ownerB).Post("/p/"+propB.Code+"/stays/"+itoa(stayA.ID)+"/payments/"+itoa(payA.Payment.ID)+"/voids", url.Values{
		"idempotency_key": {"b-void"},
	}).AssertStatus(404)
}
