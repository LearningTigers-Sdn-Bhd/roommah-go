package guestapp_test

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/url"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/urls"

	"app/actions/core"
	"app/actions/guestapp"
	"app/actions/ledger"
	"app/database/factories"
	"app/models"
	"app/tests"
	"app/tests/fixtures"
)

func TestConciergeCheckOutAndRefundRequestsHaveDistinctStayGates(t *testing.T) {
	client := tests.New(t)
	client.FreezeSecond()
	fx := fixtures.CreateStayFixture(client)
	stay := fixtures.CreateBookedStay(t, fx, fx.Prop.BusinessDate, fx.Prop.BusinessDate.AddDays(1), client)
	setConciergeStayStatus(t, client, &stay, models.StayCheckedIn)
	ctx := client.Context()
	page, _ := core.BuildGuestConciergeURL(ctx, &fx.Prop, stay.ID)
	checkout := conciergeAction(t, client, fx.Prop, stay.ID, "check-out-request")
	refund := conciergeAction(t, client, fx.Prop, stay.ID, "refund-request")
	other := client.Create(factories.Property)
	foreign := conciergeAction(t, client, other, stay.ID, "check-out-request")
	client.Post(foreign, nil).AssertNotFound()
	client.Post(fmt.Sprintf("/guest/%s/stays/%d/check-out-request", fx.Prop.Code, stay.ID), nil).AssertForbidden()
	client.Get(page).AssertInertia("Guest/Concierge").AssertProp("actions.checkout.url", checkout).
		AssertPropMissing("actions.refund")
	client.Post(checkout, nil).AssertRedirect(page)
	client.AssertDatabaseHas("guest_requests", db.Values{
		"property_id": fx.Prop.ID, "stay_id": stay.ID, "type": models.GuestRequestCheckOut, "opened_by": nil,
	})
	client.Get(page).AssertInertia("Guest/Concierge").AssertProp("actions.checkout.status", "Open").
		AssertPropMissing("actions.checkout.url")
	client.From(page).Post(checkout, nil).AssertInvalid("request_check_out")

	setConciergeStayStatus(t, client, &stay, models.StayCheckedOut)
	details := url.Values{"details": {"Please review the deposit."}}
	client.From(page).Post(checkout, nil).AssertInvalid("request_check_out")
	client.From(page).Post(refund, details).AssertInvalid("request_refund")
	if _, err := guestapp.SaveConciergeSettings(ctx, &fx.Prop, &fx.User, guestapp.ConciergeSettingsInput{RefundRequestsEnabled: new(true)}); err != nil {
		t.Fatal(err)
	}
	client.Post(refund, details).AssertRedirect(page)
	client.From(page).Post(refund, details).AssertInvalid("request_refund")
	client.AssertDatabaseHas("guest_requests", db.Values{"stay_id": stay.ID, "type": models.GuestRequestRefund})
	client.AssertDatabaseCount("guest_requests", 2)
	client.AssertDatabaseCount("payments", 0)
}

