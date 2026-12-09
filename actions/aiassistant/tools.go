package aiassistant

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strings"

	"go.laravel.com/db"

	"app/actions/guestapp"
	"app/integrations/openai"
	"app/models"
)

var errToolArguments = errors.New("The request needs more information.")

const emptyArguments = `{"type":"object","properties":{},"additionalProperties":false}`

func function(tool models.AITool, description, schema string) openai.Function {
	return openai.Function{Type: "function", Name: string(tool), Description: description, Parameters: json.RawMessage(schema), Strict: true}
}

func (a *agentTurn) tools(ctx context.Context) ([]openai.Function, error) {
	tools := []openai.Function{function(models.AIToolHandOver, "Ask staff for help. Summarize the issue without secrets or the full chat. Translate the configured handover message into the guest's language in guest_reply. If already handed over, say only that the team has this question too.",
		`{"type":"object","properties":{"summary":{"type":"string"},"guest_reply":{"type":"string"}},"required":["summary","guest_reply"],"additionalProperties":false}`)}
	if a.thread.Place == models.AIPlaceStaff {
		return a.scopedTools(ctx, tools, []scopedTool{
			{models.AIScopeDailyNumbers, function(models.AIToolDailyNumbers, "Counts for the property's current business day.", emptyArguments)},
			{models.AIScopeHowTo, function(models.AIToolHowTo, "Find a procedure in the staff guide.", `{"type":"object","properties":{"query":{"type":"string"}},"required":["query"],"additionalProperties":false}`)},
		})
	}
	tools = append(tools, function(models.AIToolPropertyFacts, "Read one section of the public guide.",
		`{"type":"object","properties":{"topic":{"type":"string","enum":["guide","unit_types","amenities","nearby"]}},"required":["topic"],"additionalProperties":false}`))
	capabilities := []scopedTool{{models.AIScopeUnitQuotes, checkUnitsTool}}
	if a.input.IssueQuote != nil {
		capabilities = append(capabilities, scopedTool{models.AIScopeUnitQuotes, quoteLinkTool})
	}
	if a.thread.Place == models.AIPlaceConciergeStay {
		capabilities = append(capabilities,
			scopedTool{models.AIScopeStayDetails, function(models.AIToolReadMyStay, "Read the authenticated guest's own stay dates, unit type and balance.", emptyArguments)},
			scopedTool{models.AIScopeGuestRequests, guestRequestTool})
	}
	return a.scopedTools(ctx, tools, capabilities)
}

type scopedTool struct {
	scope    models.AIScope
	function openai.Function
}

func (a *agentTurn) scopedTools(ctx context.Context, tools []openai.Function, capabilities []scopedTool) ([]openai.Function, error) {
	for _, tool := range capabilities {
		if a.evaluating {
			tools = append(tools, tool.function)
			continue
		}
		on, err := IsOn(ctx, a.property, tool.scope)
		if err != nil {
			return nil, err
		}
		if on {
			tools = append(tools, tool.function)
		}
	}
	return tools, nil
}

func (a *agentTurn) callTool(ctx context.Context, tools []openai.Function, call openai.Item) (output, finalText string, err error) {
	if !slices.ContainsFunc(tools, func(tool openai.Function) bool { return tool.Name == call.Name }) {
		a.turn.Outcome = new(models.AIOutcomeFailed)
		finalText, err := a.escalate(ctx, "The assistant could not answer with the tools available in this chat.")
		return "", finalText, err
	}
	tool := models.AITool(call.Name)
	if tool == models.AIToolHandOver {
		text, err := a.handoverTool(ctx, call.Arguments)
		return "", text, err
	}
	run := ToolRunInput{Tool: tool}
	value, err := a.toolValue(ctx, tool, call.Arguments)
	run.Succeeded = err == nil
	run.SentQuote = err == nil && tool == models.AIToolSendQuoteLink
	a.turn.Tools = append(a.turn.Tools, run)
	if errors.Is(err, ErrThreadClosed) {
		return "", "", err
	}
	if err != nil {
		text, handoverErr := a.escalate(ctx, "The assistant could not complete this request ("+tool.Label()+").")
		var refusal toolRefusal
		if errors.As(err, &refusal) {
			text = string(refusal) + " " + text
		}
		return "", text, handoverErr
	}
	raw, err := json.Marshal(value)
	return string(raw), "", err
}

func (a *agentTurn) handoverTool(ctx context.Context, arguments string) (string, error) {
	var args struct {
		Summary    string `json:"summary"`
		GuestReply string `json:"guest_reply"`
	}
	_ = json.Unmarshal([]byte(arguments), &args)
	text, err := a.escalate(ctx, args.Summary)
	a.turn.Tools = append(a.turn.Tools, ToolRunInput{Tool: models.AIToolHandOver, Succeeded: err == nil})
	if a.thread.Place == models.AIPlaceStaff {
		a.turn.Outcome = new(models.AIOutcomeRefused)
	} else if translated := trimRunes(strings.TrimSpace(args.GuestReply), 2000); err == nil && translated != "" {
		text = translated
	}
	return text, err
}

func (a *agentTurn) escalate(ctx context.Context, summary string) (string, error) {
	if a.evaluating {
		a.thread.Status = models.AIThreadEscalated
		return a.handover, nil
	}
	text, err := db.TransactionValue(ctx, func(ctx context.Context) (string, error) {
		thread, err := lockActiveThread(ctx, a.thread)
		if err != nil {
			return "", err
		}
		return handOverTx(ctx, a.property, &thread, summary)
	})
	if text == "" {
		text = a.handover
	}
	return text, err
}

type toolRefusal string

func (t toolRefusal) Error() string { return string(t) }

func (a *agentTurn) toolValue(ctx context.Context, tool models.AITool, args string) (any, error) {
	switch tool {
	case models.AIToolPropertyFacts:
		return a.propertyFacts(args)
	case models.AIToolCheckUnitsAndPrices:
		return a.checkUnits(ctx, args)
	case models.AIToolSendQuoteLink:
		return a.sendQuoteLink(ctx, args)
	case models.AIToolReadMyStay:
		if strings.TrimSpace(args) != "{}" {
			var supplied map[string]any
			if json.Unmarshal([]byte(args), &supplied) != nil || supplied == nil || len(supplied) != 0 {
				return nil, errToolArguments
			}
		}
		return guestapp.ConciergeStayFacts(ctx, a.property, *a.thread.StayID)
	case models.AIToolMakeGuestRequest:
		return a.makeGuestRequest(ctx, args)
	case models.AIToolDailyNumbers:
		return a.dailyNumbers(ctx)
	case models.AIToolHowTo:
		return howTo(args)
	default:
		return nil, errToolArguments
	}
}

func (a *agentTurn) propertyFacts(raw string) (any, error) {
	var args struct{ Topic string }
	if err := json.Unmarshal([]byte(raw), &args); err != nil {
		return nil, errToolArguments
	}
	switch args.Topic {
	case "guide":
		return a.facts.Guide, nil
	case "unit_types":
		return a.facts.UnitTypes, nil
	case "amenities":
		return a.facts.Amenities, nil
	case "nearby":
		return a.facts.Nearby, nil
	default:
		return nil, errToolArguments
	}
}
