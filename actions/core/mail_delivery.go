package core

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"regexp"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/mails"
	"app/models"
)

const resendWebhookTolerance = 5 * time.Minute

var deliveryRefPattern = regexp.MustCompile(`^[0-9a-f]{8}(-[0-9a-f]{4}){3}-[0-9a-f]{12}$`)

var resendStatuses = map[string]models.MailLogStatus{
	"email.sent":       models.MailLogSent,
	"email.delivered":  models.MailLogDelivered,
	"email.bounced":    models.MailLogBounced,
	"email.complained": models.MailLogComplained,
	"email.failed":     models.MailLogFailed,
	"email.suppressed": models.MailLogSuppressed,
}

// VerifyResendSignature checks a Svix signature: base64 HMAC-SHA256 of "{id}.{timestamp}.{body}".
// The header holds one or more space-separated "v1,<signature>" values, so a rotated secret still passes.
func VerifyResendSignature(ctx context.Context, body []byte, id, timestamp, signatures, secret string) bool {
	key, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(secret, "whsec_"))
	if err != nil || len(key) == 0 || id == "" {
		return false
	}
	seconds, err := strconv.ParseInt(timestamp, 10, 64)
	if err != nil || date.Now(ctx).Sub(time.Unix(seconds, 0)).Abs() > resendWebhookTolerance {
		return false
	}
	mac := hmac.New(sha256.New, key)
	mac.Write([]byte(id + "." + timestamp + "."))
	mac.Write(body)
	want := mac.Sum(nil)
	for _, candidate := range strings.Fields(signatures) {
		encoded, ok := strings.CutPrefix(candidate, "v1,")
		if !ok {
			continue
		}
		if got, err := base64.StdEncoding.DecodeString(encoded); err == nil && hmac.Equal(got, want) {
			return true
		}
	}
	return false
}

// RecordMailDelivery applies a Resend event. An unknown event or an email this app did not log changes nothing.
func RecordMailDelivery(ctx context.Context, body []byte) error {
	var event struct {
		Type string `json:"type"`
		Data struct {
			Tags json.RawMessage `json:"tags"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &event); err != nil {
		return nil
	}
	next, known := resendStatuses[event.Type]
	ref := deliveryRef(event.Data.Tags)
	if !known || !deliveryRefPattern.MatchString(ref) {
		return nil
	}
	return db.Transaction(ctx, func(ctx context.Context) error {
		current, err := db.SelectOne[models.MailLogStatus](ctx, "select status from mail_logs where delivery_ref = ?::uuid for update", ref)
		if db.IsNotFound(err) {
			return nil
		}
		if err != nil || !current.CanTransitionTo(next) {
			return err
		}
		_, err = db.Exec(ctx, "update mail_logs set status = ? where delivery_ref = ?::uuid", next, ref)
		return err
	})
}

// deliveryRef reads the tag from either shape Resend documents: an object, or a list of name and value pairs.
func deliveryRef(raw json.RawMessage) string {
	var object map[string]string
	if json.Unmarshal(raw, &object) == nil {
		return object[mails.DeliveryTag]
	}
	var list []struct{ Name, Value string }
	if json.Unmarshal(raw, &list) == nil {
		for _, tag := range list {
			if tag.Name == mails.DeliveryTag {
				return tag.Value
			}
		}
	}
	return ""
}
