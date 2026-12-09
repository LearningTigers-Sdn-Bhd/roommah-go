package aiassistant

import (
	"context"
	"encoding/json"
	"slices"
	"strings"
	"time"

	"go.laravel.com/model"

	"app/integrations/openai"
	"app/models"
)

const maxToolCalls = 4

type agentTurn struct {
	evaluating     bool
	property       *models.Property
	thread         *models.AIThread
	turn           *RecordTurnInput
	handover       string
	input          ReplyInput
	facts          propertyKnowledge
	draft          *GuestRequestDraft
	providerOutput [][]json.RawMessage
	providerFailed bool
	cards          []ReplyCard
	quoteID        int64
	quoteURL       string
	guestRequestID *int64
}

func (a *agentTurn) run(ctx context.Context, gateway *openai.HTTPGateway, key string, setting *models.PropertySetting) (string, error, error) {
	input, err := chatHistory(ctx, a.thread)
	if err != nil {
		return "", nil, err
	}
	return a.runWithHistory(ctx, gateway, key, setting, input)
}

func (a *agentTurn) runWithHistory(ctx context.Context, gateway *openai.HTTPGateway, key string, setting *models.PropertySetting, input []any) (string, error, error) {
	instructions, err := a.instructions(ctx, setting)
	if err != nil {
		return "", nil, err
	}
	tools, err := a.tools(ctx)
	if err != nil {
		return "", nil, err
	}
	return a.runToolLoop(ctx, gateway, key, instructions, input, tools)
}

func (a *agentTurn) runToolLoop(ctx context.Context, gateway *openai.HTTPGateway, key, instructions string, input []any, tools []openai.Function) (text string, providerErr, err error) {
	providerCtx, cancel := context.WithTimeout(ctx, 45*time.Second)
	defer cancel()
	for calls := 0; ; {
		response, err := gateway.Respond(providerCtx, key, instructions, input, tools)
		if err != nil {
			return "", err, nil
		}
		a.recordProviderResponse(response)
		if response.Status != "" && response.Status != "completed" {
			return "", openai.ErrProviderUnavailable, nil
		}
		callsMade, answer, err := a.readOutput(response.Output)
		if err != nil {
			return "", err, nil
		}
		if len(callsMade) == 0 {
			return answer, nil, nil
		}
		if calls+len(callsMade) > maxToolCalls {
			text, err := a.toolLimitHandover(ctx)
			return text, nil, err
		}
		calls += len(callsMade)
		for _, item := range response.Output {
			input = append(input, item)
		}
		for _, call := range callsMade {
			output, finalText, err := a.callTool(ctx, tools, call)
			if err != nil || finalText != "" {
				return finalText, nil, err
			}
			input = append(input, openai.FunctionOutput{Type: "function_call_output", CallID: call.CallID, Output: output})
		}
	}
}

func (a *agentTurn) toolLimitHandover(ctx context.Context) (string, error) {
	a.turn.Outcome = new(models.AIOutcomeEscalated)
	if a.thread.Place == models.AIPlaceStaff {
		a.turn.Outcome = new(models.AIOutcomeRefused)
	}
	return a.escalate(ctx, "The assistant needed more than four tools to answer the guest.")
}

func (a *agentTurn) recordProviderResponse(response openai.Response) {
	a.recordProviderUsage(response)
	a.providerOutput = append(a.providerOutput, response.Output)
}

func (a *agentTurn) recordProviderUsage(response openai.Response) {
	a.turn.InputTokens += response.Usage.InputTokens
	a.turn.OutputTokens += response.Usage.OutputTokens
	a.turn.CachedInputTokens += response.Usage.InputTokensDetails.CachedTokens
}

func (a *agentTurn) readOutput(raw []json.RawMessage) ([]openai.Item, string, error) {
	var calls []openai.Item
	var answer strings.Builder
	for _, encoded := range raw {
		var item openai.Item
		if err := json.Unmarshal(encoded, &item); err != nil {
			return nil, "", openai.ErrProviderUnavailable
		}
		switch item.Type {
		case "function_call":
			if item.CallID == "" || slices.ContainsFunc(calls, func(old openai.Item) bool { return old.CallID == item.CallID }) {
				return nil, "", openai.ErrProviderUnavailable
			}
			calls = append(calls, item)
		case "message":
			for _, part := range item.Content {
				switch part.Type {
				case "refusal":
					a.turn.Outcome = new(models.AIOutcomeRefused)
					if part.Refusal == "" {
						return nil, a.handover, nil
					}
					return nil, part.Refusal, nil
				case "output_text":
					answer.WriteString(part.Text)
				}
			}
		}
	}
	text := strings.TrimSpace(answer.String())
	if text == "" && len(calls) == 0 {
		return nil, "", openai.ErrProviderUnavailable
	}
	return calls, text, nil
}

func chatHistory(ctx context.Context, thread *models.AIThread) ([]any, error) {
	rows, err := model.Query[models.AIMessage]().WhereEq("property_id", thread.PropertyID).
		WhereEq("ai_thread_id", thread.ID).WhereIn("role", []models.AIMessageRole{models.AIMessageUser, models.AIMessageAssistant}).
		OrderByDesc("id").Limit(24).Get(ctx)
	if err != nil {
		return nil, err
	}
	input := make([]any, 0, len(rows))
	for i := len(rows) - 1; i >= 0; i-- {
		input = append(input, openai.Message{Role: string(rows[i].Role), Content: rows[i].Content})
	}
	return input, nil
}
