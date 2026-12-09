package aiassistant_test

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"go.laravel.com/crypt"
	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/actions/aiassistant"
	"app/database/factories"
	"app/models"
)

const chatAPI = "/api/ai/v1/messages"

const apiMessage = `{"channel":"whatsapp","thread":"60123456789@c.us","message":"When is check-in?","guest_name":"Aisha"}`

func apiChatFixture(t *testing.T) (aiFixture, models.AIConnection, string) {
	t.Helper()
	f := aiSetup(t, false)
	seedKey(t, f.client, f.prop, "sk-api-chat-test", new(models.AIKeyWorking))
	seedScope(t, f.client, f.prop, models.AIScopeAPI, true, false)
	connection, token, err := aiassistant.CreateConnection(f.client.Context(), &f.admin, &f.prop, "WhatsApp")
	if err != nil {
		t.Fatal(err)
	}
	return f, connection, token
}

func apiReplyChecks(text string) httpclienttest.Response {
	raw, _ := json.Marshal(map[string]any{"guest_only": true, "reply": text})
	return providerText(string(raw))
}

func TestAPIChatReplayAndBodyConflict(t *testing.T) {
	f, conn, token := apiChatFixture(t)
	f.http.Respond(responsesURL, httpclienttest.NewSequence(providerText("Check-in is at 3 pm."), apiReplyChecks("Check-in is at 3 pm.")))
	api := f.client.WithToken(token).WithHeader("Idempotency-Key", "msg-one")
	first := api.PostBody(chatAPI, "application/json", []byte(apiMessage)).AssertOK().
		AssertJSONPath("reply", "Check-in is at 3 pm.").AssertJSONPath("escalated", false)
	replay := api.PostBody(chatAPI, "application/json", []byte(apiMessage)).AssertOK().AssertHeader("Idempotent-Replayed", "true")
	if replay.Body != first.Body {
		t.Fatalf("replay returned %q, want %q", replay.Body, first.Body)
	}
	api.PostJSON(chatAPI, map[string]string{"channel": "whatsapp", "thread": "same", "message": "New question"}).
		AssertConflict().AssertJSONPath("error.code", "idempotency_conflict")
	f.http.AssertSentCount(2)
	f.client.AssertDatabaseCount("ai_turns", 1)
	f.client.AssertDatabaseHas("ai_threads", db.Values{"property_id": f.prop.ID, "ai_connection_id": conn.ID})
	f.client.AssertDatabaseHas("api_idempotency_keys", db.Values{
		"property_id": f.prop.ID, "api_token_id": conn.APITokenID, "idempotency_key": "msg-one", "status": 200,
	})
}

func TestAPIChatRejectsConcurrentDuplicateUntilReplayCommits(t *testing.T) {
	f, _, token := apiChatFixture(t)
	api := f.client.WithToken(token).WithHeader("Idempotency-Key", "same-message")
	f.http.Respond(responsesURL, httpclienttest.NewSequence(
		httpclienttest.AnswerFunc(func(_ *httpclienttest.Request) httpclienttest.Answer {
			api.PostBody(chatAPI, "application/json", []byte(apiMessage)).AssertConflict().
				AssertJSONPath("error.code", "idempotency_busy")
			f.client.AssertDatabaseCount("ai_turns", 0)
			return providerText("Check-in is at 3 pm.")
		}),
		apiReplyChecks("Check-in is at 3 pm."),
	))
	api.PostBody(chatAPI, "application/json", []byte(apiMessage)).AssertOK()
	api.PostBody(chatAPI, "application/json", []byte(apiMessage)).AssertOK().AssertHeader("Idempotent-Replayed", "true")
	f.client.AssertDatabaseCount("ai_turns", 1)
	f.http.AssertSentCount(2)
}

func TestAPIChatScopesThreadsToConnectionAndRetainsContact(t *testing.T) {
	f, conn, token := apiChatFixture(t)
	ctx := f.client.Context()
	second, otherToken, err := aiassistant.CreateConnection(ctx, &f.admin, &f.prop, "Other connection")
	if err != nil {
		t.Fatal(err)
	}
	f.http.Respond(responsesURL, httpclienttest.NewSequence(
		providerText("First reply."), apiReplyChecks("First reply."),
		providerText("Second reply."), apiReplyChecks("Second reply."),
		providerText("Third reply."), apiReplyChecks("Third reply."),
		providerText("Fourth reply."), apiReplyChecks("Fourth reply."),
	))
	first := apiThreadID(t, f.client.WithToken(token).PostBody(chatAPI, "application/json", []byte(apiMessage)).AssertOK())
	other := apiThreadID(t, f.client.WithToken(otherToken).PostBody(chatAPI, "application/json", []byte(apiMessage)).AssertOK())
	reused := apiThreadID(t, f.client.WithToken(token).PostBody(chatAPI, "application/json", []byte(apiMessage)).AssertOK())
	if first == other || first != reused {
		t.Fatalf("unexpected first/other/reused IDs %s, %s, %s", first, other, reused)
	}
	f.client.Travel(24 * time.Hour)
	current := apiThreadID(t, f.client.WithToken(token).PostBody(chatAPI, "application/json", []byte(apiMessage)).AssertOK())
	if first == current {
		t.Fatal("quiet thread was reused")
	}
	f.client.AssertDatabaseHas("ai_threads", db.Values{"id": first, "status": models.AIThreadClosed, "ai_connection_id": conn.ID})
	f.client.AssertDatabaseHas("ai_threads", db.Values{"id": other, "ai_connection_id": second.ID})
	f.client.AssertDatabaseCount("ai_contacts", 1)
	contact, err := model.Query[models.AIContact]().WhereEq("property_id", f.prop.ID).First(ctx)
	if err != nil || contact.PhoneEncrypted == nil || *contact.PhoneEncrypted == "+60123456789" || contact.GuestID != nil {
		t.Fatalf("unexpected contact privacy or link: %+v, %v", contact, err)
	}
	phone, err := crypt.DecryptString(ctx, *contact.PhoneEncrypted)
	if err != nil || phone != "+60123456789" {
		t.Fatalf("unexpected recovered phone %q: %v", phone, err)
	}
}

