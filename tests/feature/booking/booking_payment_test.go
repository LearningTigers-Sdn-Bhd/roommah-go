package booking_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mail"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions/booking"
	"app/actions/ledger"
	"app/mails"
	"app/models"
	"app/tests"
	"app/tests/fixtures"
)

const bookingTestSecret = "booking-test-webhook-secret"

func testCurlecBooking(t *testing.T) *laraveltest.Client {
	t.Helper()
	client := tests.New(t, laraveltest.Env(map[string]string{
		"CURLEC_BASE_URL":            "https://curlec.fake.test",
		"CURLEC_TEST_KEY_ID":         "curlec_test_id",
		"CURLEC_TEST_KEY_SECRET":     "curlec_test_secret",
		"CURLEC_TEST_WEBHOOK_SECRET": bookingTestSecret,
		"CURLEC_LIVE_KEY_ID":         "curlec_live_id",
		"CURLEC_LIVE_KEY_SECRET":     "curlec_live_secret",
		"CURLEC_LIVE_WEBHOOK_SECRET": "booking-live-webhook-secret",
	}))
	return client
}

func buildHeldBooking(t *testing.T, client *laraveltest.Client, fx directBookingFixture) (string, booking.BookingQuote) {
	t.Helper()
	quote := fx.quote(t, client)
	created := client.PostJSON(fx.base+"/holds", fx.holdInput(quote)).AssertCreated()
	var data struct{ Token string }
	if err := json.Unmarshal([]byte(created.Body), &data); err != nil || data.Token == "" {
		t.Fatalf("invalid hold response: %s (%v)", created.Body, err)
	}
	return fx.base + "/holds/" + data.Token, quote
}

func bookingPaidEvent(order, pay, currency string, sen int) string {
	return fmt.Sprintf(`{"event":"order.paid","payload":{"order":{"entity":{"id":%q}},"payment":{"entity":{"id":%q,"order_id":%q,"amount":%d,"currency":%q}}}}`,
		order, pay, order, sen, currency)
}

func TestBookingCurlecChargesServerTotalAndPostsOnce(t *testing.T) {
	client := testCurlecBooking(t)
	fake := httpclienttest.New(client)
	fake.PreventStrayRequests()
	fake.Respond("curlec.fake.test/v1/orders", httpclienttest.JSON(map[string]any{
		"id": "order_booking", "amount": 20000, "currency": "MYR", "status": "created",
	}))
	email := mailtest.New(client)
	fx := newDirectBooking(t, client)
	fx.publish(t, client)
	hold, quote := buildHeldBooking(t, client, fx)
	bodied := map[string]string{"quote_version": quote.Digest, "amount": "0.01"}
	client.PostJSON(hold+"/confirm", bodied).AssertStatus(http.StatusConflict)
	for i := 0; i < 2; i++ {
		client.PostJSON(hold+"/payment", bodied).AssertOK().AssertJSONPath("amount", "200.00").AssertJSONPath("order_id", "order_booking")
	}
	fake.AssertSentCount(1)
	fixtures.PostSignedCurlec(client, bookingTestSecret, "booking-wrong-amount", bookingPaidEvent("order_booking", "pay_booking", "MYR", 19999)).AssertOK()
	fixtures.PostSignedCurlec(client, bookingTestSecret, "booking-wrong-currency", bookingPaidEvent("order_booking", "pay_booking", "SGD", 20000)).AssertOK()
	client.AssertDatabaseEmpty("payments")
	for _, eventID := range []string{"booking-paid", "booking-paid", "booking-paid-two"} {
		fixtures.PostSignedCurlec(client, bookingTestSecret, eventID, bookingPaidEvent("order_booking", "pay_booking", "MYR", 20000)).AssertOK()
	}
	client.AssertDatabaseCount("payments", 1)
	client.AssertDatabaseHas("payments", db.Values{"amount": "200.00", "method": "online"})
	client.AssertDatabaseHas("stays", db.Values{"property_id": fx.prop.ID, "unit_id": fx.unit.ID, "test_booking": true})
	var manage string
	email.AssertQueued(func(m mails.BookingConfirmation, queued mail.QueuedEmail) bool {
		manage = m.ActionURL
		return queued.HasTo("aisyah@example.test") && manage != ""
	})
	client.Get(manage).AssertOK().AssertInertia("Booking/Manage")
	client.Get(manage + "&ignored=1").AssertForbidden()
	stay, err := model.Query[models.Stay]().WhereEq("property_id", fx.prop.ID).First(client.Context())
	if err != nil || stay.ShortCode == nil {
		t.Fatalf("confirmed booking has no short code: %v", err)
	}
	client.PostJSON(fx.base+"/bookings/find", map[string]string{"short_code": *stay.ShortCode, "email": "wrong@example.test"}).AssertNotFound()
	client.PostJSON(fx.base+"/bookings/find", map[string]string{"short_code": *stay.ShortCode, "email": "AISYAH@example.test"}).AssertOK().AssertSee("manage_url")

	client.AssertDatabaseHas("booking_holds", db.Values{"property_id": fx.prop.ID, "status": "confirmed", "guest_details": nil})
}

