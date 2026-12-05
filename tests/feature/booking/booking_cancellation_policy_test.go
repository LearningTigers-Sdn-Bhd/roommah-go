package booking_test

import (
	"errors"
	"testing"
	"time"

	"go.laravel.com/httpclienttest"
	"go.laravel.com/model"

	"app/actions/booking"
	"app/models"
	"app/tests/fixtures"
)

func TestBookingFixedCancellationUsesSavedNoticeThreshold(t *testing.T) {
	client := testCurlecBooking(t)
	gateway := httpclienttest.New(client)
	gateway.PreventStrayRequests()
	gateway.Respond("curlec.fake.test/v1/orders", httpclienttest.JSON(map[string]any{
		"id": "order_fixed_fee", "amount": 20000, "currency": "MYR", "status": "created",
	}))
	fx := newDirectBooking(t, client)
	fx.publish(t, client)
	setTieredBookingPolicy(t, client, fx, "fixed", []map[string]any{
		{"days_before": 10, "value": "0.00"}, {"days_before": 7, "value": "100.00"}, {"days_before": 1, "value": "200.00"},
	})
	holdURL, quote := buildHeldBooking(t, client, fx)
	client.PostJSON(holdURL+"/payment", map[string]string{"quote_version": quote.Digest}).AssertOK()
	fixtures.PostSignedCurlec(client, bookingTestSecret, "paid-fixed-fee", bookingPaidEvent("order_fixed_fee", "pay_fixed_fee", "MYR", 20000)).AssertOK()
	setTieredBookingPolicy(t, client, fx, "free", nil)
	addBookingCancellationTax(t, client, fx)
	hold := storedBookingHold(t, client, fx)
	stay, err := model.Find[models.Stay](client.Context(), *hold.StayID)
	if err != nil {
		t.Fatal(err)
	}
	preview, err := booking.PreviewBookingCancellation(client.Context(), &fx.prop, hold, stay)
	if err != nil || preview.Fee.String() != "108.00" || preview.Refund.String() != "92.00" {
		t.Fatalf("fixed cancellation preview = %+v (%v)", preview, err)
	}
	client.Travel(3 * 24 * time.Hour)
	_, err = booking.PreviewBookingCancellation(client.Context(), &fx.prop, hold, stay)
	if !errors.Is(err, booking.ErrBookingContactProperty) {
		t.Fatalf("fee above captured amount should require staff: %v", err)
	}
	client.AssertDatabaseEmpty("gateway_refunds")
}
