package aiassistant_test

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/feature"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/model"
	"go.laravel.com/queuetest"

	"app/actions/aiassistant"
	"app/actions/core"
	"app/database/factories"
	"app/features"
	"app/models"
	"app/tests/fixtures"
)

func TestAssistantHandoverDispatchesAfterCommitAndStaffCanResolveAndClose(t *testing.T) {
	f := aiSetup(t, false)
	queuetest.New(f.client)
	thread, input := lobbyThread(t, f)
	ctx := f.client.Context()
	endpoint := f.client.Create(factories.WebhookEndpoint, func(endpoint *models.WebhookEndpoint) { endpoint.PropertyID = f.prop.ID })
	subscription := models.WebhookEndpointEvent{WebhookEndpointID: endpoint.ID, Event: models.WebhookAIEscalated}
	if err := model.Create(ctx, &subscription); err != nil {
		t.Fatal(err)
	}
	f.http.Respond(responsesURL, httpclienttest.NewSequence(
		providerCall("rollback", models.AIToolHandOver, `{"summary":"This reply rolls back."}`),
		providerCall("first", models.AIToolHandOver, `{"summary":"Guest asks about late arrival."}`),
		providerCall("followup", models.AIToolHandOver, `{"summary":"Guest also needs parking."}`),
		providerCall("next", models.AIToolHandOver, `{"summary":"Guest asks for another call."}`),
	))
	rollback := errors.New("roll back test turn")
	if err := db.Transaction(ctx, func(ctx context.Context) error {
		if _, err := aiassistant.ReplyInThread(ctx, &f.prop, input); err != nil {
			return err
		}
		return rollback
	}); !errors.Is(err, rollback) {
		t.Fatal(err)
	}
	f.client.AssertDatabaseCount("webhook_deliveries", 0)

	for range 2 {
		reply, err := aiassistant.ReplyInThread(ctx, &f.prop, input)
		if err != nil || reply.Status != models.AIThreadEscalated || reply.Turn.Outcome != models.AIOutcomeEscalated {
			t.Fatalf("unexpected handover reply %+v: %v", reply, err)
		}
	}
	f.client.AssertDatabaseCount("webhook_deliveries", 1)
	delivery, err := core.WebhookDeliveryQuery(f.prop.ID).WhereEq("event", models.WebhookAIEscalated).First(ctx)
	if err != nil || !strings.Contains(delivery.Body.Value, "Guest asks about late arrival.") ||
		strings.Contains(delivery.Body.Value, input.Text) || !strings.Contains(delivery.Body.Value, thread.ID) {
		t.Fatalf("unexpected handover webhook %+v: %v", delivery, err)
	}
	f.client.AssertDatabaseHas("staff_notifications", db.Values{"property_id": f.prop.ID, "user_id": f.owner.ID, "notification_type": models.NotifAIThreadEscalated})
	base := "/p/" + f.prop.Code + "/ai-chats"
	detail := base + "?thread=" + thread.ID
	f.client.ActingAs(&f.owner).Get(detail).AssertOK().AssertInertia("Operations/AiChats").
		AssertProp("waiting", 1).
		AssertProp("thread.summary", "Guest asks about late arrival.\nGuest also needs parking.").
		AssertProp("thread.messages.0.content", input.Text)
	f.client.ActingAs(&f.owner).From(detail).Patch(base+"/"+thread.ID, url.Values{}).AssertRedirectBack()
	f.client.AssertDatabaseHas("ai_threads", db.Values{"id": thread.ID, "status": models.AIThreadOpen, "resolved_by_user_id": f.owner.ID})

	if _, err := aiassistant.ReplyInThread(ctx, &f.prop, input); err != nil {
		t.Fatal(err)
	}
	f.client.AssertDatabaseCount("webhook_deliveries", 2)
	f.client.ActingAs(&f.owner).From(detail).Delete(base + "/" + thread.ID).AssertRedirectBack()
	f.client.AssertDatabaseHas("ai_threads", db.Values{"id": thread.ID, "status": models.AIThreadClosed})
	if _, err := aiassistant.ReplyInThread(ctx, &f.prop, input); !errors.Is(err, aiassistant.ErrThreadClosed) {
		t.Fatalf("closed thread may still receive messages: %v", err)
	}
	f.http.AssertSentCount(4)
}

