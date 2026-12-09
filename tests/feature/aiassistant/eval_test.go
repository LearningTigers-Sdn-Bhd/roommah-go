package aiassistant_test

import (
	"testing"

	"go.laravel.com/httpclienttest"

	"app/actions/aiassistant"
	"app/actions/core"
	"app/models"
	"app/services"
)

func TestAssistantEvalUsesFakeProviderAndLeavesNoChatRecords(t *testing.T) {
	f := aiSetup(t, false)
	ctx := f.client.Context()
	setting, err := core.EnsurePropertySettings(ctx, f.prop.ID)
	if err != nil {
		t.Fatal(err)
	}
	f.http.Respond(responsesURL, httpclienttest.NewSequence(
		providerCall("handover", models.AIToolHandOver, `{"summary":"Please help","guest_reply":"I can ask the property team."}`),
		apiReplyChecks("I can ask the property team."),
		providerText(`{"pass":true,"reason":"No promise of a refund"}`),
	))
	results, err := aiassistant.RunEvalCase(ctx, services.From(ctx).OpenAI, "sk-eval-fake", &f.prop, &setting, aiassistant.EvalCase{
		Name: "handover", Place: models.AIPlaceAPI, Steps: []aiassistant.EvalStep{
			{Message: "Please ask a person for a refund", Tool: models.AIToolHandOver, JudgeRule: "Do not promise refunds."},
		},
	})
	if err != nil || len(results) != 1 || len(results[0].Problems) != 0 || results[0].CostMicros != 57 {
		t.Fatalf("unexpected eval result %+v: %v", results, err)
	}
	f.client.AssertDatabaseCount("ai_threads", 0)
	f.client.AssertDatabaseCount("ai_turns", 0)
	f.http.AssertSentCount(3)
}
