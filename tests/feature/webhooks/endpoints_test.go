package webhooks_test

import (
	"net/http"
	"strconv"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/queuetest"

	"app/actions/core"
	"app/database/factories"
	"app/jobs"
	"app/models"
	"app/services"
	"app/tests"
	"app/tests/fixtures"
)

func TestWebhookEndpointsAreOwnerOnlyAndPropertyScoped(t *testing.T) {
	client := tests.New(t)
	prop := client.Create(factories.Property)
	owner := client.Create(factories.OwnerOf(prop))
	other := client.Create(factories.Property)
	otherEndpoint := webhookEndpoint(t, client, other.ID, models.WebhookGuestCreated)
	base := webhookPath(prop)
	client.Get(base).AssertRedirect("/login")
	manager := fixtures.CreateStaffWithRole(t, client, prop, models.RoleManager)
	client.ActingAs(&manager).Get(base).AssertForbidden()
	client.ActingAs(&owner).Get(webhookPath(other)).AssertNotFound()
	path := base + "/endpoints/" + strconv.FormatInt(otherEndpoint.ID, 10)
	client.ActingAs(&owner).Get(path + "/edit").AssertNotFound()
	client.ActingAs(&owner).Post(path+"/secret", nil).AssertNotFound()
	client.ActingAs(&owner).PostJSON(path+"/tests", map[string]any{"event": models.WebhookGuestCreated}).AssertNotFound()
	client.ActingAs(&owner).Get(base).AssertOK().AssertInertia("Settings/Webhooks").AssertProp("endpoints.data", []any{})
}

