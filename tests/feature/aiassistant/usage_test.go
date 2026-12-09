package aiassistant_test

import (
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/feature"
	"go.laravel.com/model"
	"go.laravel.com/notificationtest"
	"go.laravel.com/numeric"
	"go.laravel.com/webtest"

	"app/actions/aiassistant"
	"app/actions/core"
	"app/database/factories"
	"app/features"
	"app/models"
	"app/notifications"
	"app/tests"
	"app/tests/fixtures"
)

func TestTurnCostAndOutcomeDerivation(t *testing.T) {
	if got := aiassistant.TurnCostMicros("gpt-6-luna", 10_000, 0, 0); got != 1_000 {
		t.Fatalf("expected 1000 micros for 10k input tokens on gpt-6-luna, got %d", got)
	}
	// 10k input (4k cached -> 6k * 0.10 + 4k * 0.01 = 640) + 2k output (* 0.50 = 1000) = 1640 micros.
	if got := aiassistant.TurnCostMicros("gpt-6-luna", 10_000, 4_000, 2_000); got != 1_640 {
		t.Fatalf("expected 1640 micros, got %d", got)
	}
	if got := aiassistant.TurnCostMicros("unknown-model", 10_000, 0, 10_000); got != 0 {
		t.Fatalf("expected 0 micros for unknown model, got %d", got)
	}

	f := aiSetup(t, true)
	ctx := f.client.Context()
	thread := seedThread(t, f.client, f.prop, models.AIPlaceConciergeLobby, new("ms"))

	turn, err := aiassistant.RecordTurn(ctx, aiassistant.RecordTurnInput{
		Thread:      thread,
		Model:       "gpt-6-luna",
		InputTokens: 10_000,
		DurationMs:  120,
		Tools: []aiassistant.ToolRunInput{
			{Tool: models.AIToolPropertyFacts, Succeeded: true},
			{Tool: models.AIToolSendQuoteLink, Succeeded: true, SentQuote: true},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if turn.Outcome != models.AIOutcomeQuoteSent || turn.CostMicros != 1_000 {
		t.Fatalf("expected quote-sent with 1000 micros, got %s / %d", turn.Outcome, turn.CostMicros)
	}
	f.client.AssertDatabaseCount("ai_turn_tools", 2)

	failedTurn, err := aiassistant.RecordTurn(ctx, aiassistant.RecordTurnInput{
		Thread: thread, Model: "gpt-6-luna", DurationMs: 50,
		Tools: []aiassistant.ToolRunInput{{Tool: models.AIToolCheckUnitsAndPrices, Succeeded: false}},
	})
	if err != nil || failedTurn.Outcome != models.AIOutcomeFailed {
		t.Fatalf("expected failed outcome when tool fails, got %s (%v)", failedTurn.Outcome, err)
	}
}

func TestUsageRejectsThreadFromAnotherProperty(t *testing.T) {
	f := aiSetup(t, false)
	other := f.client.Create(factories.Property)
	thread := seedThread(t, f.client, other, models.AIPlaceConciergeLobby, nil)
	thread.PropertyID = f.prop.ID
	_, err := aiassistant.RecordTurn(f.client.Context(), aiassistant.RecordTurnInput{
		Thread: thread, Model: "gpt-6-luna", InputTokens: 10_000,
	})
	if err == nil {
		t.Fatal("a turn cannot reference another property's thread")
	}
	f.client.AssertDatabaseEmpty("ai_turns")
}

func TestUsageTabRequiresFeaturePermissionAndPropertyScope(t *testing.T) {
	client := tests.New(t)
	plain := client.Create(factories.Property)
	plainOwner := client.Create(factories.OwnerOf(plain))
	client.ActingAs(&plainOwner).Get("/p/" + plain.Code + "/settings/ai-assistant/usage").AssertNotFound()

	f := aiSetup(t, true)
	ops := fixtures.CreateStaffWithRole(t, f.client, f.prop, models.RoleOperations)
	f.client.ActingAs(&ops).Get("/p/" + f.prop.Code + "/settings/ai-assistant/usage").AssertForbidden()

	other := f.client.Create(factories.Property)
	if err := feature.For(&other).Activate(f.client.Context(), features.AiAssistant); err != nil {
		t.Fatal(err)
	}
	f.client.ActingAs(&f.owner).Get("/p/" + other.Code + "/settings/ai-assistant/usage").AssertNotFound()
}

func TestUsageTabAggregatesMonthInPropertyTimeZone(t *testing.T) {
	f := aiSetup(t, true)
	if _, err := aiassistant.SetMonthlyCap(f.client.Context(), &f.owner, &f.prop, new(int64(10_000))); err != nil {
		t.Fatal(err)
	}
	seedUsageBreakdownTurns(t, f)

	f.client.ActingAs(&f.owner).Get("/p/"+f.prop.Code+"/settings/ai-assistant/usage").AssertOK().
		AssertInertia("Settings/AiAssistantUsage").
		AssertProp("settings.month", "2026-10").
		AssertProp("settings.spentUsd", "0.00").
		AssertProp("settings.capPercent", 35).
		AssertProp("settings.turns", 3).
		AssertProp("settings.threads", 2).
		AssertProp("settings.places.0.label", "Concierge lobby").
		AssertProp("settings.places.0.turns", 2).
		AssertProp("settings.places.1.label", "Concierge stay").
		AssertProp("settings.places.1.turns", 1).
		AssertProp("settings.outcomes.0.outcome.value", "answered").
		AssertProp("settings.outcomes.0.turns", 2).
		AssertProp("settings.outcomes.3.outcome.value", "escalated").
		AssertProp("settings.outcomes.3.turns", 1).
		AssertProp("settings.tools.0.label", "Property facts").
		AssertProp("settings.tools.0.runs", 2).
		AssertProp("settings.tools.0.failures", 1).
		AssertProp("settings.tools.1.label", "Hand over").
		AssertProp("settings.tools.1.runs", 1).
		AssertProp("settings.tools.1.failures", 0).
		AssertInertiaMatches(func(props *webtest.JSON) { props.Count("settings.bookings", 0) })
}

func seedUsageBreakdownTurns(t *testing.T, f aiFixture) {
	t.Helper()
	ctx := f.client.Context()
	lobby := seedThread(t, f.client, f.prop, models.AIPlaceConciergeLobby, new("ms"))
	stayThread := seedThread(t, f.client, f.prop, models.AIPlaceConciergeStay, nil)
	otherProp := f.client.Create(factories.Property)
	otherThread := seedThread(t, f.client, otherProp, models.AIPlaceConciergeLobby, nil)

	// 01:00 on 1 October in Kuala Lumpur (counts in October).
	t1 := models.AITurn{
		PropertyID: f.prop.ID, AIThreadID: lobby.ID,
		Model: "gpt-6-luna", CostMicros: 2_000, Outcome: models.AIOutcomeAnswered,
		CreatedAt: time.Date(2026, 9, 30, 17, 0, 0, 0, time.UTC),
	}
	_ = model.Create(ctx, &t1)
	_ = model.Create(ctx, &models.AITurnTool{AITurnID: t1.ID, Tool: models.AIToolPropertyFacts, Succeeded: true})

	t2 := models.AITurn{
		PropertyID: f.prop.ID, AIThreadID: lobby.ID,
		Model: "gpt-6-luna", CostMicros: 1_000, Outcome: models.AIOutcomeEscalated,
		CreatedAt: time.Date(2026, 10, 5, 10, 0, 0, 0, time.UTC),
	}
	_ = model.Create(ctx, &t2)
	_ = model.Create(ctx, &models.AITurnTool{AITurnID: t2.ID, Tool: models.AIToolPropertyFacts, Succeeded: false})
	_ = model.Create(ctx, &models.AITurnTool{AITurnID: t2.ID, Tool: models.AIToolHandOver, Succeeded: true})

	_ = model.Create(ctx, &models.AITurn{
		PropertyID: f.prop.ID, AIThreadID: stayThread.ID,
		Model: "gpt-6-luna", CostMicros: 500, Outcome: models.AIOutcomeAnswered,
		CreatedAt: time.Date(2026, 10, 6, 10, 0, 0, 0, time.UTC),
	})
	// 23:00 on 30 September MYT (excluded from Oct) and another property's turn (excluded).
	_ = model.Create(ctx, &models.AITurn{
		PropertyID: f.prop.ID, AIThreadID: lobby.ID,
		Model: "gpt-6-luna", CostMicros: 9_000, Outcome: models.AIOutcomeAnswered,
		CreatedAt: time.Date(2026, 9, 30, 15, 0, 0, 0, time.UTC),
	})
	_ = model.Create(ctx, &models.AITurn{
		PropertyID: otherProp.ID, AIThreadID: otherThread.ID,
		Model: "gpt-6-luna", CostMicros: 9_000, Outcome: models.AIOutcomeAnswered,
		CreatedAt: time.Date(2026, 10, 5, 10, 0, 0, 0, time.UTC),
	})
}

func TestUsageTabListsBookedQuotesAndSupportsMonthSelection(t *testing.T) {
	client := tests.New(t)
	client.TravelTo(time.Date(2026, 10, 15, 6, 0, 0, 0, time.UTC))
	fx := fixtures.CreateStayFixture(client)
	ctx := client.Context()
	if err := feature.For(&fx.Prop).Activate(ctx, features.AiAssistant); err != nil {
		t.Fatal(err)
	}
	stay := fixtures.CreateBookedStay(t, fx, fx.Prop.BusinessDate, fx.Prop.BusinessDate.AddDays(2), client)
	if _, err := db.Exec(ctx, "update stay_nights set amount = ? where stay_id = ?", numeric.MustParse("150.00"), stay.ID); err != nil {
		t.Fatal(err)
	}

	thread := seedThread(t, client, fx.Prop, models.AIPlaceConciergeLobby, nil)
	_ = model.Create(ctx, &models.AITurn{
		PropertyID: fx.Prop.ID, AIThreadID: thread.ID, Model: "gpt-6-luna",
		CostMicros: 1_234_567, Outcome: models.AIOutcomeBooked, StayID: &stay.ID,
		CreatedAt: time.Date(2026, 9, 10, 8, 0, 0, 0, time.UTC),
	})

	usageURL := "/p/" + fx.Prop.Code + "/settings/ai-assistant/usage"
	client.ActingAs(&fx.User).Get(usageURL+"?month=2026-09").AssertOK().
		AssertProp("settings.month", "2026-09").
		AssertProp("settings.spentUsd", "1.23").
		AssertProp("settings.bookings.0.reference", stay.Reference).
		AssertProp("settings.bookings.0.unitTotal", "300.00").
		AssertProp("settings.bookedUnitTotal", "300.00")

	client.ActingAs(&fx.User).Get(usageURL).AssertOK().
		AssertProp("settings.turns", 0).
		AssertInertiaMatches(func(props *webtest.JSON) { props.Count("settings.bookings", 0) })

	client.ActingAs(&fx.User).Get(usageURL + "?month=September").AssertInvalid("month")
}

func TestNearCapWarningSentOncePerMonthAt80Percent(t *testing.T) {
	f := aiSetup(t, true)
	notifs := notificationtest.New(f.client)
	ctx := f.client.Context()
	ops := fixtures.CreateStaffWithRole(t, f.client, f.prop, models.RoleOperations)

	if _, err := aiassistant.SetMonthlyCap(ctx, &f.owner, &f.prop, new(int64(10_000))); err != nil {
		t.Fatal(err)
	}
	thread := seedThread(t, f.client, f.prop, models.AIPlaceConciergeLobby, nil)
	_ = model.Create(ctx, &models.AITurn{
		PropertyID: f.prop.ID, AIThreadID: thread.ID,
		Model: "gpt-6-luna", CostMicros: 6_000, Outcome: models.AIOutcomeAnswered,
		CreatedAt: time.Date(2026, 10, 10, 6, 0, 0, 0, time.UTC),
	})

	// 6,000 + 1,000 = 7,000 (70%): no warning yet.
	if _, err := aiassistant.RecordTurn(ctx, aiassistant.RecordTurnInput{Thread: thread, Model: "gpt-6-luna", InputTokens: 10_000}); err != nil {
		t.Fatal(err)
	}
	notifs.AssertNothingSent()

	// + 1,000 = 8,000 (80%): sends warning to owner (settings.manage), not operations.
	if _, err := aiassistant.RecordTurn(ctx, aiassistant.RecordTurnInput{Thread: thread, Model: "gpt-6-luna", InputTokens: 10_000}); err != nil {
		t.Fatal(err)
	}
	notifs.AssertSentTo(&f.owner, func(s notificationtest.Sent[notifications.AICapNearlyReached]) bool {
		return s.Notification.SpentUSD == "0.01" && s.Notification.CapUSD == "0.01"
	})
	notifs.AssertSentTimes[notifications.AICapNearlyReached](1)
	f.client.AssertDatabaseMissing("staff_notifications", db.Values{"user_id": ops.ID, "notification_type": string(models.NotifAICapNearlyReached)})

	// + 1,000 = 9,000 (90%): already warned this month -> still 1.
	if _, err := aiassistant.RecordTurn(ctx, aiassistant.RecordTurnInput{Thread: thread, Model: "gpt-6-luna", InputTokens: 10_000}); err != nil {
		t.Fatal(err)
	}
	notifs.AssertSentTimes[notifications.AICapNearlyReached](1)

	// 1 November in Kuala Lumpur (2026-10-31 16:30 UTC): new month resets warning.
	f.client.TravelTo(time.Date(2026, 10, 31, 16, 30, 0, 0, time.UTC))
	_ = model.Create(ctx, &models.AITurn{
		PropertyID: f.prop.ID, AIThreadID: thread.ID,
		Model: "gpt-6-luna", CostMicros: 7_000, Outcome: models.AIOutcomeAnswered,
		CreatedAt: time.Date(2026, 10, 31, 16, 15, 0, 0, time.UTC),
	})
	if _, err := aiassistant.RecordTurn(ctx, aiassistant.RecordTurnInput{Thread: thread, Model: "gpt-6-luna", InputTokens: 10_000}); err != nil {
		t.Fatal(err)
	}
	notifs.AssertSentTimes[notifications.AICapNearlyReached](2)
}

func TestNearCapRespectsMailOptOutAndBlockedOutcome(t *testing.T) {
	f := aiSetup(t, true)
	notifs := notificationtest.New(f.client)
	ctx := f.client.Context()
	thread := seedThread(t, f.client, f.prop, models.AIPlaceConciergeLobby, nil)

	// No cap -> no warning and not blocked.
	if _, err := aiassistant.RecordTurn(ctx, aiassistant.RecordTurnInput{Thread: thread, Model: "gpt-6-luna", InputTokens: 10_000}); err != nil {
		t.Fatal(err)
	}
	notifs.AssertNothingSent()
	if blocked, err := aiassistant.BlockedOutcome(ctx, &f.prop); err != nil || blocked != nil {
		t.Fatalf("expected no block without cap, got %v (%v)", blocked, err)
	}

	// Turn off mail preference for near-cap notification, then hit cap.
	err := core.SaveNotificationPreferences(ctx, &f.prop, &f.owner, []core.PreferenceInput{
		{Type: models.NotifAICapNearlyReached, MailEnabled: false, InAppEnabled: true},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := aiassistant.SetMonthlyCap(ctx, &f.owner, &f.prop, new(int64(2_000))); err != nil {
		t.Fatal(err)
	}
	if _, err := aiassistant.RecordTurn(ctx, aiassistant.RecordTurnInput{Thread: thread, Model: "gpt-6-luna", InputTokens: 10_000}); err != nil {
		t.Fatal(err)
	}
	notifs.AssertNothingSent()
	f.client.AssertDatabaseHas("staff_notifications", db.Values{
		"user_id": f.owner.ID, "notification_type": string(models.NotifAICapNearlyReached),
	})

	blocked, err := aiassistant.BlockedOutcome(ctx, &f.prop)
	if err != nil || blocked == nil || *blocked != models.AIOutcomeCapReached {
		t.Fatalf("expected cap-reached block at 2000/2000, got %v (%v)", blocked, err)
	}

	// Clear cap and mark key failing -> blocked as failed.
	_, _ = aiassistant.SetMonthlyCap(ctx, &f.owner, &f.prop, nil)
	seedKey(t, f.client, f.prop, "sk-test-block-1234", new(models.AIKeyFailing))
	blocked, err = aiassistant.BlockedOutcome(ctx, &f.prop)
	if err != nil || blocked == nil || *blocked != models.AIOutcomeFailed {
		t.Fatalf("expected failed block when key is failing, got %v (%v)", blocked, err)
	}
	_ = core.PropertyLocation(ctx, f.prop.ID)
}
