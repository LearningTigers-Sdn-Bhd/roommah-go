package openai

import (
	"context"
	"encoding/json"
)

type Function struct {
	Type        string          `json:"type"`
	Name        string          `json:"name"`
	Description string          `json:"description"`
	Parameters  json.RawMessage `json:"parameters"`
	Strict      bool            `json:"strict"`
}

type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type FunctionOutput struct {
	Type   string `json:"type"`
	CallID string `json:"call_id"`
	Output string `json:"output"`
}

type Item struct {
	Type      string `json:"type"`
	CallID    string `json:"call_id"`
	Name      string `json:"name"`
	Arguments string `json:"arguments"`
	Content   []struct {
		Type    string `json:"type"`
		Text    string `json:"text"`
		Refusal string `json:"refusal"`
	} `json:"content"`
}

type Response struct {
	Status string            `json:"status"`
	Output []json.RawMessage `json:"output"`
	Usage  struct {
		InputTokens        int `json:"input_tokens"`
		OutputTokens       int `json:"output_tokens"`
		InputTokensDetails struct {
			CachedTokens int `json:"cached_tokens"`
		} `json:"input_tokens_details"`
	} `json:"usage"`
}

func (g *HTTPGateway) Respond(ctx context.Context, key, instructions string, input []any, tools []Function) (Response, error) {
	return g.respond(ctx, key, instructions, input, tools, nil)
}

func (g *HTTPGateway) RespondJSON(ctx context.Context, key, instructions, text, schema string) (Response, error) {
	format := map[string]any{
		"type": "json_schema", "name": "evaluation", "strict": true, "schema": json.RawMessage(schema),
	}
	return g.respond(ctx, key, instructions, []any{Message{Role: "user", Content: text}}, nil, map[string]any{"format": format})
}

func (g *HTTPGateway) respond(ctx context.Context, key, instructions string, input []any, tools []Function, text map[string]any) (Response, error) {
	payload := struct {
		Model             string         `json:"model"`
		Instructions      string         `json:"instructions"`
		Input             []any          `json:"input"`
		Tools             []Function     `json:"tools,omitempty"`
		ParallelToolCalls bool           `json:"parallel_tool_calls"`
		Text              map[string]any `json:"text,omitempty"`
		Store             bool           `json:"store"`
		Include           []string       `json:"include"`
		MaxOutputTokens   int            `json:"max_output_tokens"`
	}{
		Model: g.model, Instructions: instructions, Input: input, Tools: tools, Text: text,
		Include: []string{"reasoning.encrypted_content"}, MaxOutputTokens: 2000,
	}
	res, err := postResponse(ctx, key, payload)
	if err != nil {
		return Response{}, err
	}
	reply, err := res.JSON[Response]()
	if err != nil {
		return Response{}, ErrProviderUnavailable
	}
	return reply, nil
}
