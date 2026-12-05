package channex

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

type HTTPGateway struct {
	client *httpclient.Client
	ready  bool
}

func NewHTTPGateway(baseURL, apiKey string) *HTTPGateway {
	base := strings.TrimRight(strings.TrimSpace(baseURL), "/")
	if base == "" {
		base = "https://staging.channex.io/api/v1"
	}
	key := strings.TrimSpace(apiKey)
	if key == "" {
		return &HTTPGateway{ready: false}
	}
	c := httpclient.BaseURL(base).
		Header("user-api-key", key).
		AcceptJSON().
		Timeout(15 * time.Second)
	return &HTTPGateway{client: c, ready: true}
}

func (g *HTTPGateway) CreateProperty(ctx context.Context, input PropertyInput) (string, error) {
	return g.createResource(ctx, "/properties", map[string]any{"property": input})
}

func (g *HTTPGateway) UpdateProperty(ctx context.Context, externalID string, input PropertyInput) error {
	return g.updateResource(ctx, "/properties/{id}", externalID, map[string]any{"property": input})
}

func (g *HTTPGateway) CreateRoomType(ctx context.Context, input RoomTypeInput) (string, error) {
	return g.createResource(ctx, "/room_types", map[string]any{"room_type": input})
}

func (g *HTTPGateway) UpdateRoomType(ctx context.Context, externalID string, input RoomTypeInput) error {
	return g.updateResource(ctx, "/room_types/{id}", externalID, map[string]any{"room_type": input})
}

func (g *HTTPGateway) CreateRatePlan(ctx context.Context, input RatePlanInput) (string, error) {
	return g.createResource(ctx, "/rate_plans", map[string]any{"rate_plan": input})
}

func (g *HTTPGateway) UpdateRatePlan(ctx context.Context, externalID string, input RatePlanInput) error {
	return g.updateResource(ctx, "/rate_plans/{id}", externalID, map[string]any{"rate_plan": input})
}

func (g *HTTPGateway) TestConnection(ctx context.Context, channexCode string, settings map[string]any) error {
	if !g.ready {
		return ErrNotConfigured
	}
	res, err := g.client.JSON(map[string]any{
		"channel": channexCode, "settings": settings,
	}).Post(ctx, "/channels/test_connection")
	return checkChannexResponse(res, err)
}

func (g *HTTPGateway) CreateChannel(ctx context.Context, input ChannelInput) (string, error) {
	return g.createResource(ctx, "/channels", map[string]any{"channel": input})
}

func (g *HTTPGateway) UpdateChannel(ctx context.Context, externalChannelID string, input ChannelInput) error {
	return g.updateResource(ctx, "/channels/{id}", externalChannelID, map[string]any{"channel": input})
}

func (g *HTTPGateway) ActivateChannel(ctx context.Context, externalChannelID string) error {
	if !g.ready {
		return ErrNotConfigured
	}
	res, err := g.client.URLParameters("id", strings.TrimSpace(externalChannelID)).Post(ctx, "/channels/{id}/activate")
	return checkChannexResponse(res, err)
}

func (g *HTTPGateway) DeactivateChannel(ctx context.Context, externalChannelID string) error {
	if !g.ready {
		return ErrNotConfigured
	}
	res, err := g.client.URLParameters("id", strings.TrimSpace(externalChannelID)).Post(ctx, "/channels/{id}/deactivate")
	return checkChannexResponse(res, err)
}

func (g *HTTPGateway) PushAvailability(ctx context.Context, values []AvailabilityValue) (PushResult, error) {
	return g.pushARI(ctx, "/availability", values)
}

func (g *HTTPGateway) PushRestrictions(ctx context.Context, values []RestrictionValue) (PushResult, error) {
	return g.pushARI(ctx, "/restrictions", values)
}

func (g *HTTPGateway) FetchBookingRevisions(ctx context.Context, externalPropertyID string) ([]FeedRevision, error) {
	if !g.ready {
		return nil, ErrNotConfigured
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
	out := make([]FeedRevision, 0, len(envelope.Data))
	for _, raw := range envelope.Data {
		var item FeedRevision
		if err := json.Unmarshal(raw, &item); err != nil {
			return nil, fmt.Errorf("decode channex revision item: %w", err)
		}
		item.RawJSON = string(raw)
		out = append(out, item)
	}
	return out, nil
}

func (g *HTTPGateway) AcknowledgeRevision(ctx context.Context, revisionID string) error {
	if !g.ready {
		return ErrNotConfigured
	}
	res, err := g.client.URLParameters("id", strings.TrimSpace(revisionID)).Post(ctx, "/booking_revisions/{id}/ack")
	return checkChannexResponse(res, err)
}

func (g *HTTPGateway) createResource(ctx context.Context, path string, body map[string]any) (string, error) {
	if !g.ready {
		return "", ErrNotConfigured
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

func (g *HTTPGateway) updateResource(ctx context.Context, path, id string, body map[string]any) error {
	if !g.ready {
		return ErrNotConfigured
	}
	res, err := g.client.URLParameters("id", strings.TrimSpace(id)).JSON(body).Put(ctx, path)
	return checkChannexResponse(res, err)
}

func (g *HTTPGateway) pushARI(ctx context.Context, path string, values any) (PushResult, error) {
	if !g.ready {
		return PushResult{}, ErrNotConfigured
	}
	res, err := g.client.JSON(map[string]any{"values": values}).Post(ctx, path)
	if err := checkChannexResponse(res, err); err != nil {
		return PushResult{}, err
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
	return PushResult{TaskID: taskID, Warnings: warnings}, nil
}

func checkChannexResponse(res *httpclient.Response, err error) error {
	if err != nil {
		return &HTTPError{StatusCode: 0, RetryAfter: 60 * time.Second, Message: err.Error()}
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
	return &HTTPError{StatusCode: res.Status, RetryAfter: retryAfter, Message: msg}
}
