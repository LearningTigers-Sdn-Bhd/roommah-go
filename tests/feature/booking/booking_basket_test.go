package booking_test

import (
	"encoding/json"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions/booking"
	"app/actions/ledger"
	"app/database/factories"
	"app/models"
	"app/tests/fixtures"
)

func TestBookingBasketCharges400OnceAndRefunds184AcrossFolios(t *testing.T) {
	client := testCurlecBooking(t)
	gateway := bookingBasketGateway(t, client, 18400)
	fx := newDirectBooking(t, client)
	second := client.Create(factories.Unit.For("property", fx.prop).For("unit_type", fx.kind))
	fx.publish(t, client)
	setTieredBookingPolicy(t, client, fx, "percent", []map[string]any{
		{"days_before": 10, "value": "0.00"}, {"days_before": 0, "value": "50.00"},
	})
	holdURL, quote := holdTwoBookingUnits(t, client, fx)
	client.GetJSON(fx.base+"/availability?arrival=2026-10-20&departure=2026-10-22&adults=2&children=0").
		AssertOK().AssertJSONCount("offers", 0)
	for range 2 {
		client.PostJSON(holdURL+"/payment", map[string]string{"quote_version": quote.Digest}).
			AssertOK().AssertJSONPath("amount_sen", 40000)
	}
	payload := bookingPaidEvent("order_basket", "pay_basket", "MYR", 40000)
	fixtures.PostSignedCurlec(client, bookingTestSecret, "basket-paid", payload).AssertOK()
	fixtures.PostSignedCurlec(client, bookingTestSecret, "basket-paid-again", payload).AssertOK()
	client.AssertDatabaseCount("gateway_payments", 1).AssertDatabaseCount("payments", 2)
	client.AssertDatabaseHas("stays", db.Values{"property_id": fx.prop.ID, "unit_id": fx.unit.ID, "status": "confirmed"})
	client.AssertDatabaseHas("stays", db.Values{"property_id": fx.prop.ID, "unit_id": second.ID, "status": "confirmed"})
	client.AssertDatabaseHas("payments", db.Values{"amount": "200.00", "reference": "pay_basket"})
	gateway.AssertSentCount(1)
	setTieredBookingPolicy(t, client, fx, "free", nil)
	addBookingCancellationTax(t, client, fx)
	hold := storedBookingHold(t, client, fx)
	stay, err := model.Find[models.Stay](client.Context(), *hold.StayID)
	if err != nil {
		t.Fatal(err)
	}
	preview, err := booking.PreviewBookingCancellation(client.Context(), &fx.prop, hold, stay)
	if err != nil || preview.Fee.String() != "216.00" || preview.Refund.String() != "184.00" {
		t.Fatalf("group cancellation preview = %+v (%v)", preview, err)
	}
	if _, err := booking.CancelDirectBooking(client.Context(), &fx.prop, hold, numeric.MustParse("184.00")); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseCount("gateway_refunds", 1).AssertDatabaseCount("gateway_refund_parts", 2)
	client.AssertDatabaseHas("gateway_refund_parts", db.Values{"property_id": fx.prop.ID, "amount": "92.00"})
	gateway.AssertSentCount(2)
	fixtures.PostSignedCurlec(client, bookingTestSecret, "basket-refunded", `{"event":"refund.processed","payload":{"refund":{"entity":{"id":"refund_basket","payment_id":"pay_basket","amount":18400}}}}`).AssertOK()
	fixtures.PostSignedCurlec(client, bookingTestSecret, "basket-refunded-again", `{"event":"refund.processed","payload":{"refund":{"entity":{"id":"refund_basket","payment_id":"pay_basket","amount":18400}}}}`).AssertOK()
	client.AssertDatabaseCount("payments", 4).AssertDatabaseHas("stays", db.Values{"unit_id": second.ID, "status": "cancelled"})
}

