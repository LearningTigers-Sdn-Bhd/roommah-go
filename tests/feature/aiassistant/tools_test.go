package aiassistant_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/feature"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/numeric"

	"app/actions/aiassistant"
	"app/actions/booking"
	"app/actions/inventory"
	"app/actions/ledger"
	"app/database/factories"
	"app/features"
	"app/models"
	"app/tests/fixtures"
)

func TestAssistantOffersServerPricesAndRevalidatesTheQuoteLink(t *testing.T) {
	f := aiSetup(t, false)
	thread, input := lobbyThread(t, f)
	ctx := f.client.Context()
	seedScope(t, f.client, f.prop, models.AIScopeUnitQuotes, true, true)
	unitType := f.client.Create(factories.UnitType.For("property", f.prop), func(u *models.UnitType) { u.Name = "Deluxe Double" })
	f.client.Create(factories.Unit.For("property", f.prop).For("unit_type", unitType))
	f.client.Create(factories.UnitType.For("property", f.prop), func(u *models.UnitType) { u.Name = "Staff Quarters" })
	onlineRate := func(name, price string) models.RatePlan {
		plan, err := inventory.CreateRatePlan(ctx, &f.prop, &f.owner, inventory.RatePlanInput{
			Name: name, NightlyRate: numeric.MustParse(price), UnitTypeIDs: []int64{unitType.ID},
		})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := db.Exec(ctx, "update rate_plans set bookable_online = true where property_id = ? and id = ?", f.prop.ID, plan.ID); err != nil {
			t.Fatal(err)
		}
		return plan
	}
	onlineRate("Room only", "100.00")
	breakfast := onlineRate("With breakfast", "130.00")
	const party = `"arrival":"2026-11-02","departure":"2026-11-04","adults":2,"child_ages":[]`
	f.http.Respond(responsesURL, httpclienttest.NewSequence(
		providerCall("prices", models.AIToolCheckUnitsAndPrices, "{"+party+"}"),
		providerCall("selected", models.AIToolSendQuoteLink, fmt.Sprintf(`{%s,"unit_type_id":%d,"rate_plan_id":%d}`, party, unitType.ID, breakfast.ID)),
		providerText("Here is the quote for your stay."),
	))
	input.IssueQuote = func(_ context.Context, forThread models.AIThread, search booking.BookingSearch, quote booking.BookingQuote) (aiassistant.QuoteLink, error) {
		if forThread.ID != thread.ID || search.Arrival.DaysUntil(search.Departure) != 2 ||
			quote.RatePlanID != breakfast.ID || !quote.Total.Equal(numeric.MustParse("260.00")) {
			t.Fatalf("unexpected quote link input: %+v, %+v", search, quote)
		}
		return aiassistant.QuoteLink{URL: "/test-quote"}, nil
	}
	reply, err := aiassistant.ReplyInThread(ctx, &f.prop, input)
	if err != nil || reply.Turn.Outcome != models.AIOutcomeQuoteSent {
		t.Fatalf("unexpected quote reply %+v: %v", reply, err)
	}
	instructions := f.http.Sent()[0].Data()["instructions"].(string)
	if !strings.Contains(instructions, "Deluxe Double") || strings.Contains(instructions, "Staff Quarters") {
		t.Fatal("the guide must include only sellable unit types")
	}
	var offers struct {
		Units  []booking.BookingQuote `json:"units"`
		Nights int                    `json:"nights"`
	}
	if err := json.Unmarshal([]byte(lastToolOutput(f.http.Sent()[1])), &offers); err != nil {
		t.Fatal(err)
	}
	if offers.Nights != 2 || len(offers.Units) != 2 || !offers.Units[0].Total.Equal(numeric.MustParse("200.00")) ||
		!offers.Units[1].Total.Equal(numeric.MustParse("260.00")) {
		t.Fatalf("unexpected server offers: %+v", offers)
	}
	if !strings.Contains(lastToolOutput(f.http.Sent()[2]), "/test-quote") {
		t.Fatal("quote issuer did not supply a link to the assistant")
	}
}

