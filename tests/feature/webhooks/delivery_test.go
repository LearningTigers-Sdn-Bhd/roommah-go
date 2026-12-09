package webhooks_test

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/notificationtest"
	"go.laravel.com/queuetest"

	"app/actions/core"
	"app/commands"
	"app/database/factories"
	"app/integrations/outgoingwebhooks"
	"app/jobs"
	"app/models"
	"app/notifications"
	"app/services"
	"app/tests"
)

func TestWebhookDeliveryFollowsTransactionAndSubscription(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	queued := queuetest.New(client)
	prop := client.Create(factories.Property)
	other := client.Create(factories.Property)
	first := webhookEndpoint(t, client, prop.ID, models.WebhookGuestCreated)
	second := webhookEndpoint(t, client, prop.ID, models.WebhookGuestCreated)
	off := webhookEndpoint(t, client, prop.ID, models.WebhookGuestCreated)
	webhookEndpoint(t, client, prop.ID, models.WebhookGuestUpdated)
	webhookEndpoint(t, client, other.ID, models.WebhookGuestCreated)
	if err := model.Update(ctx, &off, db.Values{"is_active": false}); err != nil {
		t.Fatal(err)
	}
	revert := errors.New("rollback booking")
	err := db.Transaction(ctx, func(ctx context.Context) error {
		if err := core.RecordWebhook(ctx, prop.ID, models.WebhookGuestCreated, map[string]int{"id": 1}); err != nil {
			return err
		}
		queued.AssertNothingPushed()
		return revert
	})
	if !errors.Is(err, revert) {
		t.Fatalf("rollback: %v", err)
	}
	queued.AssertNothingPushed()
	client.AssertDatabaseCount("webhook_deliveries", 0)
	if err := core.RecordWebhook(ctx, prop.ID, models.WebhookGuestCreated, map[string]int{"id": 2}); err != nil {
		t.Fatal(err)
	}
	queued.AssertPushedTimes[jobs.DeliverOutgoingWebhook](2)
	deliveries, err := core.WebhookDeliveryQuery(prop.ID).OrderBy("webhook_endpoint_id").Get(ctx)
	if err != nil || len(deliveries) != 2 {
		t.Fatalf("want two deliveries, got %d: %v", len(deliveries), err)
	}
	if deliveries[0].WebhookEndpointID != first.ID || deliveries[1].WebhookEndpointID != second.ID ||
		deliveries[0].EventID != deliveries[1].EventID || deliveries[0].Body.Value != deliveries[1].Body.Value {
		t.Fatal("each matching endpoint should receive the same frozen event")
	}
}

func TestWebhookRetriesPreserveBodyAndLogEachAttempt(t *testing.T) {
	client := tests.New(t)
	queuetest.New(client)
	client.FreezeSecond()
	prop := client.Create(factories.Property)
	endpoint := webhookEndpoint(t, client, prop.ID, models.WebhookGuestCreated)
	delivery := queueGuestWebhook(t, client, prop.ID)
	delays := []time.Duration{time.Minute, 5 * time.Minute, 30 * time.Minute, 2 * time.Hour}
	var timestamps []string
	services.From(client.Context()).SendOutgoingWebhook = func(req *http.Request) (int, error) {
		body, err := io.ReadAll(req.Body)
		if err != nil {
			t.Fatal(err)
		}
		stamp := req.Header.Get("X-Roommah-Timestamp")
		timestamps = append(timestamps, stamp)
		checkSignature(t, req, body, endpoint.Secret.Value, delivery)
		return http.StatusServiceUnavailable, nil
	}

	job := jobs.DeliverOutgoingWebhook{PropertyID: prop.ID, DeliveryID: delivery.ID}
	for index, delay := range delays {
		client.Attempt(job).AssertReleasedAfter(delay)
		client.AssertDatabaseHas("webhook_deliveries", db.Values{
			"id": delivery.ID, "status": models.WebhookRetrying, "attempts": index + 1,
			"next_attempt_at": date.Now(client.Context()).Add(delay),
		})
		client.Attempt(job).AssertSucceeded()
		client.Travel(delay)
	}
	client.Attempt(job).AssertSucceeded()
	client.AssertDatabaseHas("webhook_deliveries", db.Values{
		"id": delivery.ID, "status": models.WebhookFailed, "attempts": 5, "next_attempt_at": nil,
	})
	client.AssertDatabaseCount("webhook_delivery_attempts", 5)
	if len(timestamps) != 5 || !slices.IsSorted(timestamps) || timestamps[0] == timestamps[4] {
		t.Fatalf("unexpected attempt timestamps: %v", timestamps)
	}
}

