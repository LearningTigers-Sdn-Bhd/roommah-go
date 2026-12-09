package core

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"go.laravel.com/crypt"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/model"
	"go.laravel.com/str"

	"app/events"
	"app/models"
)

type webhookEnvelope struct {
	ID         string              `json:"id"`
	Event      models.WebhookEvent `json:"event"`
	Version    int                 `json:"version"`
	OccurredAt time.Time           `json:"occurred_at"`
	Test       bool                `json:"test"`
	Property   map[string]string   `json:"property"`
	Data       any                 `json:"data"`
}

func RecordWebhook(ctx context.Context, propertyID int64, kind models.WebhookEvent, data any) error {
	return SnapshotWebhook(ctx, propertyID, kind, func(context.Context) (any, error) { return data, nil })
}

func SnapshotWebhook(ctx context.Context, propertyID int64, kind models.WebhookEvent, snapshot func(context.Context) (any, error)) error {
	return SnapshotWebhookForSubject(ctx, propertyID, kind, snapshot, nil)
}

func SnapshotWebhookForSubject(ctx context.Context, propertyID int64, kind models.WebhookEvent, snapshot func(context.Context) (any, error), subject func() string) error {
	endpoints, err := db.Select[models.WebhookEndpoint](ctx, `
		select e.id, e.url from webhook_endpoints e
		join webhook_endpoint_events s on s.webhook_endpoint_id = e.id
		where e.property_id = ? and e.is_active and s.event = ?
		order by e.id
	`, propertyID, kind)
	if err != nil || len(endpoints) == 0 {
		return err
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		data, err := snapshot(ctx)
		if err != nil || data == nil {
			return err
		}
		var sourceKey *string
		if subject != nil {
			if key := subject(); key != "" {
				txID, err := db.SelectOne[string](ctx, "select pg_current_xact_id()::text")
				if err != nil {
					return err
				}
				sourceKey = new(txID + ":" + key)
			}
		}
		return createWebhookDeliveries(ctx, propertyID, kind, false, data, endpoints, sourceKey)
	})
}

func SendTestWebhook(ctx context.Context, propertyID, endpointID int64, kind models.WebhookEvent) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		endpoint, err := WebhookEndpointQuery(propertyID).WhereEq("id", endpointID).LockForUpdate().First(ctx)
		if err != nil {
			return err
		}
		subscribed, err := db.Table("webhook_endpoint_events").WhereEq("webhook_endpoint_id", endpoint.ID).WhereEq("event", kind).Exists(ctx)
		if err != nil {
			return err
		}
		if !subscribed {
			return ErrWebhookEventNotSubscribed
		}
		return createWebhookDeliveries(ctx, propertyID, kind, true, webhookSample(kind), []models.WebhookEndpoint{endpoint}, nil)
	})
}

var ErrWebhookEventNotSubscribed = errors.New("select an event subscribed to by this endpoint")

func createWebhookDeliveries(ctx context.Context, propertyID int64, kind models.WebhookEvent, isTest bool, data any, endpoints []models.WebhookEndpoint, sourceKey *string) error {
	prop, err := model.Find[models.Property](ctx, propertyID)
	if err != nil {
		return err
	}
	now := date.Now(ctx)
	eventID := "evt_" + str.UUID7()
	if sourceKey != nil {
		prior, err := db.SelectOne[string](ctx, `
			select event_id from webhook_deliveries where property_id = ? and event = ? and source_key = ? limit 1
		`, propertyID, kind, *sourceKey)
		if err != nil && !db.IsNotFound(err) {
			return err
		}
		if prior != "" {
			eventID = prior
		}
	}
	location := PropertyLocation(ctx, propertyID)
	envelope := webhookEnvelope{
		ID: eventID, Event: kind, Version: 1, OccurredAt: now.In(location), Test: isTest,
		Property: map[string]string{"code": prop.Code, "name": prop.Name, "timezone": location.String()},
		Data:     data,
	}
	body, err := json.Marshal(envelope)
	if err != nil {
		return fmt.Errorf("encode webhook: %w", err)
	}

	for _, endpoint := range endpoints {
		if sourceKey != nil {
			previous, err := WebhookDeliveryQuery(propertyID).WhereEq("webhook_endpoint_id", endpoint.ID).WhereEq("event_id", eventID).First(ctx)
			if err == nil {
				// Several stays may change in a single booking operation. Keep the final snapshot before commit.
				if err := model.Update(ctx, &previous, db.Values{"body": string(body)}); err != nil {
					return err
				}
				continue
			}
			if !db.IsNotFound(err) {
				return err
			}
		}
		delivery := models.WebhookDelivery{
			PropertyID: propertyID, WebhookEndpointID: endpoint.ID, Destination: endpoint.URL, Event: kind,
			EventID: envelope.ID, SourceKey: sourceKey, IsTest: isTest, Status: models.WebhookPending, Body: crypt.NewEncrypted(string(body)), NextAttemptAt: &now,
		}
		if err := model.Create(ctx, &delivery); err != nil {
			return err
		}
		if err := event.Dispatch(ctx, events.WebhookDeliveryReady{PropertyID: propertyID, DeliveryID: delivery.ID}); err != nil {
			return err
		}
	}
	return nil
}

func HasWebhookSubscribers(ctx context.Context, propertyID int64, kind models.WebhookEvent) (bool, error) {
	return db.Table("webhook_endpoints").WhereEq("property_id", propertyID).WhereEq("is_active", true).
		WhereIn("id", db.Table("webhook_endpoint_events").Select("webhook_endpoint_id").WhereEq("event", kind)).Exists(ctx)
}
