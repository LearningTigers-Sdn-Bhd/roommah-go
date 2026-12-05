package feature_test

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/queuetest"
	"go.laravel.com/webtest"

	"app/actions"
	"app/actions/access"
	"app/jobs"
	"app/models"
	"app/tests"
)

func TestPaymentMethodSurchargeAndTaxMatchesEstatellNumbers(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	prop, owner, stay := seedStayForFolioTests(t, client)

	// Enable a single 8% exclusive SST tax on the property so math matches Estatell's RM 105.40 example.
	_, _ = db.Exec(ctx, "update taxes set enabled = false where property_id = ?", prop.ID)
	if _, err := access.CreateTax(ctx, &prop, &owner, access.TaxInput{
		Name: "Service tax 8%", Code: "SST8", RateType: models.TaxRatePercent, Rate: numeric.MustParse("8.0000"),
		IsInclusive: false, Enabled: true,
	}); err != nil {
		t.Fatalf("create tax: %v", err)
	}

	surchargeItem, err := access.CreateChargeItem(ctx, &prop, &owner, access.ChargeItemInput{
		Name: "Card Fee", Code: "CRDFEE", Category: models.CatFee,
		ChargingUnit: models.ChargingPerItem, AllowOverride: true, Active: true,
	})
	if err != nil {
		t.Fatalf("create surcharge item: %v", err)
	}

	fixedCard, err := access.CreatePaymentMethod(ctx, &prop, &owner, access.PaymentMethodInput{
		Name: "Visa Fixed", Code: "VISAF", Type: models.MethodCard,
		SurchargeType: models.SurchargeFixed, SurchargeValue: numeric.MustParse("5.00"),
		SurchargeChargeItemID: new(surchargeItem.ID), RequiresReference: true, Active: true,
	})
	if err != nil {
		t.Fatalf("create fixed card method: %v", err)
	}

	payURL := "/p/" + prop.Code + "/stays/" + itoa(stay.ID) + "/payments"
	folioURL := "/p/" + prop.Code + "/stays/" + itoa(stay.ID) + "/folio"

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
	pctCard, _ := access.CreatePaymentMethod(ctx, &prop, &owner, access.PaymentMethodInput{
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

	client.ActingAs(&frontDesk).From(folioURL).Post(refundURL, url.Values{
		"amount": {"50.00"}, "payment_method_id": {itoa(bankMethod.ID)}, "reason": {"Guest asked"}, "idempotency_key": {"ref-fd-other"},
	}).AssertInvalid("payment_method_id")

	client.ActingAs(&frontDesk).Post(refundURL, url.Values{
		"amount": {"50.00"}, "idempotency_key": {"ref-fd-same"},
	}).AssertRedirect(folioURL)

	client.ActingAs(&owner).From(folioURL).Post(refundURL, url.Values{
		"amount": {"50.00"}, "payment_method_id": {itoa(cashMethod.ID)}, "reason": {"Cash request"}, "idempotency_key": {"ref-cash-bad"},
	}).AssertInvalid("payment_method_id")

	client.ActingAs(&owner).From(folioURL).Post(refundURL, url.Values{
		"amount": {"100.00"}, "payment_method_id": {itoa(bankMethod.ID)}, "idempotency_key": {"ref-noreason"},
	}).AssertInvalid("reason")

	client.ActingAs(&owner).Post(refundURL, url.Values{
		"amount": {"100.00"}, "payment_method_id": {itoa(bankMethod.ID)}, "reason": {"Card expired"}, "idempotency_key": {"ref-bank-ok"},
	}).AssertRedirect(folioURL)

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

	client.ActingAs(&owner).Post(void1URL, url.Values{
		"notes": {"Wrong amount"}, "idempotency_key": {"void-1"},
	}).AssertRedirect(folioURL)

	client.AssertDatabaseHas("payments", db.Values{
		"refund_of_id": pay1.Payment.ID, "voided": true, "amount": "120.00",
	})
	client.ActingAs(&owner).From(folioURL).Post(void1URL, url.Values{
		"idempotency_key": {"void-1-again"},
	}).AssertInvalid("void")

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

func TestCurlecHTTPGatewayQueuedWebhookAndOnlineRefunds(t *testing.T) {
	const webhookSecret = "whsec_test_sandbox_secret_999"
	client := tests.New(t, laraveltest.Env(map[string]string{
		"CURLEC_BASE_URL":            "https://curlec.fake.test",
		"CURLEC_TEST_KEY_ID":         "rzp_test_roommah_123",
		"CURLEC_TEST_KEY_SECRET":     "rzp_test_secret_456",
		"CURLEC_TEST_WEBHOOK_SECRET": webhookSecret,
	}))
	httpFake := httpclienttest.New(client).
		Respond("curlec.fake.test/v1/orders", httpclienttest.JSON(map[string]any{
			"id": "order_curlec_real_001", "amount": 40000, "currency": "MYR", "status": "created",
		})).
		Respond("curlec.fake.test/v1/payments/*/refund", httpclienttest.JSON(map[string]any{
			"id": "rfnd_curlec_001", "payment_id": "pay_test_777", "amount": 15000, "status": "pending",
		}))

	ctx := client.Context()
	prop, owner, stay := seedStayForFolioTests(t, client)
	_, _ = db.Exec(ctx, "update taxes set enabled = false where property_id = ?", prop.ID)

	// Browser sends tampered amount "1.00"; server calls Curlec HTTP API with exact 40000 sen (RM 400.00).
	orderRes := client.ActingAs(&owner).Post("/p/"+prop.Code+"/stays/"+itoa(stay.ID)+"/curlec-orders", url.Values{
		"amount": {"1.00"},
	})
	orderRes.AssertStatus(201)

	var created actions.CurlecOrderResult
	if err := json.Unmarshal([]byte(orderRes.Body), &created); err != nil {
		t.Fatalf("decode curlec order: %v", err)
	}
	if created.OrderID != "order_curlec_real_001" || created.Amount != "400.00" || created.KeyID != "rzp_test_roommah_123" {
		t.Fatalf("unexpected curlec order: %+v", created)
	}
	httpFake.AssertSent(func(req *httpclienttest.Request) bool {
		return req.Method == http.MethodPost && req.URL == "https://curlec.fake.test/v1/orders"
	})

	curlecPaid := func(amountSen string) string {
		return `{"event":"order.paid","payload":{"order":{"entity":{"id":"order_curlec_real_001"}},"payment":{"entity":{"id":"pay_test_777","order_id":"order_curlec_real_001","amount":` + amountSen + `}}}}`
	}

	// Bad signature returns 400 and writes nothing.
	client.WithHeader("X-Razorpay-Signature", "bad-sig").
		WithHeader("X-Razorpay-Event-Id", "evt_bad_1").
		PostJSON("/api/webhooks/curlec/test", json.RawMessage(curlecPaid("40000"))).
		AssertStatus(400)
	client.AssertDatabaseCount("gateway_events", 0)

	// Short paid amount posts nothing and logs mismatch.
	postSignedCurlec(client, webhookSecret, "evt_short_1", curlecPaid("100")).AssertOK()
	client.AssertDatabaseCount("payments", 0)
	client.AssertDatabaseHas("gateway_payments", db.Values{"order_id": "order_curlec_real_001", "status": "created"})

	// Valid order.paid webhook posts online payment once; replay is idempotent.
	postSignedCurlec(client, webhookSecret, "evt_paid_1", curlecPaid("40000")).AssertOK()
	postSignedCurlec(client, webhookSecret, "evt_paid_1", curlecPaid("40000")).AssertOK()
	client.AssertDatabaseCount("payments", 1)
	client.AssertDatabaseHas("payments", db.Values{"method": "online", "amount": "400.00", "reference": "pay_test_777"})

	verifyOnlineRefundFlow(t, client, httpFake, webhookSecret, &prop, &owner, stay.ID)
}

func verifyOnlineRefundFlow(
	t *testing.T,
	client *laraveltest.Client,
	httpFake *httpclienttest.Fake,
	webhookSecret string,
	prop *models.Property,
	owner *models.User,
	stayID int64,
) {
	t.Helper()
	ctx := client.Context()
	online, err := model.Query[models.Payment]().WhereEq("method", "online").First(ctx)
	if err != nil {
		t.Fatal(err)
	}

	// Online payments cannot be voided directly.
	if _, err := actions.VoidPayment(ctx, prop, owner, stayID, online.ID, "void-online-1", nil); !errors.Is(err, actions.ErrOnlinePaymentCannotVoid) {
		t.Fatalf("expected ErrOnlinePaymentCannotVoid, got %v", err)
	}

	// Request online refund via gateway: creates pending gateway_refunds row, does NOT post folio line yet.
	res, err := actions.RefundPayment(ctx, prop, owner, stayID, online.ID, actions.RefundPaymentInput{
		Amount: numeric.MustParse("150.00"), IdempotencyKey: "online-ref-1",
	})
	if err != nil || res.PendingGatewayRefund == nil {
		t.Fatalf("expected pending gateway refund, got res=%+v err=%v", res, err)
	}
	client.AssertDatabaseHas("gateway_refunds", db.Values{
		"gateway_refund_id": "rfnd_curlec_001", "status": "pending", "amount": "150.00",
	})
	client.AssertDatabaseCount("payments", 1)
	httpFake.AssertSent(func(req *httpclienttest.Request) bool {
		return req.Method == http.MethodPost && req.URL == "https://curlec.fake.test/v1/payments/pay_test_777/refund"
	})

	// Pending refund counts against refundable limit (remaining 250.00, so 250.01 fails) and blocks CloseFolio.
	if _, err := actions.RefundPayment(ctx, prop, owner, stayID, online.ID, actions.RefundPaymentInput{
		Amount: numeric.MustParse("250.01"), IdempotencyKey: "online-ref-over",
	}); !errors.Is(err, actions.ErrRefundExceedsPayment) {
		t.Fatalf("expected ErrRefundExceedsPayment, got %v", err)
	}
	if _, err := actions.CloseFolio(ctx, prop, owner, stayID); !errors.Is(err, actions.ErrOnlineRefundPending) {
		t.Fatalf("expected ErrOnlineRefundPending, got %v", err)
	}

	// Webhook refund.processed completes the refund and posts the immutable folio refund line once.
	refundPayload := `{"event":"refund.processed","payload":{"refund":{"entity":{"id":"rfnd_curlec_001","payment_id":"pay_test_777","amount":15000,"status":"processed"}}}}`
	postSignedCurlec(client, webhookSecret, "evt_ref_done_1", refundPayload).AssertOK()
	postSignedCurlec(client, webhookSecret, "evt_ref_done_1", refundPayload).AssertOK()

	client.AssertDatabaseHas("gateway_refunds", db.Values{"gateway_refund_id": "rfnd_curlec_001", "status": "processed"})
	client.AssertDatabaseHas("payments", db.Values{
		"refund_of_id": online.ID, "method": "online", "amount": "150.00", "refund_number": "RFN-" + prop.Code + "-00001",
	})
}

func TestCurlecWebhookQueuesJobAndDisabledWhenKeysMissing(t *testing.T) {
	const webhookSecret = "whsec_queue_test_123"
	client := tests.New(t, laraveltest.Env(map[string]string{
		"CURLEC_BASE_URL":            "https://curlec.fake.test",
		"CURLEC_TEST_KEY_ID":         "rzp_test_q",
		"CURLEC_TEST_KEY_SECRET":     "rzp_test_q_sec",
		"CURLEC_TEST_WEBHOOK_SECRET": webhookSecret,
	}))
	queued := queuetest.New(client)

	payload := `{"event":"payment.failed","payload":{"payment":{"entity":{"id":"pay_fail_1","order_id":"order_unknown"}}}}`
	postSignedCurlec(client, webhookSecret, "evt_q_1", payload).AssertOK()

	queued.AssertPushed(func(j queuetest.Job[jobs.ProcessCurlecEvent]) bool {
		return j.Job.EventRowID > 0
	})

	ev, err := model.Query[models.GatewayEvent]().WhereEq("event_id", "evt_q_1").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.Attempt(jobs.ProcessCurlecEvent{EventRowID: ev.ID}).AssertSucceeded()

	// Missing Curlec keys disables online orders cleanly with exact message, without crashing, and flags property settings.
	clientNoKeys := tests.New(t, laraveltest.Env(map[string]string{
		"CURLEC_TEST_KEY_ID":         "",
		"CURLEC_TEST_KEY_SECRET":     "",
		"CURLEC_TEST_WEBHOOK_SECRET": "",
	}))
	prop, owner, stay := seedStayForFolioTests(t, clientNoKeys)
	res := clientNoKeys.ActingAs(&owner).Post("/p/"+prop.Code+"/stays/"+itoa(stay.ID)+"/curlec-orders", nil)
	res.AssertStatus(422).AssertSee("Online payments are off: Curlec keys are not set.")
	clientNoKeys.ActingAs(&owner).Get("/p/" + prop.Code + "/settings/property").
		AssertOK().
		AssertSee(`"onlinePaymentsEnabled":false`)
}

func postSignedCurlec(client *laraveltest.Client, secret, eventID, payload string) *webtest.Response {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(payload))
	return client.WithHeader("X-Razorpay-Signature", hex.EncodeToString(mac.Sum(nil))).
		WithHeader("X-Razorpay-Event-Id", eventID).
		PostJSON("/api/webhooks/curlec/test", json.RawMessage(payload))
}

func TestPaymentRefundAndCurlecRoutesEnforcePermissionsAndIsolation(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{
		"CURLEC_BASE_URL":            "https://curlec.fake.test",
		"CURLEC_TEST_KEY_ID":         "rzp_test_1",
		"CURLEC_TEST_KEY_SECRET":     "rzp_test_sec",
		"CURLEC_TEST_WEBHOOK_SECRET": "whsec_perm_1",
	}))
	httpclienttest.New(client).Respond("curlec.fake.test/*", httpclienttest.JSON(map[string]any{"id": "order_perm_1"}))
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