func checkSignature(t *testing.T, req *http.Request, body []byte, secret string, delivery models.WebhookDelivery) {
	t.Helper()
	timestamp := req.Header.Get("X-Roommah-Timestamp")
	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = mac.Write([]byte(timestamp + "."))
	_, _ = mac.Write(body)
	if string(body) != delivery.Body.Value || req.Method != http.MethodPost ||
		req.Header.Get("X-Roommah-Event") != string(delivery.Event) ||
		req.Header.Get("X-Roommah-Delivery") != delivery.EventID ||
		req.Header.Get("X-Roommah-Signature") != "sha256="+hex.EncodeToString(mac.Sum(nil)) ||
		req.Header.Get("Content-Type") != "application/json" {
		t.Fatal("outgoing request does not match the signed snapshot")
	}
}

func TestWebhookClassifiesResponses(t *testing.T) {
	cases := []struct {
		name     string
		code     int
		err      error
		expected models.WebhookDeliveryStatus
	}{
		{"no content", 204, nil, models.WebhookDelivered},
		{"redirect", 302, nil, models.WebhookRefused},
		{"bad request", 400, nil, models.WebhookRefused},
		{"request timeout", 408, nil, models.WebhookRetrying},
		{"rate limited", 429, nil, models.WebhookRetrying},
		{"network timeout", 0, context.DeadlineExceeded, models.WebhookRetrying},
		{"blocked address", 0, outgoingwebhooks.ErrUnsafeDestination, models.WebhookRefused},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			client := tests.New(t)
			queuetest.New(client)
			prop := client.Create(factories.Property)
			endpoint := webhookEndpoint(t, client, prop.ID, models.WebhookGuestCreated)
			if err := model.Update(client.Context(), &endpoint, db.Values{"failing_since": date.Now(client.Context())}); err != nil {
				t.Fatal(err)
			}
			delivery := queueGuestWebhook(t, client, prop.ID)
			services.From(client.Context()).SendOutgoingWebhook = func(*http.Request) (int, error) { return tc.code, tc.err }
			attempt := client.Attempt(jobs.DeliverOutgoingWebhook{PropertyID: prop.ID, DeliveryID: delivery.ID})
			if tc.expected == models.WebhookRetrying {
				attempt.AssertReleasedAfter(time.Minute)
			} else {
				attempt.AssertSucceeded()
			}
			client.AssertDatabaseHas("webhook_deliveries", db.Values{"id": delivery.ID, "status": tc.expected, "attempts": 1})
			if tc.expected == models.WebhookDelivered {
				client.AssertDatabaseHas("webhook_endpoints", db.Values{"id": endpoint.ID, "failing_since": nil})
			}
		})
	}
}

func TestWebhookDisablesAfterThreeDaysAndCanBeRetriedAfterReactivation(t *testing.T) {
	client := tests.New(t)
	queuetest.New(client)
	sent := notificationtest.New(client)
	client.FreezeSecond()
	prop := client.Create(factories.Property)
	owner := client.Create(factories.OwnerOf(prop))
	endpoint := webhookEndpoint(t, client, prop.ID, models.WebhookGuestCreated)
	ctx := client.Context()
	services.From(ctx).SendOutgoingWebhook = func(*http.Request) (int, error) { return 404, nil }
	first := queueGuestWebhook(t, client, prop.ID)
	client.Attempt(jobs.DeliverOutgoingWebhook{PropertyID: prop.ID, DeliveryID: first.ID}).AssertSucceeded()
	client.Travel(72*time.Hour - time.Minute)
	second := queueGuestWebhook(t, client, prop.ID)
	client.Attempt(jobs.DeliverOutgoingWebhook{PropertyID: prop.ID, DeliveryID: second.ID}).AssertSucceeded()
	client.AssertDatabaseHas("webhook_endpoints", db.Values{"id": endpoint.ID, "is_active": true})
	client.Travel(time.Minute)
	third := queueGuestWebhook(t, client, prop.ID)
	client.Attempt(jobs.DeliverOutgoingWebhook{PropertyID: prop.ID, DeliveryID: third.ID}).AssertSucceeded()
	client.AssertDatabaseHas("webhook_endpoints", db.Values{"id": endpoint.ID, "is_active": false, "disabled_at": date.Now(client.Context())})
	client.AssertDatabaseHas("staff_notifications", db.Values{"user_id": owner.ID, "notification_type": models.NotifWebhookEndpointDisabled})

	sent.AssertSentTo[notifications.WebhookEndpointDisabled](&owner)

	path := webhookPath(prop) + "/deliveries/" + strconv.FormatInt(third.ID, 10)
	client.ActingAs(&owner).From(path).Post(path+"/retries", nil).AssertInvalid("retry")
	if _, err := core.SaveWebhookEndpoint(ctx, prop.ID, endpoint.ID, core.WebhookEndpointInput{
		Name: endpoint.Name, URL: endpoint.URL, IsActive: true, Events: []models.WebhookEvent{models.WebhookGuestCreated},
	}); err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&owner).Post(path+"/retries", nil).AssertRedirect(path)
	services.From(ctx).SendOutgoingWebhook = func(*http.Request) (int, error) { return 503, nil }
	client.Attempt(jobs.DeliverOutgoingWebhook{PropertyID: prop.ID, DeliveryID: third.ID}).AssertSucceeded()
	client.AssertDatabaseHas("webhook_deliveries", db.Values{"id": third.ID, "status": models.WebhookFailed, "attempts": 2})
}