func TestAssistantSharesOnlyStayFactsAndRequiresAConfirmedRequest(t *testing.T) {
	f := aiSetup(t, false)
	ctx := f.client.Context()
	f.client.TravelTo(time.Date(2026, 10, 12, 6, 0, 0, 0, time.UTC))
	fixture := fixtures.CreateStayFixture(f.client)
	f.prop = fixture.Prop
	arrival, _ := date.Parse("2026-10-12")
	if _, err := db.Exec(ctx, "update properties set business_date = ? where id = ?", arrival, f.prop.ID); err != nil {
		t.Fatal(err)
	}
	f.prop.BusinessDate, fixture.Prop.BusinessDate = arrival, arrival
	stay := fixtures.CreateBookedStay(t, fixture, arrival, arrival.AddDays(2), f.client)
	if err := feature.For(&f.prop).Activate(ctx, features.AiAssistant); err != nil {
		t.Fatal(err)
	}
	seedKey(t, f.client, f.prop, "sk-stay-agent-test-key", new(models.AIKeyWorking))
	for _, scope := range []models.AIScope{models.AIScopeConcierge, models.AIScopeStayDetails, models.AIScopeGuestRequests} {
		seedScope(t, f.client, f.prop, scope, true, true)
	}
	access := aiassistant.ThreadAccess{Place: models.AIPlaceConciergeStay, StayID: &stay.ID}
	thread, err := aiassistant.OpenThread(ctx, &f.prop, access, "en")
	if err != nil {
		t.Fatal(err)
	}
	const draft = `{"type":"housekeeping","details":"Two more towels, please."}`
	f.http.Respond(responsesURL, httpclienttest.NewSequence(
		providerCall("read_before", models.AIToolReadMyStay, "{}"), providerText("Here are your stay details."),
		providerCall("read_after", models.AIToolReadMyStay, "{}"), providerText("You are checked in."),
		providerCall("draft", models.AIToolMakeGuestRequest, draft), providerText("Would you like me to request two towels?"),
		providerCall("confirm", models.AIToolMakeGuestRequest, draft), providerText("The team received your request."),
	))
	input := aiassistant.ReplyInput{ThreadID: thread.ID, Access: access, Text: "Tell me about my stay."}
	if _, err := aiassistant.ReplyInThread(ctx, &f.prop, input); err != nil {
		t.Fatal(err)
	}
	if before := lastToolOutput(f.http.Sent()[1]); strings.Contains(before, fixture.UnitA.Name) || !strings.Contains(before, "2026-10-14") {
		t.Fatalf("unexpected details before check-in: %s", before)
	}
	if _, err := ledger.TransitionStayStatus(ctx, &f.prop, &fixture.User, stay.ID, models.StayCheckedIn); err != nil {
		t.Fatal(err)
	}
	input.Text = "What unit am I in?"
	if _, err := aiassistant.ReplyInThread(ctx, &f.prop, input); err != nil {
		t.Fatal(err)
	}
	if after := lastToolOutput(f.http.Sent()[3]); !strings.Contains(after, fixture.UnitA.Name) || strings.Contains(after, "Aisyah Wong") {
		t.Fatalf("unexpected details after check-in: %s", after)
	}
	input.Text = "Can I get two more towels?"
	reply, err := aiassistant.ReplyInThread(ctx, &f.prop, input)
	if err != nil || reply.RequestDraft == nil {
		t.Fatalf("expected a confirmation draft: %+v, %v", reply, err)
	}
	f.client.AssertDatabaseCount("guest_requests", 0)
	input.Text, input.Confirmation = "Yes, please.", reply.Confirmation
	if _, err := aiassistant.ReplyInThread(ctx, &f.prop, input); err != nil {
		t.Fatal(err)
	}
	f.client.AssertDatabaseHas("guest_requests", db.Values{"property_id": f.prop.ID, "stay_id": stay.ID, "type": models.GuestRequestHousekeeping})
	if _, err := aiassistant.ReplyInThread(ctx, &f.prop, input); !errors.Is(err, aiassistant.ErrDraftConfirmation) {
		t.Fatalf("expected a used confirmation to be refused: %v", err)
	}
	f.client.AssertDatabaseCount("guest_requests", 1)
}

func lastToolOutput(req *httpclienttest.Request) string {
	items := req.Data()["input"].([]any)
	return items[len(items)-1].(map[string]any)["output"].(string)
}

func TestStaffToolsCheckReportPermissionAndKeepTheConversationPrivate(t *testing.T) {
	f := aiSetup(t, true)
	ctx := f.client.Context()
	seedKey(t, f.client, f.prop, "sk-staff-agent-test-key", new(models.AIKeyWorking))
	for _, scope := range []models.AIScope{models.AIScopeStaff, models.AIScopeDailyNumbers, models.AIScopeHowTo} {
		seedScope(t, f.client, f.prop, scope, true, true)
	}
	ops := fixtures.CreateStaffWithRole(t, f.client, f.prop, models.RoleOperations)
	access := aiassistant.ThreadAccess{Place: models.AIPlaceStaff, UserID: &ops.ID}
	thread, err := aiassistant.OpenThread(ctx, &f.prop, access, "en")
	if err != nil {
		t.Fatal(err)
	}
	f.http.Respond(responsesURL, httpclienttest.NewSequence(
		providerCall("how_to", models.AIToolHowTo, `{"query":"cleaning maintenance"}`),
		providerText("Open Today, then Requests."),
		providerCall("report", models.AIToolDailyNumbers, "{}"),
	))
	input := aiassistant.ReplyInput{ThreadID: thread.ID, Access: access, Text: "How can I handle a maintenance request?"}
	if _, err := aiassistant.ReplyInThread(ctx, &f.prop, input); err != nil {
		t.Fatal(err)
	}
	if got := lastToolOutput(f.http.Sent()[1]); !strings.Contains(got, "Requests to review the queue") {
		t.Fatal(got)
	}
	input.Text = "How many folios are unpaid?"
	reply, err := aiassistant.ReplyInThread(ctx, &f.prop, input)
	if err != nil || !strings.Contains(reply.Text, "needs access to Reports") || reply.Status != models.AIThreadOpen {
		t.Fatalf("unexpected response to unauthorized report request: %+v, %v", reply, err)
	}
	input.Access.UserID = &f.owner.ID
	if _, err := aiassistant.ReplyInThread(ctx, &f.prop, input); err == nil {
		t.Fatal("a staff member can reply in a different staff member's chat")
	}
	f.client.AssertDatabaseCount("webhook_deliveries", 0)
	f.http.AssertSentCount(3)
}
