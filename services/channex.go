package services

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/httpclient"
)

type HTTPChannexGateway struct {
	client *httpclient.Client
	ready  bool
}

func NewHTTPChannexGateway(baseURL, apiKey string) *HTTPChannexGateway {
	base := strings.TrimRight(strings.TrimSpace(baseURL), "/")
	if base == "" {
		base = "https://staging.channex.io/api/v1"
	}
	key := strings.TrimSpace(apiKey)
	if key == "" {
		return &HTTPChannexGateway{ready: false}
	}
	c := httpclient.BaseURL(base).
		Header("user-api-key", key).
		AcceptJSON().
		Timeout(15 * time.Second)
	return &HTTPChannexGateway{client: c, ready: true}
}

func (g *HTTPChannexGateway) CreateProperty(ctx context.Context, input ChannexPropertyInput) (string, error) {
	return g.createResource(ctx, "/properties", map[string]any{"property": input})
}

func (g *HTTPChannexGateway) UpdateProperty(ctx context.Context, externalID string, input ChannexPropertyInput) error {
	return g.updateResource(ctx, "/properties/{id}", externalID, map[string]any{"property": input})
}

func (g *HTTPChannexGateway) CreateRoomType(ctx context.Context, input ChannexRoomTypeInput) (string, error) {
	return g.createResource(ctx, "/room_types", map[string]any{"room_type": input})
}

func (g *HTTPChannexGateway) UpdateRoomType(ctx context.Context, externalID string, input ChannexRoomTypeInput) error {
	return g.updateResource(ctx, "/room_types/{id}", externalID, map[string]any{"room_type": input})
}

func (g *HTTPChannexGateway) CreateRatePlan(ctx context.Context, input ChannexRatePlanInput) (string, error) {
	return g.createResource(ctx, "/rate_plans", map[string]any{"rate_plan": input})
}

func (g *HTTPChannexGateway) UpdateRatePlan(ctx context.Context, externalID string, input ChannexRatePlanInput) error {
	return g.updateResource(ctx, "/rate_plans/{id}", externalID, map[string]any{"rate_plan": input})
}

func (g *HTTPChannexGateway) TestConnection(ctx context.Context, channexCode string, settings map[string]any) error {
	if !g.ready {
		return ErrChannexNotConfigured
	}
	res, err := g.client.JSON(map[string]any{
		"channel": channexCode, "settings": settings,
	}).Post(ctx, "/channels/test_connection")
	return checkChannexResponse(res, err)
}

func (g *HTTPChannexGateway) CreateChannel(ctx context.Context, input ChannexChannelInput) (string, error) {
	return g.createResource(ctx, "/channels", map[string]any{"channel": input})
}

func (g *HTTPChannexGateway) UpdateChannel(ctx context.Context, externalChannelID string, input ChannexChannelInput) error {
	return g.updateResource(ctx, "/channels/{id}", externalChannelID, map[string]any{"channel": input})
}

func (g *HTTPChannexGateway) ActivateChannel(ctx context.Context, externalChannelID string) error {
	if !g.ready {
		return ErrChannexNotConfigured
	}
	res, err := g.client.URLParameters("id", strings.TrimSpace(externalChannelID)).Post(ctx, "/channels/{id}/activate")
	return checkChannexResponse(res, err)
}

func (g *HTTPChannexGateway) DeactivateChannel(ctx context.Context, externalChannelID string) error {
	if !g.ready {
		return ErrChannexNotConfigured
	}
	res, err := g.client.URLParameters("id", strings.TrimSpace(externalChannelID)).Post(ctx, "/channels/{id}/deactivate")
	return checkChannexResponse(res, err)
}

func (g *HTTPChannexGateway) PushAvailability(ctx context.Context, values []ChannexAvailabilityValue) (ChannexPushResult, error) {
	return g.pushARI(ctx, "/availability", values)
}

func (g *HTTPChannexGateway) PushRestrictions(ctx context.Context, values []ChannexRestrictionValue) (ChannexPushResult, error) {
	return g.pushARI(ctx, "/restrictions", values)
}

