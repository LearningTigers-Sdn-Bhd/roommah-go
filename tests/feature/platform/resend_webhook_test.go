package platform_test

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"

	"app/actions/core"
	"app/database/factories"
	"app/mails"
	"app/models"
	"app/services"
	"app/tests"
)

func TestResendWebhookMovesTheMailLogForward(t *testing.T) {
	client := tests.New(t)
	key := []byte("resend-test-signing-key")
	services.From(client.Context()).ResendWebhookSecret = "whsec_" + base64.StdEncoding.EncodeToString(key)
	prop := client.Create(factories.Property)
	ref, err := core.RecordMailLog(client.Context(), prop.ID, nil, models.RecipientStaff, nil, "booking_created", nil, nil)
	if err != nil || ref == "" {
		t.Fatalf("delivery ref %q: %v", ref, err)
	}
	if tags := (mails.StaffAlert{DeliveryRef: ref}).Build().Tags; tags[mails.DeliveryTag] != ref {
		t.Fatalf("tags = %v", tags)
	}
	object := fmt.Sprintf(`{"mail_log":%q}`, ref)
	list := fmt.Sprintf(`[{"name":"mail_log","value":%q}]`, ref)
	for _, step := range []struct{ event, tags, want string }{
		{"email.opened", object, "queued"},
		{"email.delivered", object, "delivered"},
		{"email.sent", object, "delivered"},
		{"email.complained", list, "complained"},
		{"email.delivered", object, "complained"},
		{"email.bounced", `{"mail_log":"not-a-ref"}`, "complained"},
	} {
		body := fmt.Sprintf(`{"type":%q,"data":{"tags":%s}}`, step.event, step.tags)
		sendResend(client, key, body, date.Now(client.Context())).AssertOK()
		status, err := db.SelectOne[string](client.Context(), "select status from mail_logs where delivery_ref = ?::uuid", ref)
		if err != nil || status != step.want {
			t.Fatalf("after %s: %q %v, want %q", step.event, status, err, step.want)
		}
	}
	now := date.Now(client.Context())
	sendResend(client, []byte("another-key"), "{}", now).AssertStatus(http.StatusUnauthorized)
	sendResend(client, key, "{}", now.Add(-6*time.Minute)).AssertStatus(http.StatusUnauthorized)
	services.From(client.Context()).ResendWebhookSecret = ""
	sendResend(client, key, "{}", now).AssertStatus(http.StatusUnauthorized)
}

func sendResend(client *laraveltest.Client, key []byte, body string, at time.Time) *webtest.Response {
	stamp := strconv.FormatInt(at.Unix(), 10)
	mac := hmac.New(sha256.New, key)
	mac.Write([]byte("msg_1." + stamp + "." + body))
	return client.WithHeader("svix-id", "msg_1").WithHeader("svix-timestamp", stamp).
		WithHeader("svix-signature", "v1,"+base64.StdEncoding.EncodeToString(mac.Sum(nil))).
		PostJSON("/api/webhooks/resend", json.RawMessage(body))
}