func TestConciergeCheckInRequiresIDAndRM100Deposit(t *testing.T) {
	client := tests.New(t)
	fx := fixtures.CreateStayFixture(client)
	ctx := client.Context()
	client.TravelTo(fx.Prop.BusinessDate.In(core.PropertyLocation(ctx, fx.Prop.ID)).Add(17 * time.Hour))
	stay := fixtures.CreateBookedStay(t, fx, fx.Prop.BusinessDate, fx.Prop.BusinessDate.AddDays(1), client)
	page, _ := core.BuildGuestConciergeURL(ctx, &fx.Prop, stay.ID)
	checkin := conciergeAction(t, client, fx.Prop, stay.ID, "check-in")
	_, err := guestapp.SaveConciergeSettings(ctx, &fx.Prop, &fx.User, guestapp.ConciergeSettingsInput{
		SecurityDepositAmount: new(numeric.FromInt(100)),
	})
	if err != nil {
		t.Fatal(err)
	}
	client.Get(page).AssertInertia("Guest/Concierge").AssertProp("actions.amountDue", "100.00")
	client.From(page).Post(checkin, nil).AssertInvalid("check_in")
	doc := models.GuestIdentityDocument{
		PropertyID: fx.Prop.ID, GuestID: stay.GuestID, DocType: models.DocPassport,
		NumberEncrypted: "unused", NumberBlindIndex: "unique-id", NumberLast4: "4567",
		FrontScanPath: new("example.jpg"),
	}
	if err := model.Create(ctx, &doc); err != nil {
		t.Fatal(err)
	}
	client.From(page).Post(checkin, nil).AssertInvalid("check_in")
	if _, err := ledger.RecordPayment(ctx, &fx.Prop, &fx.User, stay.ID, ledger.RecordPaymentInput{
		PaymentMethodID: new(conciergeCashMethod(t, client, fx.Prop.ID)), Amount: numeric.FromInt(100), Purpose: models.PurposeAdvance,
	}); err != nil {
		t.Fatal(err)
	}
	terms, err := ledger.ActiveRegistrationTerms(ctx, &fx.Prop)
	if err != nil {
		t.Fatal(err)
	}
	ids := make([]int64, 0, len(terms.Items))
	for _, item := range terms.Items {
		ids = append(ids, item.ID)
	}
	if _, err := guestapp.SignRegistrationCard(ctx, &fx.Prop, stay, guestapp.SignRegistrationCardInput{
		SignerName: "Aisyah Wong", TickedItemIDs: ids,
	}); err != nil {
		t.Fatal(err)
	}
	client.From(page).Post(checkin, nil).AssertRedirect(page).AssertInertia("Guest/Concierge").
		AssertProp("concierge.stay.status.value", "checked_in")
	client.Post(checkin, nil).AssertRedirect(page)
	client.AssertDatabaseHas("stays", db.Values{"id": stay.ID, "status": models.StayCheckedIn})
}