func apiThreadID(t *testing.T, response *webtest.Response) string {
	t.Helper()
	var result struct {
		ThreadID string `json:"thread_id"`
	}
	if err := json.Unmarshal([]byte(response.Body), &result); err != nil || result.ThreadID == "" {
		t.Fatalf("invalid reply: %q, %v", response.Body, err)
	}
	return result.ThreadID
}

func TestAPIChatCleansReplyAndRecordsCheckedText(t *testing.T) {
	f, _, token := apiChatFixture(t)
	f.http.Respond(responsesURL, httpclienttest.NewSequence(
		providerText("Note to self: read times. Check-in is at 3 pm."),
		providerText(`{"guest_only":false,"reply":"Check-in is at 3 pm."}`),
		apiReplyChecks("Check-in is at 3 pm."),
	))
	f.client.WithToken(token).PostBody(chatAPI, "application/json", []byte(apiMessage)).AssertOK().
		AssertJSONPath("reply", "Check-in is at 3 pm.")
	f.client.AssertDatabaseHas("ai_messages", db.Values{"role": "assistant", "content": "Check-in is at 3 pm."})
	f.client.AssertDatabaseHas("ai_turns", db.Values{"input_tokens": 300, "output_tokens": 60})
	f.http.AssertSentCount(3)
}

func TestAPIChatUnavailableAndInvalidFields(t *testing.T) {
	f, conn, token := apiChatFixture(t)
	f.client.PostBody(chatAPI, "application/json", []byte(apiMessage)).AssertUnauthorized()
	f.client.WithToken(token).PostJSON(chatAPI, map[string]string{"channel": "im", "message": ""}).
		AssertUnprocessable().AssertJSONPath("error.code", "invalid_fields")
	other := f.client.Create(factories.Property)
	if _, err := aiassistant.FindOrStartAPIThread(f.client.Context(), &other, conn, aiassistant.APIMessage{}); err == nil {
		t.Fatal("accepted another property's connection")
	}
	changed, err := aiassistant.RevokeConnection(f.client.Context(), &f.admin, &f.prop, conn.ID)
	if err != nil || !changed {
		t.Fatalf("revoke: %v", err)
	}
	f.client.WithToken(token).PostBody(chatAPI, "application/json", []byte(apiMessage)).AssertUnauthorized()
	f.http.AssertSentCount(0)
}

func TestAPIChatPersistsProviderFailureAlongsideReplay(t *testing.T) {
	f, _, token := apiChatFixture(t)
	f.http.Respond(responsesURL, httpclienttest.Status(http.StatusServiceUnavailable))
	api := f.client.WithToken(token).WithHeader("Idempotency-Key", "provider-outage")
	api.PostBody(chatAPI, "application/json", []byte(apiMessage)).AssertStatus(http.StatusServiceUnavailable)
	api.PostBody(chatAPI, "application/json", []byte(apiMessage)).AssertStatus(http.StatusServiceUnavailable).
		AssertHeader("Idempotent-Replayed", "true")
	f.client.AssertDatabaseHas("ai_turns", db.Values{"outcome": models.AIOutcomeFailed})
	f.client.AssertDatabaseCount("ai_turns", 1)
	f.http.AssertSentCount(1)
}

func TestAPIChatTurnRollsBackWhenReplayCannotBeSaved(t *testing.T) {
	f, conn, _ := apiChatFixture(t)
	f.http.Respond(responsesURL, httpclienttest.NewSequence(providerText("Welcome."), apiReplyChecks("Welcome.")))
	_, err := aiassistant.AnswerAPIMessage(f.client.Context(), &f.prop, conn,
		aiassistant.APIMessage{Channel: models.AIChannelOther, Reference: "chat", Text: "Hello"}, nil,
		func(ctx context.Context, reply aiassistant.Reply) error {
			if _, err := db.SelectOne[int64](ctx, "select id from ai_turns where property_id = ? and id = ?", f.prop.ID, reply.Turn.ID); err != nil {
				t.Errorf("turn is not in the replay transaction: %v", err)
			}
			return context.DeadlineExceeded
		})
	if err == nil {
		t.Fatal("expected replay persistence failure")
	}
	f.client.AssertDatabaseCount("ai_turns", 0)
	f.client.AssertDatabaseHas("ai_messages", db.Values{"role": "user", "content": "Hello"})
}
