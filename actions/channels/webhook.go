package channels

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/feature"
	"go.laravel.com/model"

	"app/actions/core"
	"app/events"
	"app/features"
	"app/integrations/channex"
	"app/models"
	"app/services"
)

var ErrChannexBadSignature = errors.New("invalid Channex webhook signature")

type channexWebhookEnvelope struct {
	Event      string          `json:"event"`
	PropertyID string          `json:"property_id"`
	Payload    json.RawMessage `json:"payload"`
}

func VerifyChannexWebhookSignature(ctx context.Context, rawBody []byte, timestampHeader, sigHeader, secret string) bool {
	sec := strings.TrimSpace(secret)
	tsStr := strings.TrimSpace(timestampHeader)
	sigVal := strings.TrimSpace(sigHeader)
	if sec == "" || tsStr == "" || sigVal == "" {
		return false
	}
	ts, err := strconv.ParseInt(tsStr, 10, 64)
	if err != nil {
		return false
	}
	now := date.Now(ctx).Unix()
	diff := now - ts
	if diff < 0 {
		diff = -diff
	}
	if diff > 300 {
		return false
	}

	mac := hmac.New(sha256.New, []byte(sec))
	_, _ = mac.Write([]byte(tsStr))
	_, _ = mac.Write([]byte("."))
	_, _ = mac.Write(rawBody)
	expected := hex.EncodeToString(mac.Sum(nil))

	// Accept comma-separated signatures to support Channex key rotation.
	for _, candidate := range strings.Split(sigVal, ",") {
		clean := strings.ToLower(strings.TrimSpace(candidate))
		if subtle.ConstantTimeCompare([]byte(clean), []byte(expected)) == 1 {
			return true
		}
	}
	return false
}

func HandleChannexWebhook(ctx context.Context, rawBody []byte) error {
	var env channexWebhookEnvelope
	if err := json.Unmarshal(rawBody, &env); err != nil {
		return fmt.Errorf("parse channex webhook: %w", err)
	}
	extPropID := strings.TrimSpace(env.PropertyID)
	if extPropID == "" {
		return nil
	}

	cp, err := model.Query[models.ChannelProperty]().WhereEq("external_property_id", extPropID).First(ctx)
	if db.IsNotFound(err) {
		return nil
	}
	if err != nil {
		return err
	}
	prop, err := model.Find[models.Property](ctx, cp.PropertyID)
	if err != nil || prop.Status != models.PropertyLive {
		return nil
	}
	active, err := feature.For(&prop).Active(ctx, features.ChannelManager)
	if err != nil || !active {
		return nil
	}

	switch env.Event {
	case "booking", "booking_new", "booking_modification", "booking_cancellation":
		return handleChannexBookingWebhook(ctx, &prop, cp, env.Payload)
	case "non_acked_booking", "booking_unmapped_room", "booking_unmapped_rate", "sync_error", "rate_error":
		return handleChannexAlertWebhook(ctx, &prop, cp, models.ChannelAlertEvent(env.Event), env.Payload)
	default:
		return nil
	}
}

func handleChannexBookingWebhook(ctx context.Context, prop *models.Property, cp models.ChannelProperty, payload json.RawMessage) error {
	var inline struct {
		ID         string          `json:"id"`
		RevisionID string          `json:"revision_id"`
		BookingID  string          `json:"booking_id"`
		Rooms      json.RawMessage `json:"rooms"`
		Attributes json.RawMessage `json:"attributes"`
	}
	_ = json.Unmarshal(payload, &inline)

	hasFullInline := (len(inline.Rooms) > 2 || len(inline.Attributes) > 2) &&
		(strings.TrimSpace(inline.RevisionID) != "" || strings.TrimSpace(inline.ID) != "")
	if hasFullInline {
		rev, inserted, err := StoreChannelBookingRevision(ctx, prop.ID, cp.ID, payload)
		if err != nil {
			return err
		}
		if inserted || rev.ProcessedAt == nil || rev.AcknowledgedAt == nil {
			return event.Dispatch(ctx, events.ChannelRevisionIngestNeeded{RevisionRowID: rev.ID})
		}
		return nil
	}
	return event.Dispatch(ctx, events.ChannelRevisionsPullNeeded{ChannelPropertyID: cp.ID})
}

func handleChannexAlertWebhook(ctx context.Context, prop *models.Property, cp models.ChannelProperty, ev models.ChannelAlertEvent, payload json.RawMessage) error {
	var meta struct {
		BookingID         string `json:"booking_id"`
		BookingRevisionID string `json:"booking_revision_id"`
		RevisionID        string `json:"revision_id"`
	}
	_ = json.Unmarshal(payload, &meta)
	revID := core.TrimOptional(&meta.BookingRevisionID)
	if revID == nil {
		revID = core.TrimOptional(&meta.RevisionID)
	}
	created, err := recordChannelAlertOnce(ctx, prop.ID, cp.ID, ev, core.TrimOptional(&meta.BookingID), revID, string(payload))
	if err != nil {
		return err
	}
	if created && (ev == models.AlertBookingUnmappedRoom || ev == models.AlertBookingUnmappedRate) {
		_ = NotifyChannelAlert(ctx, prop, ev, meta.BookingID)
	}
	return nil
}

