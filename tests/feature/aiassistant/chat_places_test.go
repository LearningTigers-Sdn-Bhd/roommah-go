package aiassistant_test

import (
	"encoding/json"
	"fmt"
	"net/url"
	"testing"
	"time"

	"app/actions/booking"
	"app/features"
	"go.laravel.com/db"
	"go.laravel.com/feature"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/urls"

	"app/database/factories"
	"app/models"
)

func TestLobbyChatRequiresScopeAndLimitsMessagesByProperty(t *testing.T) {
	f := aiSetup(t, false)
	base := "/stay/" + f.prop.Code
	f.client.Get(base).AssertOK().AssertInertia("Guest/Lobby")
	f.client.PostJSON(base+"/ai/messages", map[string]string{"text": "Hello"}).AssertNotFound()
	seedKey(t, f.client, f.prop, "sk-lobby-test", new(models.AIKeyWorking))
	seedScope(t, f.client, f.prop, models.AIScopeConcierge, true, true)
	f.client.Get(base).AssertOK().AssertInertia("Guest/Lobby").AssertProp("chatUrl", base+"/ai/messages")
	f.http.Respond(responsesURL, providerText("Welcome."))
	body := map[string]string{"text": "Hello"}
	first := f.client.PostJSON(base+"/ai/messages", body).AssertOK().AssertJSONPath("text", "Welcome.")
	var result struct{ Thread string }
	if err := json.Unmarshal([]byte(first.Body), &result); err != nil || result.Thread == "" {
		t.Fatalf("invalid chat reply %s: %v", first.Body, err)
	}
	f.client.WithHeader("X-Chat-Thread", result.Thread).GetJSON(base+"/ai/messages").AssertOK().AssertJSONCount("messages", 2)
	body["thread"] = result.Thread
	for range 8 {
		f.client.PostJSON(base+"/ai/messages", body).AssertOK()
	}
	f.client.PostJSON(base+"/ai/messages", body).AssertStatus(429).AssertJSONPath("error.code", "rate_limited")
	f.http.AssertSentCount(9)
}

func TestStaffChatKeepsHistoryPrivateToItsStaffMember(t *testing.T) {
	f := aiSetup(t, true)
	base := "/p/" + f.prop.Code + "/ai/messages"
	seedKey(t, f.client, f.prop, "sk-staff-test", new(models.AIKeyWorking))
	seedScope(t, f.client, f.prop, models.AIScopeStaff, true, true)
	f.http.Respond(responsesURL, httpclienttest.NewSequence(providerText("Open the calendar to review arrivals.")))
	body := map[string]string{"text": "Where are arrivals?"}
	owner := f.client.ActingAs(&f.owner)
	result := owner.PostJSON(base, body).AssertOK()
	var reply struct{ Thread string }
	if err := json.Unmarshal([]byte(result.Body), &reply); err != nil || reply.Thread == "" {
		t.Fatalf("invalid staff reply %s: %v", result.Body, err)
	}
	owner.WithHeader("X-Chat-Thread", reply.Thread).GetJSON(base).AssertOK().AssertJSONCount("messages", 2)
	other := f.client.Create(factories.OwnerOf(f.prop))
	f.client.ActingAs(&other).WithHeader("X-Chat-Thread", reply.Thread).GetJSON(base).AssertNotFound()
	body["thread"] = reply.Thread
	f.client.ActingAs(&other).PostJSON(base, body).AssertNotFound()
	f.http.AssertSentCount(1)
}

func TestConciergeStayChatRequiresItsSignedStayLink(t *testing.T) {
	f := aiSetup(t, false)
	ctx := f.client.Context()
	stay := f.client.Create(factories.Stay.For("property", f.prop), func(s *models.Stay) { s.Status = models.StayCheckedIn })
	seedKey(t, f.client, f.prop, "sk-stay-chat-test", new(models.AIKeyWorking))
	seedScope(t, f.client, f.prop, models.AIScopeConcierge, true, true)
	f.http.Respond(responsesURL, providerText("Welcome to your stay."))
	link, err := urls.TemporarySignedRoute(ctx, "guest.concierge.messages.show", time.Hour, "code", f.prop.Code, "stay", stay.ID)
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := url.Parse(link)
	if err != nil {
		t.Fatal(err)
	}
	body := map[string]string{"text": "Hello"}
	f.client.PostJSON(parsed.Path, body).AssertForbidden()
	response := f.client.PostJSON(link, body).AssertOK()
	var result struct{ Thread string }
	if err := json.Unmarshal([]byte(response.Body), &result); err != nil || result.Thread == "" {
		t.Fatalf("invalid stay reply %s: %v", response.Body, err)
	}
	f.client.WithHeader("X-Chat-Thread", result.Thread).GetJSON(link).AssertOK().AssertJSONCount("messages", 2)
	f.client.AssertDatabaseHas("ai_threads", db.Values{"id": result.Thread, "stay_id": stay.ID})
	f.http.AssertSentCount(1)
}

func TestBookingChatRequiresBookingClientInAPIOnlyMode(t *testing.T) {
	f := aiSetup(t, true)
	ctx := f.client.Context()
	if err := feature.For(&f.prop).Activate(ctx, features.BookingEngine); err != nil {
		t.Fatal(err)
	}
	seedKey(t, f.client, f.prop, "sk-booking-chat-test", new(models.AIKeyWorking))
	seedScope(t, f.client, f.prop, models.AIScopeBookingEngine, true, true)
	if err := booking.SwitchBookingWebsiteMode(ctx, &f.prop, &f.owner, models.BookingAPIOnly); err != nil {
		t.Fatal(err)
	}
	token, err := booking.CreateBookingClient(ctx, &f.prop, &f.owner, "")
	if err != nil {
		t.Fatal(err)
	}
	settings := fmt.Sprintf("/p/%s/settings/booking-website", f.prop.Code)
	f.client.ActingAs(&f.owner).From(settings).PutJSON(settings+"/publication", map[string]bool{
		"published": true, "confirm_test": true,
	}).AssertRedirect(settings)
	f.http.Respond(responsesURL, providerText("What dates would you like?"))
	path := "/api/booking/" + f.prop.Code + "/ai/messages"
	body := map[string]string{"text": "Can I book a unit?"}
	f.client.PostJSON(path, body).AssertUnauthorized()
	f.client.WithToken(token).PostJSON(path, body).AssertOK().AssertJSONPath("text", "What dates would you like?")
	f.http.AssertSentCount(1)
}