func TestWebhookJobsDoNotSendToOffOrChangedEndpointsAndPruneHistory(t *testing.T) {
	client := tests.New(t)
	queuetest.New(client)
	client.FreezeSecond()
	prop := client.Create(factories.Property)
	ctx := client.Context()
	endpoint := webhookEndpoint(t, client, prop.ID, models.WebhookGuestCreated)
	old := queueGuestWebhook(t, client, prop.ID)
	services.From(ctx).SendOutgoingWebhook = func(*http.Request) (int, error) { return 200, nil }
	client.Attempt(jobs.DeliverOutgoingWebhook{PropertyID: prop.ID, DeliveryID: old.ID}).AssertSucceeded()

	first := queueGuestWebhook(t, client, prop.ID)
	services.From(ctx).SendOutgoingWebhook = func(*http.Request) (int, error) { t.Fatal("unexpected HTTP request"); return 0, nil }

	if err := model.Update(ctx, &endpoint, db.Values{"is_active": false}); err != nil {
		t.Fatal(err)
	}
	client.Attempt(jobs.DeliverOutgoingWebhook{PropertyID: prop.ID, DeliveryID: first.ID}).AssertSucceeded()
	client.AssertDatabaseHas("webhook_deliveries", db.Values{"id": first.ID, "status": models.WebhookFailed, "attempts": 0})

	if err := model.Update(ctx, &endpoint, db.Values{"is_active": true}); err != nil {
		t.Fatal(err)
	}
	second := queueGuestWebhook(t, client, prop.ID)
	if err := model.Update(ctx, &endpoint, db.Values{"url": "https://1.1.1.1/hooks"}); err != nil {
		t.Fatal(err)
	}
	client.Attempt(jobs.DeliverOutgoingWebhook{PropertyID: prop.ID, DeliveryID: second.ID}).AssertSucceeded()
	client.AssertDatabaseHas("webhook_deliveries", db.Values{"id": second.ID, "status": models.WebhookFailed, "attempts": 0})

	client.Travel(31 * 24 * time.Hour)
	third := queueGuestWebhook(t, client, prop.ID)
	services.From(ctx).SendOutgoingWebhook = func(*http.Request) (int, error) { return 200, nil }
	client.Attempt(jobs.DeliverOutgoingWebhook{PropertyID: prop.ID, DeliveryID: third.ID}).AssertSucceeded()
	prune := &commands.PruneOutgoingWebhooks{}
	for range 2 {
		if err := prune.Run(ctx, nil); err != nil {
			t.Fatal(err)
		}
	}
	client.AssertDatabaseCount("webhook_deliveries", 1)
	client.AssertDatabaseCount("webhook_delivery_attempts", 1)
}

func queueGuestWebhook(t *testing.T, client *laraveltest.Client, propertyID int64) models.WebhookDelivery {
	t.Helper()
	ctx := client.Context()
	if err := core.RecordWebhook(ctx, propertyID, models.WebhookGuestCreated, map[string]string{"name": "Test Guest"}); err != nil {
		t.Fatal(err)
	}
	delivery, err := core.WebhookDeliveryQuery(propertyID).OrderByDesc("id").First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(delivery.EventID, "evt_") {
		t.Fatalf("bad event id %s", delivery.EventID)
	}
	return delivery
}
