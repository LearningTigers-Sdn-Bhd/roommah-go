package booking_test

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/numeric"

	"app/actions/booking"
	"app/database/factories"
	"app/models"
)

func setBookingRateAndDeposit(t *testing.T, client *laraveltest.Client, fx directBookingFixture, nightlyRate, depositPercent string) {
	t.Helper()
	ctx := client.Context()
	if _, err := db.Exec(ctx, "update rate_plans set nightly_rate = ? where id = ?", nightlyRate, fx.plan.ID); err != nil {
		t.Fatal(err)
	}
	if err := booking.UpdateBookingWebsite(ctx, &fx.prop, &fx.owner, "booking-website.settings-updated", func(_ context.Context, settings *models.BookingWebsiteSetting) error {
		settings.DepositPercent = numeric.MustParse(depositPercent)
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}

func TestBookingSmallDepositRoundsUpAndOpensCurlecOrder(t *testing.T) {
	for _, tc := range []struct {
		name        string
		nightlyRate string
		percent     string
		wantTotal   string
	}{
		{name: "RM1.00 at 1%", nightlyRate: "0.50", percent: "1", wantTotal: "1.00"},
		{name: "RM0.40 at 1% rounds up from 0.004", nightlyRate: "0.20", percent: "1", wantTotal: "0.40"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client := testCurlecBooking(t)
			fake := httpclienttest.New(client)
			fake.PreventStrayRequests()
			fake.Respond("curlec.fake.test/v1/orders", httpclienttest.JSON(map[string]any{
				"id": "order_small_deposit", "amount": 1, "currency": "MYR", "status": "created",
			}))
			fx := newDirectBooking(t, client)
			fx.publish(t, client)
			setBookingRateAndDeposit(t, client, fx, tc.nightlyRate, tc.percent)

			hold, quote := buildHeldBooking(t, client, fx)
			if quote.Total.String() != tc.wantTotal || quote.Deposit.String() != "0.01" {
				t.Fatalf("quote total=%s deposit=%s, want total=%s deposit=0.01", quote.Total, quote.Deposit, tc.wantTotal)
			}
			client.PostJSON(hold+"/payment", map[string]string{"quote_version": quote.Digest}).
				AssertOK().AssertJSONPath("order_id", "order_small_deposit").
				AssertJSONPath("amount", "0.01").AssertJSONPath("amount_sen", 1)
			fake.AssertSentCount(1)
		})
	}
}

func TestBookingExactDepositDoesNotAddExtraSen(t *testing.T) {
	client := testCurlecBooking(t)
	fx := newDirectBooking(t, client)
	fx.publish(t, client)
	setBookingRateAndDeposit(t, client, fx, "50.00", "30")

	quote := fx.quote(t, client)
	if quote.Total.String() != "100.00" || quote.Deposit.String() != "30.00" {
		t.Fatalf("quote total=%s deposit=%s, want total=100.00 deposit=30.00", quote.Total, quote.Deposit)
	}
}

func TestBookingBasketDepositRemainderMatchesTotal(t *testing.T) {
	client := testCurlecBooking(t)
	fake := httpclienttest.New(client)
	fake.PreventStrayRequests()
	fake.Respond("curlec.fake.test/v1/orders", httpclienttest.JSON(map[string]any{
		"id": "order_basket_round", "amount": 667, "currency": "MYR", "status": "created",
	}))
	fx := newDirectBooking(t, client)
	client.Create(factories.Unit.For("property", fx.prop).For("unit_type", fx.kind))
	fx.publish(t, client)
	setBookingRateAndDeposit(t, client, fx, "16.67", "10")

	selection := map[string]any{"unit_type_id": fx.kind.ID, "rate_plan_id": fx.plan.ID, "adults": 2, "children": 0}
	req := map[string]any{"arrival": "2026-10-20", "departure": "2026-10-22", "lines": []map[string]any{selection, selection}}
	quoted := client.PostJSON(fx.base+"/quote", req).AssertOK()
	var quote booking.BookingQuote
	if err := json.Unmarshal([]byte(quoted.Body), &quote); err != nil {
		t.Fatal(err)
	}
	if quote.Total.String() != "66.68" || quote.Deposit.String() != "6.67" {
		t.Fatalf("basket total=%s deposit=%s, want 66.68 and 6.67", quote.Total, quote.Deposit)
	}
	if len(quote.Lines) != 2 || quote.Lines[0].Deposit.String() != "3.34" || quote.Lines[1].Deposit.String() != "3.33" {
		t.Fatalf("line deposits = %+v, want 3.34 and 3.33", quote.Lines)
	}
	if sum := quote.Lines[0].Deposit.Add(quote.Lines[1].Deposit); sum.Cmp(quote.Deposit) != 0 {
		t.Fatalf("line deposit sum %s != basket deposit %s", sum, quote.Deposit)
	}

	req["quote_version"] = quote.Digest
	req["guest"] = fx.holdInput(quote)["guest"]
	created := client.PostJSON(fx.base+"/holds", req).AssertCreated()
	var hold struct{ Token string }
	if err := json.Unmarshal([]byte(created.Body), &hold); err != nil {
		t.Fatal(err)
	}
	client.PostJSON(fx.base+"/holds/"+hold.Token+"/payment", map[string]string{"quote_version": quote.Digest}).
		AssertOK().AssertJSONPath("amount", "6.67").AssertJSONPath("amount_sen", 667)
	fake.AssertSentCount(1)
}

func TestBookingZeroDepositPercentUsesNoPaymentPath(t *testing.T) {
	client := testCurlecBooking(t)
	fx := newDirectBooking(t, client)
	fx.publish(t, client)

	// Deposit percent 0 produces a 0.00 deposit directly in QuoteBooking.
	settings := models.BookingWebsiteSetting{DepositPercent: numeric.FromInt(0), PaymentMode: models.GatewayTest}
	search := booking.BookingSearch{
		Arrival:   date.Date{Year: 2026, Month: 10, Day: 20},
		Departure: date.Date{Year: 2026, Month: 10, Day: 22},
		Adults:    2,
	}
	zeroQuote, err := booking.QuoteBooking(client.Context(), &fx.prop, settings, search, fx.kind.ID, fx.plan.ID)
	if err != nil {
		t.Fatal(err)
	}
	if zeroQuote.Deposit.String() != "0.00" {
		t.Fatalf("expected 0.00 deposit for 0%%, got %s", zeroQuote.Deposit)
	}

	// Zero-total complimentary booking takes the HTTP no-payment path (payment 409, confirm 200).
	if _, err := db.Exec(client.Context(), "update rate_plans set nightly_rate = 0, is_complimentary = true where id = ? and property_id = ?", fx.plan.ID, fx.prop.ID); err != nil {
		t.Fatal(err)
	}
	hold, quote := buildHeldBooking(t, client, fx)
	if quote.Deposit.String() != "0.00" {
		t.Fatalf("expected 0.00 deposit for free booking, got %s", quote.Deposit)
	}
	client.PostJSON(hold+"/payment", map[string]string{"quote_version": quote.Digest}).
		AssertStatus(http.StatusConflict).AssertJSONPath("error.code", "no_payment_due")
	client.PostJSON(hold+"/confirm", map[string]string{"quote_version": quote.Digest}).AssertOK()
}