func RecordChannelAlert(ctx context.Context, propID, cpID int64, ev models.ChannelAlertEvent, bookingID, revID *string, rawPayload string) error {
	_, err := recordChannelAlertOnce(ctx, propID, cpID, ev, bookingID, revID, rawPayload)
	return err
}

func recordChannelAlertOnce(ctx context.Context, propID, cpID int64, ev models.ChannelAlertEvent, bookingID, revID *string, rawPayload string) (bool, error) {
	if strings.TrimSpace(rawPayload) == "" {
		rawPayload = "{}"
	}
	alert := models.ChannelAlert{
		PropertyID:        propID,
		ChannelPropertyID: cpID,
		Event:             ev,
		ExternalBookingID: bookingID,
		RevisionID:        revID,
		Payload:           rawPayload,
		CreatedAt:         date.Now(ctx),
	}
	return db.TransactionValue(ctx, func(ctx context.Context) (bool, error) {
		if revID != nil && *revID != "" {
			if _, err := db.Exec(ctx, "select pg_advisory_xact_lock(hashtextextended(?, ?))", string(ev)+":"+*revID, cpID); err != nil {
				return false, err
			}
			exists, err := db.SelectOne[bool](ctx, `
				select exists(
					select 1 from channel_alerts
					where property_id = ? and channel_property_id = ? and event = ? and revision_id = ? and resolved_at is null
				)
			`, propID, cpID, string(ev), *revID)
			if err != nil || exists {
				return false, err
			}
		}
		if err := model.Create(ctx, &alert); err != nil {
			return false, err
		}
		return true, core.RecordWebhook(ctx, propID, models.WebhookChannelAlert, map[string]any{"alert": map[string]any{
			"id": alert.ID, "event": ev, "label": ev.Label(), "external_booking_id": bookingID, "revision_id": revID, "created_at": alert.CreatedAt,
		}})
	})
}

func PullChannelRevisions(ctx context.Context, channelPropertyID int64) (int, error) {
	svc := services.From(ctx)
	if !svc.ChannexConfigured() {
		return 0, channex.ErrNotConfigured
	}
	cp, err := model.Find[models.ChannelProperty](ctx, channelPropertyID)
	if err != nil || cp.ExternalPropertyID == nil || *cp.ExternalPropertyID == "" {
		return 0, err
	}
	prop, err := model.Find[models.Property](ctx, cp.PropertyID)
	if err != nil || prop.Status != models.PropertyLive {
		return 0, err
	}
	feed, err := svc.Channex.FetchBookingRevisions(ctx, *cp.ExternalPropertyID)
	if err != nil {
		return 0, err
	}
	processed := 0
	for _, item := range feed {
		rev, _, err := StoreChannelBookingRevision(ctx, cp.PropertyID, cp.ID, []byte(item.RawJSON))
		if err != nil {
			return processed, err
		}
		if err := ProcessChannexBookingRevision(ctx, rev.ID); err == nil {
			processed++
		}
	}
	return processed, nil
}

func PullAllActiveChannelRevisions(ctx context.Context) (int, error) {
	cps, err := model.Query[models.ChannelProperty]().WhereEq("status", models.ChannelPropertySynced).Get(ctx)
	if err != nil {
		return 0, err
	}
	total := 0
	for _, cp := range cps {
		prop, err := model.Find[models.Property](ctx, cp.PropertyID)
		if err != nil || prop.Status != models.PropertyLive {
			continue
		}
		active, err := feature.For(&prop).Active(ctx, features.ChannelManager)
		if err != nil || !active {
			continue
		}
		n, err := PullChannelRevisions(ctx, cp.ID)
		if err == nil {
			total += n
		}
	}
	return total, nil
}

func StoreChannelBookingRevision(ctx context.Context, propertyID, cpID int64, rawPayload []byte) (models.ChannelBookingRevision, bool, error) {
	parsed, err := parseChannexRevisionPayload(ctx, rawPayload)
	if err != nil {
		return models.ChannelBookingRevision{}, false, err
	}
	existing, err := model.Query[models.ChannelBookingRevision]().WhereEq("revision_id", parsed.RevisionID).First(ctx)
	if err == nil {
		return existing, false, nil
	}
	if !db.IsNotFound(err) {
		return models.ChannelBookingRevision{}, false, err
	}
	rev := models.ChannelBookingRevision{
		PropertyID:        propertyID,
		ChannelPropertyID: cpID,
		ExternalBookingID: parsed.BookingID,
		RevisionID:        parsed.RevisionID,
		RevisionOrder:     parsed.Order,
		Kind:              parsed.Kind,
		Payload:           string(rawPayload),
		CreatedAt:         date.Now(ctx),
	}
	if err := model.Create(ctx, &rev); err != nil {
		if db.IsUniqueViolation(err) {
			again, fErr := model.Query[models.ChannelBookingRevision]().WhereEq("revision_id", parsed.RevisionID).First(ctx)
			return again, false, fErr
		}
		return models.ChannelBookingRevision{}, false, err
	}
	return rev, true, nil
}

func parseTimestampOrder(s string, fallback time.Time) int64 {
	s = strings.TrimSpace(s)
	for _, layout := range []string{time.RFC3339Nano, time.RFC3339, "2006-01-02T15:04:05", "2006-01-02 15:04:05"} {
		if t, err := time.Parse(layout, s); err == nil {
			return t.UnixMicro()
		}
	}
	return fallback.UnixMicro()
}
