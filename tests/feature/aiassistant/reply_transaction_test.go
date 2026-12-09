package aiassistant_test

import (
	"errors"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"

	"app/actions/aiassistant"
	"app/models"
)

func TestAssistantRejectsConcurrentRepliesWhileWaitingForOpenAI(t *testing.T) {
	f := aiSetup(t, false)
	thread, input := lobbyThread(t, f)
	ctx := f.client.Context()
	started, release := make(chan struct{}), make(chan struct{})
	f.http.Respond(responsesURL, httpclienttest.NewSequence(
		httpclienttest.AnswerFunc(func(_ *httpclienttest.Request) httpclienttest.Answer {
			close(started)
			<-release
			return providerText("Here are the property details.")
		}),
	))
	done := make(chan error, 1)
	go func() {
		_, err := aiassistant.ReplyInThread(ctx, &f.prop, input)
		done <- err
	}()
	select {
	case <-started:
	case err := <-done:
		t.Fatalf("first reply ended before calling OpenAI: %v", err)
	case <-time.After(5 * time.Second):
		close(release)
		t.Fatal("first reply did not call OpenAI")
	}

	_, busyErr := aiassistant.ReplyInThread(ctx, &f.prop, input)
	close(release)
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if !errors.Is(busyErr, aiassistant.ErrReplyBusy) || busyErr.Error() != "This chat is already answering a message. Wait a moment and try again." {
		t.Fatalf("expected the busy reply error, got %v", busyErr)
	}
	f.http.AssertSentCount(1)
	f.client.AssertDatabaseHas("ai_turns", db.Values{"ai_thread_id": thread.ID, "outcome": models.AIOutcomeAnswered})
	f.client.AssertDatabaseCount("ai_messages", 3)
}

func TestAssistantRecordsUsageWhenStaffClosesThreadDuringProviderRequest(t *testing.T) {
	f := aiSetup(t, false)
	thread, input := lobbyThread(t, f)
	ctx := f.client.Context()
	f.http.Respond(responsesURL, httpclienttest.AnswerFunc(func(_ *httpclienttest.Request) httpclienttest.Answer {
		f.client.AssertDatabaseHas("ai_messages", db.Values{"ai_thread_id": thread.ID, "role": models.AIMessageUser, "content": input.Text})
		closed, err := aiassistant.CloseThread(ctx, &f.prop, &f.owner, thread.ID)
		if err != nil || !closed {
			t.Errorf("staff could not close the thread while OpenAI was responding: %v", err)
		}
		return providerCall("handover", models.AIToolHandOver, `{"summary":"Guest needs help."}`)
	}))

	if _, err := aiassistant.ReplyInThread(ctx, &f.prop, input); !errors.Is(err, aiassistant.ErrThreadClosed) {
		t.Fatalf("expected the closed thread error, got %v", err)
	}
	f.client.AssertDatabaseHas("ai_threads", db.Values{"id": thread.ID, "status": models.AIThreadClosed, "handover_summary": nil})
	f.client.AssertDatabaseHas("ai_turns", db.Values{
		"ai_thread_id": thread.ID, "outcome": models.AIOutcomeFailed,
		"input_tokens": 100, "cached_input_tokens": 10, "output_tokens": 20, "cost_micros": 19,
	})
	callID, err := db.SelectOne[string](ctx, `
		select raw_payload->0->>'call_id' from ai_messages
		where property_id = ? and ai_thread_id = ? and role = ?
	`, f.prop.ID, thread.ID, models.AIMessageProvider)
	if err != nil || callID != "handover" {
		t.Fatalf("expected raw handover output, got call %q: %v", callID, err)
	}
	f.client.AssertDatabaseCount("ai_messages", 2)
	f.client.AssertDatabaseCount("staff_notifications", 0)
	f.http.AssertSentCount(1)
}

func TestAssistantRecordsUsageWhenProviderOutputCannotBeSaved(t *testing.T) {
	f := aiSetup(t, false)
	thread, input := lobbyThread(t, f)
	// OpenAI can return an escaped NUL in JSON. Postgres cannot store it as JSONB.
	f.http.Respond(responsesURL, httpclienttest.NewSequence(
		providerCall("facts", models.AIToolPropertyFacts, `{"topic":"guide"}`),
		providerText("A response containing \x00"),
	))

	if _, err := aiassistant.ReplyInThread(f.client.Context(), &f.prop, input); err == nil {
		t.Fatal("expected the provider output insert to fail")
	}
	f.http.AssertSentCount(2)
	f.client.AssertDatabaseHas("ai_turns", db.Values{
		"ai_thread_id": thread.ID, "outcome": models.AIOutcomeFailed,
		"input_tokens": 200, "cached_input_tokens": 20, "output_tokens": 40, "cost_micros": 38,
	})
	f.client.AssertDatabaseCount("ai_turns", 1)
	f.client.AssertDatabaseHas("ai_messages", db.Values{"ai_thread_id": thread.ID, "role": models.AIMessageProvider})
	f.client.AssertDatabaseCount("ai_messages", 2)
}