func TestConciergeCurlecSettlesPostedBalanceOnce(t *testing.T) {
	const secret = "curlec-test-key"
	const webhook = "curlec-test-webhook"
	client := tests.New(t, laraveltest.Env(map[string]string{
		"CURLEC_BASE_URL": "https://curlec.fake.test", "CURLEC_TEST_KEY_ID": "test-key",
		"CURLEC_TEST_KEY_SECRET": secret, "CURLEC_TEST_WEBHOOK_SECRET": webhook,
	}))
	client.FreezeSecond()
	httpFake := httpclienttest.New(client).PreventStrayRequests().
		Respond("curlec.fake.test/v1/orders", httpclienttest.JSON(map[string]any{"id": "order_100", "amount": 10000, "currency": "MYR"})).
		Respond("curlec.fake.test/v1/payments/pay_100", httpclienttest.JSON(map[string]any{
			"id": "pay_100", "order_id": "order_100", "currency": "MYR", "amount": 10000, "status": "captured", "captured": true,
		}))
	fx := fixtures.CreateStayFixture(client)
	stay := fixtures.CreateBookedStay(t, fx, fx.Prop.BusinessDate, fx.Prop.BusinessDate.AddDays(1), client)
	setConciergeStayStatus(t, client, &stay, models.StayCheckedIn)
	ctx := client.Context()
	if _, err := guestapp.SaveConciergeSettings(ctx, &fx.Prop, &fx.User, guestapp.ConciergeSettingsInput{TestPaymentsEnabled: new(true)}); err != nil {
		t.Fatal(err)
	}
	folio, err := ledger.FindOrCreateFolio(ctx, &fx.Prop, &stay)
	if err != nil {
		t.Fatal(err)
	}
	client.Create(factories.FolioLine.For("folio", folio), func(line *models.FolioLine) {
		line.Amount = numeric.FromInt(150)
		line.UnitAmount = line.Amount
	})
	if _, err := ledger.RecordPayment(ctx, &fx.Prop, &fx.User, stay.ID, ledger.RecordPaymentInput{
		PaymentMethodID: new(conciergeCashMethod(t, client, fx.Prop.ID)), Amount: numeric.FromInt(50), Purpose: models.PurposeSettlement,
	}); err != nil {
		t.Fatal(err)
	}
	submit := conciergeAction(t, client, fx.Prop, stay.ID, "payment")
	page, _ := core.BuildGuestConciergeURL(ctx, &fx.Prop, stay.ID)
	client.Get(page).AssertInertia("Guest/Concierge").AssertProp("actions.amountDue", "100.00")
	res := client.PostJSON(submit, map[string]any{"amount": "1.00"}).AssertCreated()
	var order ledger.CurlecOrderResult
	if err := json.Unmarshal([]byte(res.Body), &order); err != nil {
		t.Fatal(err)
	}
	if order.AmountSen != 10000 || order.CallbackURL == "" {
		t.Fatalf("unexpected Curlec order: %+v", order)
	}
	client.PostJSON(submit, map[string]any{}).AssertCreated()
	httpFake.AssertSentCount(1)
	confirmConciergePayment(t, client, order.CallbackURL, secret, page)
	payload := `{"event":"order.paid","payload":{"order":{"entity":{"id":"order_100"}},"payment":{"entity":{"id":"pay_100","order_id":"order_100","amount":10000,"currency":"MYR"}}}}`
	fixtures.PostSignedCurlec(client, webhook, "evt_concierge_100", payload).AssertOK()
	client.AssertDatabaseCount("payments", 2)
	client.AssertDatabaseHas("payments", db.Values{"folio_id": folio.ID, "method": "online", "purpose": "settlement", "amount": "100.00"})
	client.Get(page).AssertInertia("Guest/Concierge").AssertProp("concierge.folio.balance", "0.00").AssertPropMissing("actions.paymentUrl")
}

func confirmConciergePayment(t *testing.T, client *laraveltest.Client, callback, key, page string) {
	t.Helper()
	body := url.Values{"razorpay_order_id": {"order_100"}, "razorpay_payment_id": {"pay_100"}, "razorpay_signature": {"bad"}}
	client.Post(callback, body).AssertStatus(400)
	mac := hmac.New(sha256.New, []byte(key))
	mac.Write([]byte("order_100|pay_100"))
	body.Set("razorpay_signature", hex.EncodeToString(mac.Sum(nil)))
	client.WithoutRedirects().Post(callback, body).AssertStatus(303).AssertRedirect(page)
}

func setConciergeStayStatus(t *testing.T, client *laraveltest.Client, stay *models.Stay, status models.StayStatus) {
	t.Helper()
	stay.Status = status
	if err := model.Save(client.Context(), stay); err != nil {
		t.Fatal(err)
	}
}

func conciergeAction(t *testing.T, client *laraveltest.Client, p models.Property, stayID int64, action string) string {
	t.Helper()
	link, err := urls.TemporarySignedURL(client.Context(), fmt.Sprintf("/guest/%s/stays/%d/%s", p.Code, stayID, action), core.GuestLinkLifetime, nil)
	if err != nil {
		t.Fatal(err)
	}
	return link
}

func conciergeCashMethod(t *testing.T, client *laraveltest.Client, propertyID int64) int64 {
	t.Helper()
	prop, err := model.Find[models.Property](client.Context(), propertyID)
	if err != nil {
		t.Fatal(err)
	}
	if err := ledger.SeedPropertyDefaults(client.Context(), &prop); err != nil {
		t.Fatal(err)
	}
	method, err := model.Query[models.PaymentMethodConfig]().WhereEq("property_id", propertyID).
		WhereEq("type", models.MethodCash).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	return method.ID
}
