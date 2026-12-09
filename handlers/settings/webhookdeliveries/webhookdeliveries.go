package webhookdeliveries

import (
	"encoding/json"
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions/core"
	"app/guards"
	"app/handlers/settings/webhookendpoints"
	"app/models"
)

type filters struct {
	Endpoint int64                        `query:"endpoint"`
	Event    models.WebhookEvent          `query:"event"`
	Status   models.WebhookDeliveryStatus `query:"status"`
}

func Index(r *web.Request) *web.Response {
	propertyID := guards.CurrentProperty(r).ID
	filter, err := r.Query[filters]()
	if err != nil {
		return web.Fail(err)
	}
	query := core.WebhookDeliveryQuery(propertyID).OrderByDesc("id")
	if filter.Endpoint > 0 {
		query = query.WhereEq("webhook_endpoint_id", filter.Endpoint)
	}
	if filter.Event.Valid() {
		query = query.WhereEq("event", filter.Event)
	}
	if filter.Status != "" {
		query = query.WhereEq("status", filter.Status)
	}
	deliveries, err := query.Select("id", "webhook_endpoint_id", "event", "event_id", "is_test", "status", "attempts", "response_status", "created_at").
		CursorPaginate[models.WebhookDelivery](r, r.Page(30))
	if err != nil {
		return web.Fail(err)
	}
	endpoints, err := core.WebhookEndpointQuery(propertyID).OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Settings/WebhookDeliveries", inertia.Props{
		"base": webhookendpoints.Path(r), "deliveries": deliveries.WithQueryString(), "endpoints": endpoints,
		"events": models.WebhookEventOptions(), "statuses": deliveryStatuses(),
		"filters": map[string]any{"endpoint": filter.Endpoint, "event": filter.Event, "status": filter.Status},
	}).WithHeader("Cache-Control", "private, no-store")
}

func Show(r *web.Request) *web.Response {
	id, err := r.PathInt("delivery")
	if err != nil {
		return web.Fail(err)
	}
	propertyID := guards.CurrentProperty(r).ID
	delivery, err := core.WebhookDeliveryQuery(propertyID).WhereEq("id", id).First(r)
	if err != nil {
		return web.Fail(err)
	}
	endpoint, err := core.WebhookEndpointQuery(propertyID).WhereEq("id", delivery.WebhookEndpointID).First(r)
	if err != nil {
		return web.Fail(err)
	}
	attempts, err := model.Query[models.WebhookDeliveryAttempt]().WhereEq("webhook_delivery_id", id).OrderByDesc("attempt").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	payload, err := visiblePayload(delivery)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Settings/WebhookDelivery", inertia.Props{
		"base": webhookendpoints.Path(r), "delivery": delivery, "endpoint": endpoint,
		"attempts": attempts, "payload": payload,
		"canRetry": endpoint.IsActive && endpoint.URL == delivery.Destination && delivery.Status.CanRetry(),
		"status":   delivery.Status.Badge(),
	}).WithHeader("Cache-Control", "private, no-store")
}

func visiblePayload(delivery models.WebhookDelivery) (map[string]any, error) {
	var payload map[string]any
	decoder := json.NewDecoder(strings.NewReader(delivery.Body.Value))
	decoder.UseNumber()
	if err := decoder.Decode(&payload); err != nil {
		return nil, err
	}
	if delivery.Event == models.WebhookStayWelcomeReady {
		if data, ok := payload["data"].(map[string]any); ok {
			if stay, ok := data["stay"].(map[string]any); ok {
				delete(stay, "pin")
				delete(stay, "url")
			}
		}
	}
	return payload, nil
}

func deliveryStatuses() []models.Badge {
	return []models.Badge{
		models.WebhookPending.Badge(), models.WebhookRetrying.Badge(), models.WebhookDelivered.Badge(),
		models.WebhookRefused.Badge(), models.WebhookFailed.Badge(),
	}
}
