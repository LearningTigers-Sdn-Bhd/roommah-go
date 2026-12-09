package aiassistant_test

import (
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/model"

	"app/actions/aiassistant"
	"app/database/factories"
	"app/models"
)

const responsesURL = "https://api.openai.com/v1/responses"

func lobbyThread(t *testing.T, f aiFixture) (models.AIThread, aiassistant.ReplyInput) {
	t.Helper()
	seedKey(t, f.client, f.prop, "sk-agent-test-key", new(models.AIKeyWorking))
	seedScope(t, f.client, f.prop, models.AIScopeConcierge, true, true)
	access := aiassistant.ThreadAccess{Place: models.AIPlaceConciergeLobby}
	thread, err := aiassistant.OpenThread(f.client.Context(), &f.prop, access, "")
	if err != nil {
		t.Fatal(err)
	}
	return thread, aiassistant.ReplyInput{ThreadID: thread.ID, Access: access, Text: "Tell me about the property.", Language: "ms-MY"}
}

func providerCall(id string, tool models.AITool, args string) httpclienttest.Response {
	return providerResponse(map[string]any{"type": "function_call", "call_id": id, "name": tool, "arguments": args})
}

func providerText(text string) httpclienttest.Response {
	return providerResponse(map[string]any{
		"type": "message", "role": "assistant", "content": []any{map[string]any{"type": "output_text", "text": text}},
	})
}

func providerResponse(item map[string]any) httpclienttest.Response {
	return httpclienttest.JSON(map[string]any{
		"status": "completed", "output": []any{item},
		"usage": map[string]any{"input_tokens": 100, "output_tokens": 20, "input_tokens_details": map[string]any{"cached_tokens": 10}},
	})
}

func TestAssistantCallsAllowedToolsAndRecordsOneTurnPerGuestMessage(t *testing.T) {
	f := aiSetup(t, false)
	thread, input := lobbyThread(t, f)
	f.http.Respond(responsesURL, httpclienttest.NewSequence(
		providerCall("call_facts", models.AIToolPropertyFacts, `{"topic":"guide"}`),
		providerText("Here are the property details."),
		providerText("Yes, those are the details."),
	))
	first, err := aiassistant.ReplyInThread(f.client.Context(), &f.prop, input)
	if err != nil || first.Text != "Here are the property details." || first.Turn.InputTokens != 200 ||
		first.Turn.OutputTokens != 40 || first.Turn.CachedInputTokens != 20 || first.Turn.CostMicros != 38 ||
		first.Turn.Outcome != models.AIOutcomeAnswered {
		t.Fatalf("unexpected first reply %+v: %v", first, err)
	}
	input.Text, input.Language = "Can you repeat that?", "en"
	if _, err := aiassistant.ReplyInThread(f.client.Context(), &f.prop, input); err != nil {
		t.Fatal(err)
	}
	requests := f.http.Sent()
	if len(requests) != 3 || !requests[0].HasHeader("Authorization", "Bearer sk-agent-test-key") || requests[0].Data()["store"] != false {
		t.Fatalf("expected three private OpenAI requests, got %d", len(requests))
	}
	toolInput := requests[1].Data()["input"].([]any)
	last := toolInput[len(toolInput)-1].(map[string]any)
	if last["type"] != "function_call_output" || last["call_id"] != "call_facts" {
		t.Fatalf("tool reply did not continue call: %v", last)
	}
	history := requests[2].Data()["input"].([]any)
	if len(history) != 3 || history[1].(map[string]any)["content"] != first.Text {
		t.Fatalf("expected only visible messages in next turn: %v", history)
	}
	f.client.AssertDatabaseHas("ai_turn_tools", db.Values{"ai_turn_id": first.Turn.ID, "tool": models.AIToolPropertyFacts, "succeeded": true})
	f.client.AssertDatabaseHas("ai_threads", db.Values{"id": thread.ID, "language": "ms"})
	f.client.AssertDatabaseCount("ai_turns", 2)
	f.client.AssertDatabaseCount("ai_messages", 7)
}

