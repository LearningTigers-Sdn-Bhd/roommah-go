package channels

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions/core"
	"app/actions/inventory"
	"app/events"
	"app/models"
	"app/services"
)

type parsedChannexRoom struct {
	RoomTypeID   string
	RatePlanID   string
	Amount       numeric.Decimal
	Days         map[date.Date]numeric.Decimal
	Adults       int
	Children     int
	ChildrenOnly int
	Infants      int
	Guests       []parsedChannexGuest
}

type parsedChannexRevision struct {
	RevisionID     string
	BookingID      string
	UniqueID       string
	Kind           models.ChannelRevisionKind
	Order          int64
	Currency       string
	ArrivalDate    date.Date
	DepartureDate  date.Date
	OTAName        string
	PaymentCollect string
	TotalAmount    numeric.Decimal
	GuestName      string
	GuestEmail     *string
	GuestPhone     *string
	Notes          *string
	Rooms          []parsedChannexRoom
}

type revisionProcessOutcome struct {
	revIDToAck string
	needAck    bool
	ariDates   []dateSpan
	ariUTID    int64
	propID     int64
	stayID     *int64
}

// revisionIngestError rolls the ingest transaction back, so a half-applied booking never commits;
// the failure is then recorded in its own transaction.
type revisionIngestError struct{ cause error }

func (e *revisionIngestError) Error() string { return e.cause.Error() }

func (e *revisionIngestError) Unwrap() error { return e.cause }

func ProcessChannexBookingRevision(ctx context.Context, revisionRowID int64) error {
	out, err := db.TransactionValue(ctx, func(ctx context.Context) (revisionProcessOutcome, error) {
		return processChannexRevisionTx(ctx, revisionRowID)
	})
	var ingestErr *revisionIngestError
	if errors.As(err, &ingestErr) {
		return recordRevisionFailure(ctx, revisionRowID, ingestErr.cause)
	}
	if err != nil {
		return err
	}
	for _, span := range out.ariDates {
		_ = inventory.RecordChannelARIChange(ctx, out.propID, out.ariUTID, nil, models.ARIKindAvailability, span.from, span.to)
	}
	if out.stayID != nil && out.propID > 0 {
		_ = event.Dispatch(ctx, events.StayPasscodeSyncNeeded{PropertyID: out.propID, StayID: *out.stayID})
	}
	if out.needAck && out.revIDToAck != "" {
		return acknowledgeChannexRevision(ctx, revisionRowID, out.revIDToAck)
	}
	return nil
}

func processChannexRevisionTx(ctx context.Context, revisionRowID int64) (revisionProcessOutcome, error) {
	rev, err := db.SelectOne[models.ChannelBookingRevision](ctx, "select * from channel_booking_revisions where id = ? for update", revisionRowID)
	if db.IsNotFound(err) {
		return revisionProcessOutcome{}, nil
	}
	if err != nil {
		return revisionProcessOutcome{}, err
	}
	prop, err := model.Find[models.Property](ctx, rev.PropertyID)
	if err != nil || prop.Status != models.PropertyLive {
		return revisionProcessOutcome{}, err
	}
	if rev.ProcessedAt != nil {
		return revisionProcessOutcome{revIDToAck: rev.RevisionID, needAck: rev.AcknowledgedAt == nil}, nil
	}
	// Revisions of one booking apply one at a time, so two cannot both create a stay or race a cancel.
	if _, err := db.Exec(ctx, "select pg_advisory_xact_lock(hashtext(?))",
		fmt.Sprintf("channex-booking:%d:%s", rev.ChannelPropertyID, rev.ExternalBookingID)); err != nil {
		return revisionProcessOutcome{}, err
	}

	parsed, err := parseChannexRevisionPayload(ctx, []byte(rev.Payload))
	if err != nil {
		return revisionProcessOutcome{}, &revisionIngestError{cause: err}
	}
	if superseded, priorStayID, err := isRevisionSuperseded(ctx, rev); err != nil {
		return revisionProcessOutcome{}, err
	} else if superseded {
		return markRevisionSupersededTx(ctx, &prop, &rev, priorStayID)
	}

	stay, utID, spans, ingestErr := applyChannexRevisionTx(ctx, &prop, &rev, parsed)
	if ingestErr != nil {
		return revisionProcessOutcome{}, &revisionIngestError{cause: ingestErr}
	}
	now := date.Now(ctx)
	rev.ProcessedAt, rev.StayID, rev.Error = &now, new(stay.ID), nil
	if err := model.Save(ctx, &rev); err != nil {
		return revisionProcessOutcome{}, err
	}
	return revisionProcessOutcome{
		revIDToAck: rev.RevisionID, needAck: true, ariDates: spans, ariUTID: utID, propID: prop.ID, stayID: new(stay.ID),
	}, nil
}