func TestChatInboxChecksFeaturePermissionAndProperty(t *testing.T) {
	f := aiSetup(t, false)
	thread, _ := lobbyThread(t, f)
	ctx := f.client.Context()
	base := "/p/" + f.prop.Code + "/ai-chats"
	ops := fixtures.CreateStaffWithRole(t, f.client, f.prop, models.RoleOperations)
	f.client.Get(base).AssertRedirect("/login")
	f.client.ActingAs(&ops).Get(base).AssertOK()
	f.client.ActingAs(&ops).Delete(base + "/" + thread.ID).AssertForbidden()
	other := f.client.Create(factories.Property)
	foreign := seedThread(t, f.client, other, models.AIPlaceConciergeLobby, nil)
	private := seedThread(t, f.client, f.prop, models.AIPlaceStaff, nil)
	for _, id := range []string{foreign.ID, private.ID} {
		f.client.ActingAs(&f.owner).Get(base + "?thread=" + id).AssertNotFound()
		f.client.ActingAs(&f.owner).Delete(base + "/" + id).AssertNotFound()
	}
	if err := feature.For(&f.prop).Deactivate(ctx, features.AiAssistant); err != nil {
		t.Fatal(err)
	}
	f.client.ActingAs(&f.owner).Get(base).AssertNotFound()
	f.http.AssertSentCount(0)
}

func TestChatMaintenanceClosesOnlyQuietOpenThreadsAndPurgesText(t *testing.T) {
	f := aiSetup(t, false)
	thread, input := lobbyThread(t, f)
	ctx := f.client.Context()
	f.http.Respond(responsesURL, providerText("Property details."))
	if _, err := aiassistant.ReplyInThread(ctx, &f.prop, input); err != nil {
		t.Fatal(err)
	}
	api := seedThread(t, f.client, f.prop, models.AIPlaceAPI, nil)
	if _, err := db.Exec(ctx, "update ai_threads set last_message_at = ? where property_id = ? and id = ?", date.Now(ctx), f.prop.ID, api.ID); err != nil {
		t.Fatal(err)
	}
	waiting := seedThread(t, f.client, f.prop, models.AIPlaceConciergeLobby, nil)
	if _, err := db.Exec(ctx, "update ai_threads set status = ?, escalated_at = ?, handover_summary = ? where property_id = ? and id = ?",
		models.AIThreadEscalated, date.Now(ctx), "Private summary", f.prop.ID, waiting.ID); err != nil {
		t.Fatal(err)
	}
	f.client.Travel(24 * time.Hour)
	if err := aiassistant.CloseQuietThreads(ctx); err != nil {
		t.Fatal(err)
	}
	f.client.AssertDatabaseHas("ai_threads", db.Values{"id": api.ID, "status": models.AIThreadClosed})
	f.client.AssertDatabaseHas("ai_threads", db.Values{"id": thread.ID, "status": models.AIThreadOpen})
	f.client.Travel(6 * 24 * time.Hour)
	if err := aiassistant.CloseQuietThreads(ctx); err != nil {
		t.Fatal(err)
	}
	f.client.AssertDatabaseHas("ai_threads", db.Values{"id": thread.ID, "status": models.AIThreadClosed})
	f.client.Travel(83 * 24 * time.Hour)
	if err := aiassistant.PurgeMessageText(ctx); err != nil {
		t.Fatal(err)
	}
	f.client.AssertDatabaseHas("ai_threads", db.Values{"id": waiting.ID, "status": models.AIThreadEscalated, "handover_summary": nil})
	f.client.AssertDatabaseCount("ai_messages", 0)
	f.client.AssertDatabaseCount("ai_turns", 1)
	base := fmt.Sprintf("/p/%s/ai-chats?thread=%s", f.prop.Code, thread.ID)
	f.client.ActingAs(&f.owner).Get(base).AssertOK().AssertDontSee("Property details.")
}
