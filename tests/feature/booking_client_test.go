package feature_test

import (
	"encoding/json"
	"net/http"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/actions/booking"
	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestBookingClientIsPropertyScopedAndRevocable(t *testing.T) {
	client := tests.New(t)
	fx := newDirectBooking(t, client)
	other := newDirectBooking(t, client)
	fx.publish(t, client)
	other.publish(t, client)
	ctx := client.Context()
	for _, property := range []directBookingFixture{fx, other} {
		if err := booking.SwitchBookingWebsiteMode(ctx, &property.prop, &property.owner, models.BookingAPIOnly); err != nil {
			t.Fatal(err)
		}
	}
	token, err := booking.CreateBookingClient(ctx, &fx.prop, &fx.owner, "https://stay.example.test")
	if err != nil {
		t.Fatal(err)
	}
	fx.publish(t, client)
	other.publish(t, client)
	client.Get("/book/" + fx.prop.Code).AssertNotFound()
	client.GetJSON(fx.base).AssertUnauthorized()
	client.WithHeader("Authorization", "Bearer "+token).GetJSON(other.base).AssertUnauthorized()
	client.WithHeader("Authorization", "Bearer "+token).WithHeader("Origin", "https://other.example.test").GetJSON(fx.base).
		AssertForbidden().AssertHeaderMissing("Access-Control-Allow-Origin")
	client.WithHeader("Authorization", "Bearer "+token).WithHeader("Origin", "https://stay.example.test").GetJSON(fx.base).
		AssertOK().AssertHeader("Access-Control-Allow-Origin", "https://stay.example.test")
	row, err := model.Query[models.BookingClient]().WhereEq("property_id", fx.prop.ID).First(ctx)
	if err != nil || row.LastUsedAt == nil || row.TokenDigest == token || len(row.TokenDigest) != 64 {
		t.Fatalf("unexpected API token persistence %+v (%v)", row, err)
	}
	req, err := http.NewRequest(http.MethodOptions, fx.base+"/holds", nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Origin", "https://stay.example.test")
	req.Header.Set("Access-Control-Request-Method", "POST")
	client.Do(req).AssertNoContent().AssertHeader("Access-Control-Allow-Origin", "https://stay.example.test")
	if err := booking.SwitchBookingWebsiteMode(ctx, &fx.prop, &fx.owner, models.BookingMicrosite); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseHas("booking_website_settings", db.Values{"property_id": fx.prop.ID, "published": false})
	client.WithHeader("Authorization", "Bearer "+token).GetJSON(fx.base).AssertNotFound()
	if _, err := booking.AuthenticateBookingClient(ctx, fx.prop.ID, token); err == nil {
		t.Fatal("token remains valid after leaving API-only mode")
	}
}

func TestBookingClientConfirmsAndCancelsItsOwnFreeBooking(t *testing.T) {
	client := tests.New(t)
	fx := newDirectBooking(t, client)
	fx.publish(t, client)
	ctx := client.Context()
	if _, err := db.Exec(ctx, "update rate_plans set nightly_rate = 0, is_complimentary = true where id = ? and property_id = ?", fx.plan.ID, fx.prop.ID); err != nil {
		t.Fatal(err)
	}
	if err := booking.SwitchBookingWebsiteMode(ctx, &fx.prop, &fx.owner, models.BookingAPIOnly); err != nil {
		t.Fatal(err)
	}
	token, err := booking.CreateBookingClient(ctx, &fx.prop, &fx.owner, "")
	if err != nil {
		t.Fatal(err)
	}
	fx.publish(t, client)
	api := client.WithHeader("Authorization", "Bearer "+token)
	quoteResponse := api.PostJSON(fx.base+"/quote", fx.quoteInput()).AssertOK()
	var quote booking.BookingQuote
	if err := json.Unmarshal([]byte(quoteResponse.Body), &quote); err != nil {
		t.Fatal(err)
	}
	var created struct{ Token string }
	body := fx.holdInput(quote)
	result := api.WithHeader("Idempotency-Key", "free-booking").PostJSON(fx.base+"/holds", body).AssertCreated()
	if err := json.Unmarshal([]byte(result.Body), &created); err != nil || created.Token == "" {
		t.Fatalf("invalid hold response: %s (%v)", result.Body, err)
	}
	api.WithHeader("Idempotency-Key", "free-booking").PostJSON(fx.base+"/holds", body).
		AssertCreated().AssertJSONPath("token", created.Token)
	hold := fx.base + "/holds/" + created.Token
	api.PostJSON(hold+"/confirm", map[string]string{"quote_version": quote.Digest}).AssertOK().AssertJSONPath("hold.status", "confirmed")
	api.GetJSON(hold + "/cancellation").AssertOK()
	api.PostJSON(hold+"/cancellation", map[string]string{"expected_refund": "0.00"}).AssertOK().AssertJSONPath("status", "cancelled")
	client.AssertDatabaseEmpty("payments")
	client.AssertDatabaseHas("stays", db.Values{"property_id": fx.prop.ID, "status": "cancelled"})
}

func TestBookingClientCountsOpenHoldsPerGuestIP(t *testing.T) {
	client := tests.New(t)
	fx := newDirectBooking(t, client)
	for range 14 { // 15 units: the property-wide cap (8) stays above every hold below
		client.Create(factories.Unit.For("property", fx.prop).For("unit_type", fx.kind))
	}
	fx.publish(t, client)
	ctx := client.Context()
	if err := booking.SwitchBookingWebsiteMode(ctx, &fx.prop, &fx.owner, models.BookingAPIOnly); err != nil {
		t.Fatal(err)
	}
	token, err := booking.CreateBookingClient(ctx, &fx.prop, &fx.owner, "")
	if err != nil {
		t.Fatal(err)
	}
	fx.publish(t, client)
	api := client.WithHeader("Authorization", "Bearer "+token)
	hold := func(guestIP string) *webtest.Response {
		response := api.PostJSON(fx.base+"/quote", fx.quoteInput()).AssertOK()
		var quote booking.BookingQuote
		if err := json.Unmarshal([]byte(response.Body), &quote); err != nil {
			t.Fatal(err)
		}
		return api.WithHeader("X-Guest-IP", guestIP).PostJSON(fx.base+"/holds", fx.holdInput(quote))
	}
	// Every request comes from the client's one server; guests are told apart by X-Guest-IP.
	for range 3 {
		hold("203.0.113.10").AssertCreated()
	}
	hold("203.0.113.10").AssertStatus(http.StatusTooManyRequests).AssertJSONPath("error.code", "hold_limit_reached")
	hold("198.51.100.7").AssertCreated()
	// A browser call carries Origin and comes from the guest, so a spoofed header is ignored.
	browser := api.WithHeader("Origin", "https://stay.example.test")
	if _, err := db.Exec(ctx, "insert into booking_client_origins (client_id, origin) select id, 'https://stay.example.test' from booking_clients where property_id = ? and revoked_at is null", fx.prop.ID); err != nil {
		t.Fatal(err)
	}
	for _, ip := range []string{"192.0.2.1", "192.0.2.2", "192.0.2.3", "192.0.2.4"} {
		response := browser.PostJSON(fx.base+"/quote", fx.quoteInput()).AssertOK()
		var quote booking.BookingQuote
		if err := json.Unmarshal([]byte(response.Body), &quote); err != nil {
			t.Fatal(err)
		}
		result := browser.WithHeader("X-Guest-IP", ip).PostJSON(fx.base+"/holds", fx.holdInput(quote))
		if ip == "192.0.2.4" {
			result.AssertStatus(http.StatusTooManyRequests)
		} else {
			result.AssertCreated()
		}
	}
}
