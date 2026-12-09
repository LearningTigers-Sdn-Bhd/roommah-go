package core

import (
	"context"
	"errors"
	"slices"

	"go.laravel.com/crypt"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/model"

	"app/events"
	"app/models"
)

type WebhookEndpointInput struct {
	Name     string
	URL      string
	IsActive bool
	Events   []models.WebhookEvent
}

func WebhookEndpointQuery(propertyID int64) *model.Builder[models.WebhookEndpoint] {
	return model.Query[models.WebhookEndpoint]().WhereEq("property_id", propertyID)
}

func WebhookDeliveryQuery(propertyID int64) *model.Builder[models.WebhookDelivery] {
	return model.Query[models.WebhookDelivery]().WhereEq("property_id", propertyID)
}

func SaveWebhookEndpoint(ctx context.Context, propertyID, id int64, input WebhookEndpointInput) (string, error) {
	var secret string
	err := db.Transaction(ctx, func(ctx context.Context) error {
		endpoint := models.WebhookEndpoint{PropertyID: propertyID}
		if id != 0 {
			var err error
			endpoint, err = WebhookEndpointQuery(propertyID).WhereEq("id", id).LockForUpdate().First(ctx)
			if err != nil {
				return err
			}
		}
		if endpoint.URL != input.URL || endpoint.IsActive != input.IsActive {
			endpoint.FailingSince, endpoint.DisabledAt, endpoint.DisabledReason = nil, nil, nil
		}
		endpoint.Name, endpoint.URL, endpoint.IsActive = input.Name, input.URL, input.IsActive
		if id == 0 {
			secret = "whsec_" + RandomHexToken(32)
			endpoint.Secret = crypt.NewEncrypted(secret)
			if err := model.Create(ctx, &endpoint); err != nil {
				return err
			}
		} else if err := model.Save(ctx, &endpoint); err != nil {
			return err
		}
		return replaceWebhookSubscriptions(ctx, endpoint.ID, input.Events)
	})
	return secret, err
}

func replaceWebhookSubscriptions(ctx context.Context, endpointID int64, kinds []models.WebhookEvent) error {
	subscriptions := db.Table("webhook_endpoint_events").WhereEq("webhook_endpoint_id", endpointID)
	if _, err := subscriptions.Delete(ctx); err != nil {
		return err
	}
	rows := make([]db.Values, 0, len(kinds))
	seen := make(map[models.WebhookEvent]bool, len(kinds))
	for _, kind := range kinds {
		if !seen[kind] {
			rows = append(rows, db.Values{"webhook_endpoint_id": endpointID, "event": kind})
			seen[kind] = true
		}
	}
	return db.Table("webhook_endpoint_events").Insert(ctx, rows...)
}

func RotateWebhookSecret(ctx context.Context, propertyID, endpointID int64) (string, error) {
	secret := "whsec_" + RandomHexToken(32)
	err := db.Transaction(ctx, func(ctx context.Context) error {
		endpoint, err := WebhookEndpointQuery(propertyID).WhereEq("id", endpointID).LockForUpdate().First(ctx)
		if err != nil {
			return err
		}
		return model.Update(ctx, &endpoint, db.Values{"secret": secret})
	})
	return secret, err
}

var ErrWebhookRetryUnavailable = errors.New("retry is available for failed or refused deliveries to active endpoints at the original URL")

func RetryWebhookDelivery(ctx context.Context, propertyID, id int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		delivery, err := WebhookDeliveryQuery(propertyID).WhereEq("id", id).LockForUpdate().First(ctx)
		if err != nil {
			return err
		}
		endpoint, err := WebhookEndpointQuery(propertyID).WhereEq("id", delivery.WebhookEndpointID).First(ctx)
		if err != nil {
			return err
		}
		if !endpoint.IsActive || delivery.Destination != endpoint.URL || !delivery.Status.CanRetry() {
			return ErrWebhookRetryUnavailable
		}
		delivery.Status = models.WebhookPending
		delivery.SeriesAttempts = len(webhookBackoff)
		delivery.NextAttemptAt = new(date.Now(ctx))
		if err := model.Save(ctx, &delivery); err != nil {
			return err
		}
		return event.Dispatch(ctx, events.WebhookDeliveryReady{PropertyID: propertyID, DeliveryID: delivery.ID})
	})
}

func ValidWebhookSubscriptions(kinds []models.WebhookEvent) bool {
	return len(kinds) > 0 && len(kinds) <= len(models.WebhookEventOptions()) &&
		!slices.ContainsFunc(kinds, func(kind models.WebhookEvent) bool { return !kind.Valid() })
}
