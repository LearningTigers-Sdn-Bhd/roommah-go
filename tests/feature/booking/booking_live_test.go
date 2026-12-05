package booking_test

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/numeric"

	"app/actions/booking"
	"app/actions/ledger"
	"app/models"
	"app/tests/fixtures"
)

func TestBookingCurlecLiveDepositAndSignedBrowserReturn(t *testing.T) {
	client := testCurlecBooking(t)
	fake := httpclienttest.New(client)
	fake.PreventStrayRequests()
	fake.Respond("curlec.fake.test/v1/orders", httpclienttest.JSON(map[string]any{
		"id": "order_live_booking", "amount": 5000, "currency": "MYR", "status": "created",
	}))
	fx := newDirectBooking(t, client)
	fx.publish(t, client)
	if err := booking.UpdateBookingWebsite(client.Context(), &fx.prop, &fx.owner, "booking-website.settings-updated", func(_ context.Context, settings *models.BookingWebsiteSetting) error {
		settings.DepositPercent = numeric.FromInt(25)
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&fx.owner).From(fx.staff).
		PutJSON(fx.staff+"/payment-mode", map[string]string{"payment_mode": "live"}).AssertRedirect(fx.staff)
	hold, quote := buildHeldBooking(t, client, fx)
	response := client.PostJSON(hold+"/payment", map[string]string{"quote_version": quote.Digest}).AssertOK().
		AssertJSONPath("mode", "live").AssertJSONPath("key_id", "curlec_live_id").AssertJSONPath("amount_sen", 5000)
	var order ledger.CurlecOrderResult
	if err := json.Unmarshal([]byte(response.Body), &order); err != nil {
		t.Fatal(err)
	}
	mac := hmac.New(sha256.New, []byte("curlec_live_secret"))
	mac.Write([]byte("order_live_booking|pay_live_booking"))
	client.PostJSON(order.CallbackURL, map[string]string{
		"razorpay_order_id": order.OrderID, "razorpay_payment_id": "pay_live_booking",
		"razorpay_signature": hex.EncodeToString(mac.Sum(nil)),
	}).AssertOK().AssertInertia("Booking/PaymentReturn")
	client.AssertDatabaseEmpty("payments")
	payload := bookingPaidEvent(order.OrderID, "pay_live_booking", "MYR", 5000)
	fixtures.PostSignedCurlec(client, bookingTestSecret, "booking-live-delivery", payload).AssertOK()
	client.AssertDatabaseEmpty("payments")
	mac = hmac.New(sha256.New, []byte("booking-live-webhook-secret"))
	mac.Write([]byte(payload))
	client.WithHeader("X-Razorpay-Signature", hex.EncodeToString(mac.Sum(nil))).
		WithHeader("X-Razorpay-Event-Id", "booking-live-delivery").
		PostJSON("/api/webhooks/curlec", json.RawMessage(payload)).AssertOK()
	client.AssertDatabaseHas("payments", db.Values{"amount": "50.00", "reference": "pay_live_booking"})
	client.AssertDatabaseHas("stays", db.Values{"property_id": fx.prop.ID, "test_booking": false})
}