func markRevisionSupersededTx(ctx context.Context, prop *models.Property, rev *models.ChannelBookingRevision, priorStayID *int64) (revisionProcessOutcome, error) {
	now := date.Now(ctx)
	rev.ProcessedAt, rev.StayID, rev.Error = &now, priorStayID, nil
	if err := model.Save(ctx, rev); err != nil {
		return revisionProcessOutcome{}, err
	}
	_ = core.LogActivity(ctx, new(prop.ID), nil, "channel.revision_superseded", "channel_booking_revision", rev.ID, map[string]any{
		"external_booking_id": rev.ExternalBookingID, "revision_id": rev.RevisionID,
	})
	return revisionProcessOutcome{revIDToAck: rev.RevisionID, needAck: true}, nil
}

func acknowledgeChannexRevision(ctx context.Context, rowID int64, revisionID string) error {
	svc := services.From(ctx)
	if !svc.ChannexConfigured() {
		return nil
	}
	if err := svc.Channex.AcknowledgeRevision(ctx, revisionID); err != nil {
		return err
	}
	now := date.Now(ctx)
	_, err := db.Exec(ctx, "update channel_booking_revisions set acknowledged_at = ? where id = ?", now, rowID)
	if err != nil {
		return err
	}
	_, _ = db.Exec(ctx, "update channel_alerts set resolved_at = ? where revision_id = ? and resolved_at is null and event <> 'overbooking'", now, revisionID)
	return nil
}

func isRevisionSuperseded(ctx context.Context, rev models.ChannelBookingRevision) (bool, *int64, error) {
	prior, err := db.Select[models.ChannelBookingRevision](ctx, `
		select * from channel_booking_revisions
		where channel_property_id = ? and external_booking_id = ? and processed_at is not null and id <> ?
		order by revision_order desc, id desc
	`, rev.ChannelPropertyID, rev.ExternalBookingID, rev.ID)
	if err != nil || len(prior) == 0 {
		return false, nil, err
	}
	latest := prior[0]
	if latest.RevisionOrder > rev.RevisionOrder {
		return true, latest.StayID, nil
	}
	if latest.RevisionOrder == rev.RevisionOrder {
		if latest.Kind == models.RevisionCancelled && rev.Kind != models.RevisionCancelled {
			return true, latest.StayID, nil
		}
		if latest.Kind == models.RevisionModified && rev.Kind == models.RevisionNew {
			return true, latest.StayID, nil
		}
	}
	return false, latest.StayID, nil
}

// recordRevisionFailure keeps the revision unprocessed (and so unacknowledged at Channex), stores the reason,
// and raises one channel alert with a staff notification, so a booking that did not import is never silent.
func recordRevisionFailure(ctx context.Context, revisionRowID int64, cause error) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		rev, err := db.SelectOne[models.ChannelBookingRevision](ctx, "select * from channel_booking_revisions where id = ? for update", revisionRowID)
		if err != nil {
			return err
		}
		msg := cause.Error()
		rev.Error = &msg
		if err := model.Save(ctx, &rev); err != nil {
			return err
		}
		created, err := recordChannelAlertOnce(ctx, rev.PropertyID, rev.ChannelPropertyID, models.AlertSyncError,
			core.TrimOptional(&rev.ExternalBookingID), core.TrimOptional(&rev.RevisionID), rev.Payload)
		if err != nil || !created {
			return err
		}
		prop, err := model.Find[models.Property](ctx, rev.PropertyID)
		if err != nil {
			return err
		}
		return NotifyChannelAlert(ctx, &prop, models.AlertSyncError, rev.ExternalBookingID)
	})
}

func parseChannexRevisionPayload(ctx context.Context, raw []byte) (parsedChannexRevision, error) {
	var top map[string]any
	if err := json.Unmarshal(raw, &top); err != nil {
		return parsedChannexRevision{}, fmt.Errorf("decode revision json: %w", err)
	}
	attrs := top
	if nested, ok := top["attributes"].(map[string]any); ok {
		attrs = nested
	}

	revID := firstNonEmptyString(strField(top, "id"), strField(attrs, "revision_id"), strField(attrs, "id"))
	bookingID := firstNonEmptyString(strField(attrs, "booking_id"), strField(top, "booking_id"))
	if revID == "" || bookingID == "" {
		return parsedChannexRevision{}, errors.New("revision payload is missing revision_id or booking_id")
	}

	kind := models.ChannelRevisionKind(strings.ToLower(strings.TrimSpace(strField(attrs, "status"))))
	if kind != models.RevisionNew && kind != models.RevisionModified && kind != models.RevisionCancelled {
		kind = models.RevisionNew
	}

	arr, err := date.Parse(strField(attrs, "arrival_date"))
	if err != nil && kind != models.RevisionCancelled {
		return parsedChannexRevision{}, fmt.Errorf("invalid arrival_date: %w", err)
	}
	dep, err := date.Parse(strField(attrs, "departure_date"))
	if err != nil && kind != models.RevisionCancelled {
		return parsedChannexRevision{}, fmt.Errorf("invalid departure_date: %w", err)
	}

	out := parsedChannexRevision{
		RevisionID:     revID,
		BookingID:      bookingID,
		UniqueID:       firstNonEmptyString(strField(attrs, "unique_id"), bookingID),
		Kind:           kind,
		Order:          extractRevisionOrder(ctx, attrs),
		Currency:       strings.ToUpper(strings.TrimSpace(strField(attrs, "currency"))),
		ArrivalDate:    arr,
		DepartureDate:  dep,
		OTAName:        firstNonEmptyString(strField(attrs, "ota_name"), "OTA"),
		PaymentCollect: strings.ToLower(strings.TrimSpace(strField(attrs, "payment_collect"))),
		TotalAmount:    parseDecimalField(attrs["amount"]),
		Notes:          optString(strField(attrs, "notes")),
	}
	parseChannexCustomer(attrs, &out)
	out.Rooms = parseChannexRooms(attrs)
	return out, nil
}