func TestBookingCurlecRequotesBeforePaymentAndHandlesLateSettlement(t *testing.T) {
	client := testCurlecBooking(t)
	fake := httpclienttest.New(client)
	fake.PreventStrayRequests()
	fake.Respond("curlec.fake.test/v1/orders", httpclienttest.JSON(map[string]any{
		"id": "order_booking_late", "amount": 30000, "currency": "MYR", "status": "created",
	}))
	fake.Respond("curlec.fake.test/v1/payments/*/refund", httpclienttest.JSON(map[string]any{
		"id": "refund_late", "payment_id": "pay_booking_late", "amount": 30000, "status": "pending",
	}))
	fx := newDirectBooking(t, client)
	fx.publish(t, client)
	hold, quote := buildHeldBooking(t, client, fx)
	ctx := client.Context()
	if _, err := db.Exec(ctx, "update rate_plans set nightly_rate = 150 where id = ?", fx.plan.ID); err != nil {
		t.Fatal(err)
	}
	request := map[string]string{"quote_version": quote.Digest}
	changed := client.PostJSON(hold+"/payment", request).AssertStatus(http.StatusConflict).AssertJSONPath("error.current_total", "300.00")
	var updated struct {
		Error struct{ Quote booking.BookingQuote }
	}
	if err := json.Unmarshal([]byte(changed.Body), &updated); err != nil {
		t.Fatal(err)
	}
	request["quote_version"] = updated.Error.Quote.Digest
	client.PostJSON(hold+"/payment", request).AssertOK().AssertJSONPath("amount", "300.00")
	client.Travel(21 * time.Minute)
	arrival, _ := date.Parse("2026-10-20")
	if _, err := ledger.CreateStay(client.Context(), &fx.prop, &fx.owner, ledger.CreateStayInput{
		UnitTypeID: fx.kind.ID, RatePlanID: fx.plan.ID, ArrivalDate: arrival, DepartureDate: arrival.AddDays(2),
		Adults: 2, GuestName: "Existing guest",
	}); err != nil {
		t.Fatal(err)
	}
	fixtures.PostSignedCurlec(client, bookingTestSecret, "late-booking-paid", bookingPaidEvent("order_booking_late", "pay_booking_late", "MYR", 30000)).AssertOK()
	client.AssertDatabaseHas("stays", db.Values{"property_id": fx.prop.ID, "unit_id": nil, "overbooked": true, "status": "cancelled"})
	client.AssertDatabaseHas("payments", db.Values{"amount": "300.00", "reference": "pay_booking_late"})
	client.AssertDatabaseHas("staff_notifications", db.Values{"property_id": fx.prop.ID, "notification_type": models.NotifChannelBookingCancelled})
	client.AssertDatabaseHas("gateway_refunds", db.Values{"property_id": fx.prop.ID, "amount": "300.00", "status": "pending"})
	if err := booking.SubmitQueuedBookingRefunds(client.Context()); err != nil {
		t.Fatal(err)
	}
	fake.AssertSentCount(2)
}

func TestBookingCancellationKeepsSavedTermsAndRefunds92(t *testing.T) {
	client := testCurlecBooking(t)
	fake := httpclienttest.New(client)
	fake.PreventStrayRequests()
	fake.Respond("curlec.fake.test/v1/orders", httpclienttest.JSON(map[string]any{
		"id": "order_cancel", "amount": 20000, "currency": "MYR", "status": "created",
	}))
	fake.Respond("curlec.fake.test/v1/payments/*/refund", httpclienttest.JSON(map[string]any{
		"id": "refund_cancel", "payment_id": "pay_cancel", "amount": 9200, "status": "pending",
	}))
	fx := newDirectBooking(t, client)
	fx.publish(t, client)
	setBookingFee(t, client, fx, "50")
	hold, quote := buildHeldBooking(t, client, fx)
	client.PostJSON(hold+"/payment", map[string]string{"quote_version": quote.Digest}).AssertOK()
	fixtures.PostSignedCurlec(client, bookingTestSecret, "paid-booking-to-cancel", bookingPaidEvent("order_cancel", "pay_cancel", "MYR", 20000)).AssertOK()
	setBookingFee(t, client, fx, "0")
	ctx := client.Context()
	if err := model.Create(ctx, &models.Tax{
		PropertyID: fx.prop.ID, Name: "Service tax 8%", Code: "SST8", RateType: models.TaxRatePercent,
		Rate: numeric.FromInt(8), Enabled: true,
	}); err != nil {
		t.Fatal(err)
	}
	row, err := model.Query[models.BookingHold]().WhereEq("property_id", fx.prop.ID).First(ctx)
	if err != nil || row.StayID == nil {
		t.Fatalf("expected confirmed stay: %+v %v", row, err)
	}
	if _, err := booking.CancelDirectBooking(ctx, &fx.prop, row, numeric.MustParse("200.00")); err == nil {
		t.Fatal("cancellation accepted an outdated refund")
	}
	result, err := booking.CancelDirectBooking(ctx, &fx.prop, row, numeric.MustParse("92.00"))
	if err != nil || !result.Refund.Equal(numeric.MustParse("92.00")) || !result.Fee.Equal(numeric.MustParse("108.00")) {
		t.Fatalf("unexpected cancellation: %+v, %v", result, err)
	}
	client.AssertDatabaseHas("gateway_refunds", db.Values{"property_id": fx.prop.ID, "status": "pending", "amount": "92.00"})
	fixtures.PostSignedCurlec(client, bookingTestSecret, "booking-refunded", `{"event":"refund.processed","payload":{"refund":{"entity":{"id":"refund_cancel","payment_id":"pay_cancel","amount":9200}}}}`).AssertOK()
	client.AssertDatabaseHas("gateway_refunds", db.Values{"property_id": fx.prop.ID, "status": "processed", "amount": "92.00"})
	client.AssertDatabaseHas("stays", db.Values{"id": *row.StayID, "status": "cancelled"})
}

func setBookingFee(t *testing.T, client *laraveltest.Client, fx directBookingFixture, value string) {
	t.Helper()
	err := booking.UpdateBookingWebsite(client.Context(), &fx.prop, &fx.owner, "booking-website.settings-updated", func(_ context.Context, s *models.BookingWebsiteSetting) error {
		s.CancellationDays = 14
		s.CancellationPercent = numeric.MustParse(value)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