func TestAssistantBlocksAtCapAndAfterKeyRefusal(t *testing.T) {
	f := aiSetup(t, false)
	thread, input := lobbyThread(t, f)
	ctx := f.client.Context()
	if _, err := aiassistant.RecordTurn(ctx, aiassistant.RecordTurnInput{Thread: thread, Model: "gpt-6-luna", InputTokens: 10000}); err != nil {
		t.Fatal(err)
	}
	cap := int64(1000)
	if _, err := aiassistant.SetMonthlyCap(ctx, &f.owner, &f.prop, &cap); err != nil {
		t.Fatal(err)
	}
	reply, err := aiassistant.ReplyInThread(ctx, &f.prop, input)
	if err != nil || reply.Turn.Outcome != models.AIOutcomeCapReached || reply.Turn.CostMicros != 0 || reply.Text == "" {
		t.Fatalf("unexpected capped reply %+v: %v", reply, err)
	}
	f.http.AssertSentCount(0)
	if _, err := aiassistant.SetMonthlyCap(ctx, &f.owner, &f.prop, nil); err != nil {
		t.Fatal(err)
	}
	f.http.Respond(responsesURL, httpclienttest.Status(401))
	for range 2 {
		reply, err = aiassistant.ReplyInThread(ctx, &f.prop, input)
		if err != nil || reply.Turn.Outcome != models.AIOutcomeFailed || reply.Turn.CostMicros != 0 || reply.Text == "" {
			t.Fatalf("unexpected failed-key reply %+v: %v", reply, err)
		}
	}
	f.http.AssertSentCount(1)
	f.client.AssertDatabaseHas("property_settings", db.Values{"property_id": f.prop.ID, "ai_key_status": models.AIKeyFailing})
}

func TestAssistantRejectsUnadvertisedStayToolAndThreadScopes(t *testing.T) {
	f := aiSetup(t, false)
	_, input := lobbyThread(t, f)
	ctx := f.client.Context()
	wrong := input
	wrong.Access = aiassistant.ThreadAccess{Place: models.AIPlaceConciergeStay, StayID: new(int64(99999))}
	if _, err := aiassistant.ReplyInThread(ctx, &f.prop, wrong); err == nil {
		t.Fatal("accepted an unrelated stay")
	}
	other := f.client.Create(factories.Property)
	if _, err := aiassistant.ReplyInThread(ctx, &other, input); err == nil {
		t.Fatal("accepted a thread from another property")
	}
	f.http.Respond(responsesURL, providerCall("blocked", models.AIToolReadMyStay, `{"stay_id":99999}`))
	reply, err := aiassistant.ReplyInThread(ctx, &f.prop, input)
	if err != nil || reply.Turn.Outcome != models.AIOutcomeFailed || reply.Status != models.AIThreadEscalated {
		t.Fatalf("unexpected unauthorized tool reply %+v: %v", reply, err)
	}
	f.http.AssertSentCount(1)
	f.client.AssertDatabaseCount("ai_turn_tools", 0)
}

func TestAssistantHandsOverAtFifthToolCall(t *testing.T) {
	f := aiSetup(t, false)
	thread, input := lobbyThread(t, f)
	f.http.Respond(responsesURL, httpclienttest.NewSequence(
		providerCall("one", models.AIToolPropertyFacts, `{"topic":"guide"}`),
		providerCall("two", models.AIToolPropertyFacts, `{"topic":"amenities"}`),
		providerCall("three", models.AIToolPropertyFacts, `{"topic":"nearby"}`),
		providerCall("four", models.AIToolPropertyFacts, `{"topic":"unit_types"}`),
		providerCall("five", models.AIToolPropertyFacts, `{"topic":"guide"}`),
	))
	reply, err := aiassistant.ReplyInThread(f.client.Context(), &f.prop, input)
	if err != nil || reply.Turn.Outcome != models.AIOutcomeEscalated || reply.Turn.InputTokens != 500 {
		t.Fatalf("unexpected tool-limit reply %+v: %v", reply, err)
	}
	f.client.AssertDatabaseCount("ai_turn_tools", 4)
	f.client.AssertDatabaseHas("ai_threads", db.Values{"id": thread.ID, "status": models.AIThreadEscalated})
	row, err := model.Query[models.AIThread]().WhereEq("property_id", f.prop.ID).WhereEq("id", thread.ID).First(f.client.Context())
	if err != nil || row.EscalatedAt == nil {
		t.Fatalf("expected an escalation timestamp: %+v, %v", row, err)
	}
}
