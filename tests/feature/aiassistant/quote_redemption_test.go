package aiassistant_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/mail"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/urls"

	"app/actions/aiassistant"
	"app/actions/booking"
	"app/actions/inventory"
	"app/database/factories"
	"app/mails"
	"app/models"
)

const quoteBookedMessage = "This quote is booked. We sent the stay link to the booker's email."

func TestConciergeQuoteRepricesBeforeHoldAndAttributesOneBooking(t *testing.T) {
	f, quote, link, turn := sentConciergeQuote(t)
	email := mailtest.New(f.client)
	ctx := f.client.Context()
	newPrice := numeric.MustParse("160.00")
	if _, err := db.Exec(ctx, "update rate_plans set nightly_rate = ? where property_id = ? and id = ?", newPrice, f.prop.ID, quote.RatePlanID); err != nil {
		t.Fatal(err)
	}
	f.client.Get(link).AssertOK().AssertInertia("Guest/ConciergeQuote").AssertProp("quote.total", "320.00").
		AssertProp("quote.due_now", "320.00").AssertProp("quotedTotal", "260.00")
	api := "/api/concierge/" + f.prop.Code + "/quotes/" + quote.Token
	original, err := booking.LoadBookingWebsite(ctx, f.prop.ID)
	if err != nil {
		t.Fatal(err)
	}
	search, err := booking.ConciergeQuoteSearch(ctx, quote)
	if err != nil {
		t.Fatal(err)
	}
	stale, err := booking.QuoteBooking(ctx, &f.prop, original, search, quote.UnitTypeID, quote.RatePlanID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(ctx, "update rate_plans set nightly_rate = 0, is_complimentary = true where property_id = ? and id = ?", f.prop.ID, quote.RatePlanID); err != nil {
		t.Fatal(err)
	}
	guest := map[string]string{"name": "Aisha Rahman", "email": "aisha@example.test", "phone": "0123456789", "nationality": "MY"}
	body := map[string]any{"guest": guest, "quote_version": stale.Digest, "adults": 50}
	f.client.PostJSON(api+"/holds", body).AssertConflict().AssertJSONPath("error.current_total", "0.00")
	f.client.AssertDatabaseCount("booking_holds", 0)
	price, _, err := booking.ConciergeQuotePrice(ctx, &f.prop, quote)
	if err != nil {
		t.Fatal(err)
	}
	body["quote_version"] = price.Digest
	res := f.client.PostJSON(api+"/holds", body).AssertCreated().AssertJSONPath("hold.adults", 2)
	var checkout struct{ Token string }
	if err := json.Unmarshal([]byte(res.Body), &checkout); err != nil || checkout.Token == "" {
		t.Fatalf("hold token missing: %s (%v)", res.Body, err)
	}
	f.client.PostJSON(api+"/holds", body).AssertCreated().AssertJSONPath("token", checkout.Token)
	holdAPI := api + "/holds/" + checkout.Token
	f.client.PostJSON(holdAPI+"/confirm", body).AssertOK().AssertJSONPath("hold.status", "confirmed").
		AssertJSONPath("message", quoteBookedMessage).AssertJSONMissingPath("manage_url")
	f.client.PostJSON(holdAPI+"/confirm", body).AssertOK()
	browser := f.client.NewBrowser()
	browser.Get(link).AssertOK().AssertHeaderMissing("Location").AssertInertia("Guest/ConciergeQuote").
		AssertProp("message", quoteBookedMessage).AssertPropMissing("checkout")
	browser.PostJSON(api+"/holds", body).AssertConflict().AssertJSONPath("error.code", "quote_booked").
		AssertJSONMissingPath("token").AssertJSONMissingPath("hold")
	f.client.Get(holdAPI).AssertOK().AssertJSONPath("message", quoteBookedMessage).AssertJSONMissingPath("manage_url")
	f.client.AssertDatabaseCount("booking_holds", 1)
	f.client.AssertDatabaseCount("stays", 1)
	f.client.AssertDatabaseHas("ai_turns", db.Values{"id": turn.ID, "outcome": models.AIOutcomeBooked})
	email.AssertQueued(func(m mails.BookingConfirmation, queued mail.QueuedEmail) bool {
		return queued.HasTo(guest["email"]) && strings.Contains(m.ActionURL, "/book/"+f.prop.Code+"/manage/") &&
			strings.Contains(m.StayURL, "/guest/"+f.prop.Code+"/stays/") && strings.Contains(m.StayURL, "signature=")
	})
	assertConciergeQuotePaymentReturn(t, f)
}

func TestConciergeQuoteCheckoutIsBoundToItsBrowser(t *testing.T) {
	f, quote, link, _ := sentConciergeQuote(t)
	api := "/api/concierge/" + f.prop.Code + "/quotes/" + quote.Token
	price, _, err := booking.ConciergeQuotePrice(f.client.Context(), &f.prop, quote)
	if err != nil {
		t.Fatal(err)
	}
	guest := map[string]string{"name": "Aisha Rahman", "email": "private@example.test", "phone": "0123456789", "nationality": "MY"}
	body := map[string]any{"guest": guest, "quote_version": price.Digest}
	response := f.client.PostJSON(api+"/holds", body).AssertCreated()
	name := fmt.Sprintf("concierge_checkout_%d", quote.ID)
	binding := response.Cookie(name)
	if binding == nil || binding.Value == "" || !binding.HttpOnly || !binding.Secure || binding.SameSite != http.SameSiteLaxMode {
		t.Fatalf("checkout did not set a protected browser cookie")
	}
	var checkout struct{ Token string }
	if err := json.Unmarshal([]byte(response.Body), &checkout); err != nil || checkout.Token == "" {
		t.Fatalf("hold token missing: %v", err)
	}
	f.client.Get(link).AssertOK().AssertInertia("Guest/ConciergeQuote").AssertProp("checkout.token", checkout.Token)
	holdAPI := api + "/holds/" + checkout.Token
	f.client.Get(holdAPI).AssertOK().AssertJSONPath("hold.status", "held")

	browser := f.client.NewBrowser()
	page := browser.Get(link).AssertOK().AssertInertia("Guest/ConciergeQuote").
		AssertProp("message", "Someone is already checking out this quote. Ask for a new quote in the chat.").
		AssertPropMissing("checkout")
	page.AssertDontSee(checkout.Token).AssertDontSee(guest["email"])
	browser.PostJSON(api+"/holds", body).AssertConflict().AssertJSONPath("error.code", "quote_in_checkout").
		AssertJSONMissingPath("token").AssertJSONMissingPath("hold").AssertCookieMissing(name)
	browser.Get(holdAPI).AssertNotFound()
	browser.Delete(holdAPI).AssertNotFound()
	browser.PostJSON(holdAPI+"/payment", body).AssertNotFound()
	browser.PostJSON(holdAPI+"/confirm", body).AssertNotFound()
	f.client.Delete(holdAPI).AssertNoContent()

	replacement := browser.PostJSON(api+"/holds", body).AssertCreated().AssertCookiePresent(name)
	replacement.AssertDontSee(checkout.Token)
	f.client.Get(link).AssertOK().AssertInertia("Guest/ConciergeQuote").AssertPropMissing("checkout")
}

func assertConciergeQuotePaymentReturn(t *testing.T, f aiFixture) {
	t.Helper()
	ctx := f.client.Context()
	hold, err := model.Query[models.BookingHold]().WhereEq("property_id", f.prop.ID).WhereNotNull("concierge_quote_id").First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	link, err := urls.SignedRoute(ctx, "booking.payment.return", "code", f.prop.Code, "hold", hold.ID)
	if err != nil {
		t.Fatal(err)
	}
	f.client.NewBrowser().Get(link).AssertOK().AssertHeaderMissing("Location").AssertInertia("Booking/PaymentReturn").
		AssertProp("message", quoteBookedMessage)
}

func sentConciergeQuote(t *testing.T) (aiFixture, models.ConciergeQuote, string, models.AITurn) {
	t.Helper()
	f := aiSetup(t, false)
	thread, input := lobbyThread(t, f)
	ctx := f.client.Context()
	seedScope(t, f.client, f.prop, models.AIScopeUnitQuotes, true, true)
	kind := f.client.Create(factories.UnitType.For("property", f.prop))
	f.client.Create(factories.Unit.For("property", f.prop).For("unit_type", kind))
	plan, err := inventory.CreateRatePlan(ctx, &f.prop, &f.owner, inventory.RatePlanInput{
		Name: "With breakfast", NightlyRate: numeric.MustParse("130.00"), UnitTypeIDs: []int64{kind.ID},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(ctx, "update rate_plans set bookable_online = true where property_id = ? and id = ?", f.prop.ID, plan.ID); err != nil {
		t.Fatal(err)
	}
	f.http.Respond(responsesURL, httpclienttest.NewSequence(
		providerCall("quote", models.AIToolSendQuoteLink, fmt.Sprintf(
			`{"arrival":"2026-11-02","departure":"2026-11-04","adults":2,"child_ages":[],"unit_type_id":%d,"rate_plan_id":%d}`, kind.ID, plan.ID)),
		providerText("Here is your quote."),
	))
	input.IssueQuote = aiassistant.ConciergeQuoteIssuer(&f.prop)
	reply, err := aiassistant.ReplyInThread(ctx, &f.prop, input)
	if err != nil || len(reply.Cards) != 1 || reply.Turn.Outcome != models.AIOutcomeQuoteSent {
		t.Fatalf("quote reply: %+v, %v", reply, err)
	}
	quote, err := model.Query[models.ConciergeQuote]().WhereEq("property_id", f.prop.ID).WhereEq("ai_thread_id", thread.ID).First(ctx)
	if err != nil || quote.AITurnID == nil || *quote.AITurnID != reply.Turn.ID {
		t.Fatalf("quote and turn were not linked: %+v, %v", quote, err)
	}
	link, err := url.Parse(reply.Cards[0].URL)
	if err != nil {
		t.Fatal(err)
	}
	return f, quote, link.RequestURI(), reply.Turn
}