func TestBookingBasketLatePaymentRefundsTheWholeBasket(t *testing.T) {
	client := testCurlecBooking(t)
	gateway := bookingBasketGateway(t, client, 40000)
	fx := newDirectBooking(t, client)
	client.Create(factories.Unit.For("property", fx.prop).For("unit_type", fx.kind))
	fx.publish(t, client)
	holdURL, quote := holdTwoBookingUnits(t, client, fx)
	client.PostJSON(holdURL+"/payment", map[string]string{"quote_version": quote.Digest}).AssertOK()
	client.Travel(21 * time.Minute)
	arrival, _ := date.Parse("2026-10-20")
	otherStay, err := ledger.CreateStay(client.Context(), &fx.prop, &fx.owner, ledger.CreateStayInput{
		UnitTypeID: fx.kind.ID, RatePlanID: fx.plan.ID, ArrivalDate: arrival, DepartureDate: arrival.AddDays(2),
		Adults: 2, GuestName: "Existing guest",
	})
	if err != nil {
		t.Fatal(err)
	}
	fixtures.PostSignedCurlec(client, bookingTestSecret, "late-basket", bookingPaidEvent("order_basket", "pay_basket", "MYR", 40000)).AssertOK()
	client.AssertDatabaseHas("stays", db.Values{"id": otherStay.ID, "status": "confirmed"})
	client.AssertDatabaseHas("booking_holds", db.Values{"property_id": fx.prop.ID, "status": "expired"})
	client.AssertDatabaseHas("gateway_refunds", db.Values{"amount": "400.00", "status": "pending"})
	client.AssertDatabaseCount("gateway_refund_parts", 2)
	if err := booking.SubmitQueuedBookingRefunds(client.Context()); err != nil {
		t.Fatal(err)
	}
	gateway.AssertSentCount(2)
}

func bookingBasketGateway(t *testing.T, client *laraveltest.Client, refund int64) *httpclienttest.Fake {
	t.Helper()
	gateway := httpclienttest.New(client)
	gateway.PreventStrayRequests()
	gateway.Respond("curlec.fake.test/v1/orders", httpclienttest.JSON(map[string]any{
		"id": "order_basket", "amount": 40000, "currency": "MYR", "status": "created",
	}))
	gateway.Respond("curlec.fake.test/v1/payments/pay_basket/refund", httpclienttest.JSON(map[string]any{
		"id": "refund_basket", "payment_id": "pay_basket", "amount": refund, "status": "pending",
	}))
	return gateway
}

func holdTwoBookingUnits(t *testing.T, client *laraveltest.Client, fx directBookingFixture) (string, booking.BookingQuote) {
	t.Helper()
	selection := map[string]any{"unit_type_id": fx.kind.ID, "rate_plan_id": fx.plan.ID, "adults": 2, "children": 0}
	lines := []map[string]any{selection, selection}
	request := map[string]any{"arrival": "2026-10-20", "departure": "2026-10-22", "lines": lines}
	quoted := client.PostJSON(fx.base+"/quote", request).AssertOK().AssertJSONPath("total", "400.00").AssertJSONCount("lines", 2)
	var quote booking.BookingQuote
	if err := json.Unmarshal([]byte(quoted.Body), &quote); err != nil {
		t.Fatal(err)
	}
	request["quote_version"] = quote.Digest
	request["guest"] = fx.holdInput(quote)["guest"]
	result := client.PostJSON(fx.base+"/holds", request).AssertCreated()
	var hold struct{ Token string }
	if err := json.Unmarshal([]byte(result.Body), &hold); err != nil || hold.Token == "" {
		t.Fatalf("invalid basket hold: %s (%v)", result.Body, err)
	}
	return fx.base + "/holds/" + hold.Token, quote
}

func setTieredBookingPolicy(t *testing.T, client *laraveltest.Client, fx directBookingFixture, mode string, steps []map[string]any) {
	t.Helper()
	path := fx.staff + "/cancellation-policy"
	client.ActingAs(&fx.owner).From(path).PutJSON(path, map[string]any{"mode": mode, "basis": "stay", "steps": steps}).AssertRedirect(path)
}

func addBookingCancellationTax(t *testing.T, client *laraveltest.Client, fx directBookingFixture) {
	t.Helper()
	tax := models.Tax{
		PropertyID: fx.prop.ID, Name: "Service tax 8%", Code: "SST8", RateType: models.TaxRatePercent,
		Rate: numeric.FromInt(8), Enabled: true,
	}
	if err := model.Create(client.Context(), &tax); err != nil {
		t.Fatal(err)
	}
	fixtures.LinkTax(t, client, fx.prop.ID, tax.ID, fixtures.UnitAndFeeCodes...)
}

func storedBookingHold(t *testing.T, client *laraveltest.Client, fx directBookingFixture) models.BookingHold {
	t.Helper()
	row, err := model.Query[models.BookingHold]().WhereEq("property_id", fx.prop.ID).First(client.Context())
	if err != nil || row.StayID == nil {
		t.Fatalf("expected confirmed booking: %+v (%v)", row, err)
	}
	return row
}
