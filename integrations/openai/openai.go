package openai

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"go.laravel.com/httpclient"
)

const (
	DefaultBaseURL = "https://api.openai.com/v1"
	DefaultModel   = "gpt-6-luna"
)

var (
	ErrKeyRefused          = errors.New("OpenAI refused the API key")
	ErrProviderUnavailable = errors.New("OpenAI could not be reached")
)

func IsKeyRefused(err error) bool {
	return errors.Is(err, ErrKeyRefused)
}

type HTTPGateway struct {
	model string
}

func NewHTTPGateway(model string) *HTTPGateway {
	name := strings.TrimSpace(model)
	if name == "" {
		name = DefaultModel
	}
	return &HTTPGateway{model: name}
}

type keyCheckRequest struct {
	Model           string `json:"model"`
	Instructions    string `json:"instructions"`
	Input           string `json:"input"`
	MaxOutputTokens int    `json:"max_output_tokens"`
	Store           bool   `json:"store"`
}

type apiErrorBody struct {
	Error struct {
		Type string `json:"type"`
		Code string `json:"code"`
	} `json:"error"`
}

func (g *HTTPGateway) CheckKey(ctx context.Context, apiKey string) error {
	payload := keyCheckRequest{
		Model:           g.model,
		Instructions:    "Reply with the word OK.",
		Input:           "OK",
		MaxOutputTokens: 16,
		Store:           false,
	}

	res, err := httpclient.Timeout(15*time.Second).
		CheckRedirect(func(_ *http.Request, _ []*http.Request) error {
			return http.ErrUseLastResponse
		}).
		AcceptJSON().
		Token(apiKey).
		JSON(payload).
		Post(ctx, DefaultBaseURL+"/responses")
	if err != nil {
		return ErrProviderUnavailable
	}
	if res.Successful() {
		return nil
	}
	if refusedResponse(res) {
		return fmt.Errorf("%w: HTTP %d", ErrKeyRefused, res.Status)
	}
	return fmt.Errorf("%w: HTTP %d", ErrProviderUnavailable, res.Status)
}

func refusedResponse(res *httpclient.Response) bool {
	if res.Status == http.StatusUnauthorized || res.Status == http.StatusPaymentRequired {
		return true
	}
	if res.Status != http.StatusTooManyRequests {
		return false
	}
	body, err := res.JSON[apiErrorBody]()
	if err != nil {
		return false
	}
	return body.Error.Type == "insufficient_quota" || body.Error.Code == "insufficient_quota"
}