func extractRevisionOrder(ctx context.Context, attrs map[string]any) int64 {
	if seq := intField(attrs, "revision_sequence"); seq > 0 {
		return int64(seq)
	}
	if ts := strField(attrs, "inserted_at"); ts != "" {
		return parseTimestampOrder(ts, date.Now(ctx))
	}
	if ts := strField(attrs, "system_id"); ts != "" {
		return parseTimestampOrder(ts, date.Now(ctx))
	}
	return 0
}

func parseChannexCustomer(attrs map[string]any, out *parsedChannexRevision) {
	cust, _ := attrs["customer"].(map[string]any)
	name := strings.TrimSpace(strings.TrimSpace(strField(cust, "name")) + " " + strings.TrimSpace(strField(cust, "surname")))
	if name == "" {
		name = "OTA Guest"
	}
	out.GuestName = name
	if email := strings.ToLower(strings.TrimSpace(strField(cust, "mail"))); email != "" && !strings.HasSuffix(email, "@trip.com") {
		out.GuestEmail = &email
	}
	if phone := strings.TrimSpace(strField(cust, "phone")); phone != "" {
		out.GuestPhone = &phone
	}
}

func parseChannexRooms(attrs map[string]any) []parsedChannexRoom {
	rawRooms, _ := attrs["rooms"].([]any)
	rooms := make([]parsedChannexRoom, 0, len(rawRooms))
	for _, r := range rawRooms {
		rm, ok := r.(map[string]any)
		if !ok {
			continue
		}
		occ, _ := rm["occupancy"].(map[string]any)
		adults := max(1, intField(occ, "adults"))
		childrenOnly := max(0, intField(occ, "children"))
		infants := max(0, intField(occ, "infants"))
		children := childrenOnly + infants
		days := map[date.Date]numeric.Decimal{}
		if rawDays, ok := rm["days"].(map[string]any); ok {
			for k, v := range rawDays {
				if d, err := date.Parse(k); err == nil {
					days[d] = parseDecimalField(v)
				}
			}
		}
		var guests []parsedChannexGuest
		if rawGuests, ok := rm["guests"].([]any); ok {
			for _, g := range rawGuests {
				if gm, ok := g.(map[string]any); ok {
					guests = append(guests, parsedChannexGuest{
						Name: strField(gm, "name"), Surname: strField(gm, "surname"),
					})
				}
			}
		}
		rooms = append(rooms, parsedChannexRoom{
			RoomTypeID:   strField(rm, "room_type_id"),
			RatePlanID:   strField(rm, "rate_plan_id"),
			Amount:       parseDecimalField(rm["amount"]),
			Days:         days,
			Adults:       adults,
			Children:     children,
			ChildrenOnly: childrenOnly,
			Infants:      infants,
			Guests:       guests,
		})
	}
	return rooms
}

func strField(m map[string]any, k string) string {
	if m == nil {
		return ""
	}
	if s, ok := m[k].(string); ok {
		return strings.TrimSpace(s)
	}
	return ""
}

func intField(m map[string]any, k string) int {
	if m == nil {
		return 0
	}
	switch v := m[k].(type) {
	case float64:
		return int(v)
	case int:
		return v
	case int64:
		return int(v)
	}
	return 0
}

func parseDecimalField(v any) numeric.Decimal {
	switch x := v.(type) {
	case string:
		if d, err := numeric.Parse(strings.TrimSpace(x)); err == nil {
			return d.Round(2)
		}
	case float64:
		if d, err := numeric.Parse(fmt.Sprintf("%.2f", x)); err == nil {
			return d.Round(2)
		}
	}
	return numeric.MustParse("0.00")
}

func firstNonEmptyString(vals ...string) string {
	for _, v := range vals {
		if t := strings.TrimSpace(v); t != "" {
			return t
		}
	}
	return ""
}

func optString(s string) *string {
	t := strings.TrimSpace(s)
	if t == "" {
		return nil
	}
	return &t
}
