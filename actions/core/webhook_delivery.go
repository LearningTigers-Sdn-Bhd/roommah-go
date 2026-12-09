package core

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/integrations/outgoingwebhooks"
	"app/models"
	"app/services"
)

var webhookBackoff = [...]time.Duration{time.Minute, 5 * time.Minute, 30 * time.Minute, 2 * time.Hour}

func AttemptWebhook(ctx context.Context, propertyID, deliveryID int64) (time.Duration, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (time.Duration, error) {
		delivery, err := WebhookDeliveryQuery(propertyID).WhereEq("id", deliveryID).LockForUpdate().First(ctx)
		if db.IsNotFound(err) {
			return 0, nil
		}
		if err != nil {
			return 0, err
		}
		now := date.Now(ctx)
		if (delivery.Status != models.WebhookPending && delivery.Status != models.WebhookRetrying) ||
			delivery.NextAttemptAt == nil || delivery.NextAttemptAt.After(now) {
			return 0, nil
		}
		endpoint, err := WebhookEndpointQuery(propertyID).WhereEq("id", delivery.WebhookEndpointID).First(ctx)
		if err != nil {
			return 0, err
		}
		if endpoint.URL != delivery.Destination {
			return 0, skipWebhook(ctx, &delivery, "The endpoint URL changed.")
		}
		if !endpoint.IsActive && !delivery.IsTest {
			return 0, skipWebhook(ctx, &delivery, "The endpoint was off.")
		}

		started := time.Now()
		status, sendErr := postWebhook(ctx, endpoint, delivery, now)
		return finishWebhookAttempt(ctx, &delivery, endpoint, time.Since(started), status, sendErr)
	})
}

func skipWebhook(ctx context.Context, delivery *models.WebhookDelivery, reason string) error {
	return model.Update(ctx, delivery, db.Values{"status": models.WebhookFailed, "error": reason, "next_attempt_at": nil})
}

func postWebhook(ctx context.Context, endpoint models.WebhookEndpoint, delivery models.WebhookDelivery, now time.Time) (int, error) {
	body := delivery.Body.Value
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint.URL, strings.NewReader(body))
	if err != nil {
		return 0, outgoingwebhooks.ErrUnsafeDestination
	}
	timestamp := strconv.FormatInt(now.Unix(), 10)
	signer := hmac.New(sha256.New, []byte(endpoint.Secret.Value))
	_, _ = signer.Write([]byte(timestamp + "." + body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "Roommah-Webhooks/1")
	req.Header.Set("X-Roommah-Event", string(delivery.Event))
	req.Header.Set("X-Roommah-Delivery", delivery.EventID)
	req.Header.Set("X-Roommah-Timestamp", timestamp)
	req.Header.Set("X-Roommah-Signature", "sha256="+hex.EncodeToString(signer.Sum(nil)))
	return services.From(ctx).SendOutgoingWebhook(req)
}

func finishWebhookAttempt(ctx context.Context, delivery *models.WebhookDelivery, endpoint models.WebhookEndpoint, elapsed time.Duration, status int, sendErr error) (time.Duration, error) {
	now := date.Now(ctx)
	nextStatus, reason := webhookOutcome(delivery.SeriesAttempts, status, sendErr)
	attempt := models.WebhookDeliveryAttempt{
		WebhookDeliveryID: delivery.ID, Attempt: delivery.Attempts + 1, AttemptedAt: now, DurationMS: elapsed.Milliseconds(),
	}
	if status != 0 {
		attempt.ResponseStatus = &status
	}
	if reason != "" {
		attempt.Error = &reason
	}
	if err := model.Create(ctx, &attempt); err != nil {
		return 0, err
	}

	var delay time.Duration
	var nextAttemptAt, deliveredAt *time.Time
	switch nextStatus {
	case models.WebhookRetrying:
		delay = webhookBackoff[delivery.SeriesAttempts]
		nextAttemptAt = new(now.Add(delay).Truncate(time.Second))
	case models.WebhookDelivered:
		deliveredAt = &now
	}
	updates := db.Values{
		"status": nextStatus, "attempts": attempt.Attempt, "series_attempts": delivery.SeriesAttempts + 1,
		"response_status": attempt.ResponseStatus, "error": attempt.Error,
		"next_attempt_at": nextAttemptAt, "delivered_at": deliveredAt,
	}
	if err := model.Update(ctx, delivery, updates); err != nil {
		return 0, err
	}
	return delay, updateWebhookHealth(ctx, endpoint, nextStatus == models.WebhookDelivered, now, reason)
}

func webhookOutcome(previousAttempts, status int, sendErr error) (models.WebhookDeliveryStatus, string) {
	switch {
	case sendErr == nil && status >= 200 && status < 300:
		return models.WebhookDelivered, ""
	case errors.Is(sendErr, outgoingwebhooks.ErrUnsafeDestination):
		return models.WebhookRefused, "The destination is not public."
	}

	reason := "The endpoint did not respond."
	if status != 0 {
		reason = fmt.Sprintf("HTTP %d", status)
	}
	if status >= 300 && status < 500 && status != 408 && status != 429 {
		return models.WebhookRefused, reason
	}
	if previousAttempts >= len(webhookBackoff) {
		return models.WebhookFailed, reason
	}
	return models.WebhookRetrying, reason
}