func (g *HTTPChannexGateway) FetchBookingRevisions(ctx context.Context, externalPropertyID string) ([]ChannexFeedRevision, error) {
	if !g.ready {
		return nil, ErrChannexNotConfigured
	}
	res, err := g.client.
		QueryParam("filter[property_id]", strings.TrimSpace(externalPropertyID)).
		QueryParam("order[inserted_at]", "asc").
		Get(ctx, "/booking_revisions/feed")
	if err := checkChannexResponse(res, err); err != nil {
		return nil, err
	}

	var envelope struct {
		Data []json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(res.Body, &envelope); err != nil {
		return nil, fmt.Errorf("decode channex revisions feed: %w", err)
	}
	out := make([]ChannexFeedRevision, 0, len(envelope.Data))
	for _, raw := range envelope.Data {
		var item ChannexFeedRevision
		if err := json.Unmarshal(raw, &item); err != nil {
			return nil, fmt.Errorf("decode channex revision item: %w", err)
		}
		item.RawJSON = string(raw)
		out = append(out, item)
	}
	return out, nil
}

func (g *HTTPChannexGateway) AcknowledgeRevision(ctx context.Context, revisionID string) error {
	if !g.ready {
		return ErrChannexNotConfigured
	}
	res, err := g.client.URLParameters("id", strings.TrimSpace(revisionID)).Post(ctx, "/booking_revisions/{id}/ack")
	return checkChannexResponse(res, err)
}

func (g *HTTPChannexGateway) createResource(ctx context.Context, path string, body map[string]any) (string, error) {
	if !g.ready {
		return "", ErrChannexNotConfigured
	}
	res, err := g.client.JSON(body).Post(ctx, path)
	if err := checkChannexResponse(res, err); err != nil {
		return "", err
	}
	var env struct {
		Data struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	if err := json.Unmarshal(res.Body, &env); err != nil {
		return "", fmt.Errorf("decode channex create response: %w", err)
	}
	if strings.TrimSpace(env.Data.ID) == "" {
		return "", errors.New("channex returned an empty resource id")
	}
	return env.Data.ID, nil
}

func (g *HTTPChannexGateway) updateResource(ctx context.Context, path, id string, body map[string]any) error {
	if !g.ready {
		return ErrChannexNotConfigured
	}
	res, err := g.client.URLParameters("id", strings.TrimSpace(id)).JSON(body).Put(ctx, path)
	return checkChannexResponse(res, err)
}

func (g *HTTPChannexGateway) pushARI(ctx context.Context, path string, values any) (ChannexPushResult, error) {
	if !g.ready {
		return ChannexPushResult{}, ErrChannexNotConfigured
	}
	res, err := g.client.JSON(map[string]any{"values": values}).Post(ctx, path)
	if err := checkChannexResponse(res, err); err != nil {
		return ChannexPushResult{}, err
	}
	var env struct {
		Meta struct {
			Message  string `json:"message"`
			TaskID   string `json:"task_id"`
			Warnings []any  `json:"warnings"`
		} `json:"meta"`
		Data struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	_ = json.Unmarshal(res.Body, &env)
	taskID := strings.TrimSpace(env.Meta.TaskID)
	if taskID == "" {
		taskID = strings.TrimSpace(env.Data.ID)
	}
	warnings := make([]string, 0, len(env.Meta.Warnings))
	for _, w := range env.Meta.Warnings {
		b, _ := json.Marshal(w)
		warnings = append(warnings, string(b))
	}
	return ChannexPushResult{TaskID: taskID, Warnings: warnings}, nil
}

func checkChannexResponse(res *httpclient.Response, err error) error {
	if err != nil {
		return &ChannexHTTPError{StatusCode: 0, RetryAfter: 60 * time.Second, Message: err.Error()}
	}
	if res.Successful() {
		return nil
	}
	var retryAfter time.Duration
	if ra := strings.TrimSpace(res.Header.Get("Retry-After")); ra != "" {
		if secs, parseErr := strconv.Atoi(ra); parseErr == nil && secs > 0 {
			retryAfter = time.Duration(secs) * time.Second
		}
	}
	msg := strings.TrimSpace(res.Text())
	if len(msg) > 400 {
		msg = msg[:400]
	}
	return &ChannexHTTPError{StatusCode: res.Status, RetryAfter: retryAfter, Message: msg}
}