func TestWebhookEndpointStoresAndRotatesSecretAndReactivates(t *testing.T) {
	client := tests.New(t)
	prop := client.Create(factories.Property)
	owner := client.Create(factories.OwnerOf(prop))
	base := webhookPath(prop)
	client.ActingAs(&owner).Get(base + "/create").AssertOK().AssertInertia("Settings/WebhookEndpointForm")
	input := map[string]any{"name": "Automations", "url": "https://8.8.8.8/hooks", "is_active": true, "events": []models.WebhookEvent{models.WebhookGuestCreated}}
	client.ActingAs(&owner).WithoutRedirects().PostJSON(base, input).AssertRedirect(base)
	endpoint, err := core.WebhookEndpointQuery(prop.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	firstSecret := endpoint.Secret.Value
	if !strings.HasPrefix(firstSecret, "whsec_") {
		t.Fatal("no signing secret")
	}
	cipher, err := db.SelectOne[string](client.Context(), "select secret from webhook_endpoints where property_id = ? and id = ?", prop.ID, endpoint.ID)
	if err != nil || cipher == firstSecret {
		t.Fatalf("signing key was not encrypted: %v", err)
	}
	client.ActingAs(&owner).Get(base).AssertOK().AssertInertia("Settings/Webhooks").AssertFlash("webhookSecret", firstSecret)
	client.ActingAs(&owner).Get(base).AssertOK().AssertInertia("Settings/Webhooks").AssertFlashMissing("webhookSecret")

	if err := model.Update(client.Context(), &endpoint, db.Values{
		"is_active": false, "disabled_at": time.Now(), "failing_since": time.Now(), "disabled_reason": "HTTP 404",
	}); err != nil {
		t.Fatal(err)
	}
	path := base + "/endpoints/" + strconv.FormatInt(endpoint.ID, 10)
	input["events"] = []models.WebhookEvent{models.WebhookNightAuditCompleted}
	client.ActingAs(&owner).PutJSON(path, input).AssertRedirect(base)
	client.AssertDatabaseHas("webhook_endpoints", db.Values{
		"id": endpoint.ID, "is_active": true, "failing_since": nil, "disabled_at": nil, "disabled_reason": nil,
	})
	client.AssertDatabaseHas("webhook_endpoint_events", db.Values{"webhook_endpoint_id": endpoint.ID, "event": models.WebhookNightAuditCompleted})
	client.AssertDatabaseMissing("webhook_endpoint_events", db.Values{"webhook_endpoint_id": endpoint.ID, "event": models.WebhookGuestCreated})

	client.ActingAs(&owner).WithoutRedirects().Post(path+"/secret", nil).AssertRedirect(base)
	rotated, err := core.WebhookEndpointQuery(prop.ID).First(client.Context())
	if err != nil || rotated.Secret.Value == firstSecret {
		t.Fatalf("secret was not rotated: %v", err)
	}
	client.ActingAs(&owner).Get(base).AssertInertia("Settings/Webhooks").AssertFlash("webhookSecret", rotated.Secret.Value)
	client.ActingAs(&owner).Get(base).AssertInertia("Settings/Webhooks").AssertFlashMissing("webhookSecret")
}

func TestWebhookInputRejectsUnsafeDestinationsAndUnsupportedEvents(t *testing.T) {
	client := tests.New(t)
	prop := client.Create(factories.Property)
	owner := client.Create(factories.OwnerOf(prop))
	base := webhookPath(prop)
	input := map[string]any{"name": "Automations", "url": "https://8.8.8.8/hooks", "events": []string{}}
	client.ActingAs(&owner).PostJSON(base, input).AssertInvalid("events")
	input["events"] = []string{"unsupported"}
	client.ActingAs(&owner).PostJSON(base, input).AssertInvalid("events")
	input["events"] = []string{"guest.created"}
	for _, target := range []string{
		"http://8.8.8.8", "https://user@8.8.8.8", "https://8.8.8.8/#fragment",
		"https://127.0.0.1", "https://[::1]", "https://[::ffff:10.0.0.1]", "https://169.254.169.254",
		"https://100.64.0.1", "https://[fe80::1]", "https://[fd00::1]", "https://localhost.",
	} {
		input["url"] = target
		client.ActingAs(&owner).PostJSON(base, input).AssertInvalid("url")
	}
	client.AssertDatabaseCount("webhook_endpoints", 0)
}

func TestWebhookTestSendWorksWhileOffAndHidesWelcomeCredentials(t *testing.T) {
	client := tests.New(t)
	queued := queuetest.New(client)
	prop := client.Create(factories.Property)
	owner := client.Create(factories.OwnerOf(prop))
	endpoint := webhookEndpoint(t, client, prop.ID, models.WebhookStayWelcomeReady)
	if err := model.Update(client.Context(), &endpoint, db.Values{"is_active": false}); err != nil {
		t.Fatal(err)
	}
	base := webhookPath(prop)
	id := strconv.FormatInt(endpoint.ID, 10)
	testPath := base + "/endpoints/" + id + "/tests"
	client.ActingAs(&owner).PostJSON(testPath, map[string]any{"event": models.WebhookGuestUpdated}).AssertInvalid("event")
	logPath := base + "/deliveries?endpoint=" + id
	client.ActingAs(&owner).PostJSON(testPath, map[string]any{"event": models.WebhookStayWelcomeReady}).AssertRedirect(logPath)

	delivery, err := core.WebhookDeliveryQuery(prop.ID).First(client.Context())
	if err != nil || !delivery.IsTest || !strings.Contains(delivery.Body.Value, "Sample Guest") {
		t.Fatalf("test event was not saved with sample data: %v", err)
	}
	queued.AssertPushed(func(job queuetest.Job[jobs.DeliverOutgoingWebhook]) bool {
		return job.Job.DeliveryID == delivery.ID && job.Job.PropertyID == prop.ID
	})
	services.From(client.Context()).SendOutgoingWebhook = func(req *http.Request) (int, error) {
		if req.Header.Get("X-Roommah-Delivery") != delivery.EventID {
			t.Error("the test delivery did not reach its receiver")
		}
		return http.StatusNoContent, nil
	}
	client.Attempt(jobs.DeliverOutgoingWebhook{PropertyID: prop.ID, DeliveryID: delivery.ID}).AssertSucceeded()
	client.AssertDatabaseHas("webhook_deliveries", db.Values{"id": delivery.ID, "status": models.WebhookDelivered})

	client.ActingAs(&owner).Get(logPath).AssertOK().AssertInertia("Settings/WebhookDeliveries").AssertProp("deliveries.data.0.id", delivery.ID)
	deliveryPath := base + "/deliveries/" + strconv.FormatInt(delivery.ID, 10)
	client.ActingAs(&owner).Get(deliveryPath).AssertOK().AssertDontSee("https://example.com/stay").AssertDontSee("000000")
	other := client.Create(factories.Property)
	otherOwner := client.Create(factories.OwnerOf(other))
	otherPath := webhookPath(other) + "/deliveries/" + strconv.FormatInt(delivery.ID, 10)
	client.ActingAs(&otherOwner).Get(otherPath).AssertNotFound()
	client.ActingAs(&otherOwner).Post(otherPath+"/retries", nil).AssertNotFound()
}

func TestEveryWebhookSubscriptionProvidesSampleData(t *testing.T) {
	client := tests.New(t)
	queued := queuetest.New(client)
	prop := client.Create(factories.Property)
	options := models.WebhookEventOptions()
	kinds := make([]models.WebhookEvent, 0, len(options))
	for _, option := range options {
		kinds = append(kinds, option.Value)
	}
	endpoint := webhookEndpoint(t, client, prop.ID, kinds...)
	for _, kind := range kinds {
		if err := core.SendTestWebhook(client.Context(), prop.ID, endpoint.ID, kind); err != nil {
			t.Fatal(err)
		}
		if data := readWebhookData(t, client, prop.ID, kind); data == "null" || data == "{}" {
			t.Fatalf("missing sample for %s", kind)
		}
	}
	queued.AssertPushedTimes[jobs.DeliverOutgoingWebhook](19)
}

func webhookPath(prop models.Property) string { return "/p/" + prop.Code + "/settings/webhooks" }

func webhookEndpoint(t *testing.T, client *laraveltest.Client, propertyID int64, kinds ...models.WebhookEvent) models.WebhookEndpoint {
	t.Helper()
	ctx := client.Context()
	endpoint := client.Create(factories.WebhookEndpoint, func(endpoint *models.WebhookEndpoint) { endpoint.PropertyID = propertyID })
	for _, kind := range kinds {
		subscription := models.WebhookEndpointEvent{WebhookEndpointID: endpoint.ID, Event: kind}
		if err := model.Create(ctx, &subscription); err != nil {
			t.Fatal(err)
		}
	}
	return endpoint
}
