package ledger

import (
	"context"
	"database/sql"
	"fmt"
	"slices"

	"go.laravel.com/db"

	"app/actions/core"
	"app/models"
)

var (
	ErrFacilityOrderStale   = facilityRefusal("order_stale", "The list changed since it loaded. Reload the page and try again.")
	ErrFacilitySessionRange = facilityRefusal("session_range", "Pick a length that fits between From and To.")
	ErrFacilitySessionsAll  = facilityRefusal("sessions_exist", "Every session in that range already exists.")
	ErrFacilitySessionTaken = facilityRefusal("session_taken", "That session already exists.")
)

// ReorderFacilities saves the order of one kind's available rows. The other kind keeps its places.
func ReorderFacilities(ctx context.Context, prop *models.Property, actor *models.User, kind models.FacilityKind, ids []int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		current, err := db.Select[int64](ctx, "select id from facilities where property_id = ? and kind = ? and active order by position, id for update", prop.ID, kind)
		if err != nil {
			return err
		}
		if len(current) != len(ids) || !sameIDs(current, ids) {
			return ErrFacilityOrderStale
		}
		slots, err := db.Select[int](ctx, "select position from facilities where id = any(?) order by position, id", current)
		if err != nil {
			return err
		}
		for i, id := range ids {
			if _, err := db.Exec(ctx, "update facilities set position = ?, updated_at = now() where id = ?", slots[i], id); err != nil {
				return err
			}
		}
		return core.LogActivity(ctx, new(prop.ID), actor, "facility.reordered", "property", prop.ID, map[string]any{"kind": string(kind), "ids": ids})
	})
}

func sameIDs(a, b []int64) bool {
	x, y := slices.Clone(a), slices.Clone(b)
	slices.Sort(x)
	slices.Sort(y)
	return slices.Equal(x, y)
}

// ChangeFacilityKind moves a facility between Settings › Facilities and Settings › Activities, to the end of its new list.
func ChangeFacilityKind(ctx context.Context, prop *models.Property, actor *models.User, facilityID int64, kind models.FacilityKind) (models.Facility, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (models.Facility, error) {
		f, err := lockFacility(ctx, prop.ID, facilityID)
		if err == nil && f.ArchivedAt != nil {
			return f, errFacilityNotFound
		}
		if err != nil || f.Kind == kind || !kind.Valid() {
			return f, err
		}
		if live, err := facilityHasUpcomingBookings(ctx, prop, f.ID); err != nil || live {
			return f, firstErr(err, ErrFacilityHasLive)
		}
		from := f.Kind
		if _, err := db.Exec(ctx, `update facilities set kind = ?, position = (select coalesce(max(position), 0) + 1 from facilities where property_id = ?),
			updated_at = now() where id = ?`, kind, prop.ID, f.ID); err != nil {
			return f, err
		}
		f.Kind = kind
		return f, core.LogActivity(ctx, new(prop.ID), actor, "facility.kind_changed", "facility", f.ID, map[string]any{"from": string(from), "to": string(kind)})
	})
}

// FacilitySessionSlots splits from–to into back-to-back sessions of length minutes. 0 is the whole range. A time left
// over at the end is dropped.
func FacilitySessionSlots(from, to string, length int) [][2]string {
	start, end := models.ClockMinutes(from), models.ClockMinutes(to)
	if length == 0 {
		length = end - start
	}
	var out [][2]string
	for t := start; length > 0 && t+length <= end; t += length {
		out = append(out, [2]string{clock(t), clock(t + length)})
	}
	return out
}

func clock(minutes int) string { return fmt.Sprintf("%02d:%02d", minutes/60, minutes%60) }

// AddFacilitySessions adds every session of a range, skipping those the facility already has.
func AddFacilitySessions(ctx context.Context, prop *models.Property, actor *models.User, facilityID int64, from, to string, length int) (int, error) {
	if !facilityClock.MatchString(from) || !facilityClock.MatchString(to) || to <= from {
		return 0, errBookingTimes
	}
	slots := FacilitySessionSlots(from, to, length)
	if len(slots) == 0 {
		return 0, ErrFacilitySessionRange
	}
	return db.TransactionValue(ctx, func(ctx context.Context) (int, error) {
		f, err := lockFacility(ctx, prop.ID, facilityID)
		if err != nil {
			return 0, err
		}
		added := 0
		for _, slot := range slots {
			id, err := db.SelectOne[int64](ctx, `insert into facility_sessions (property_id, facility_id, starts_at, ends_at) values (?, ?, ?, ?)
				on conflict (facility_id, starts_at, ends_at) do nothing returning id`, prop.ID, f.ID, slot[0], slot[1])
			if db.IsNotFound(err) {
				continue
			}
			if err != nil {
				return added, err
			}
			added++
			if err := core.LogActivity(ctx, new(prop.ID), actor, "facility_session.created", "facility", f.ID, map[string]any{"session_id": id, "starts_at": slot[0], "ends_at": slot[1]}); err != nil {
				return added, err
			}
		}
		if added == 0 {
			return 0, ErrFacilitySessionsAll
		}
		return added, nil
	})
}

// SaveFacilitySession changes one session's times. Saved bookings keep their own times.
func SaveFacilitySession(ctx context.Context, prop *models.Property, actor *models.User, facilityID, sessionID int64, from, to string) error {
	if !facilityClock.MatchString(from) || !facilityClock.MatchString(to) || to <= from {
		return errBookingTimes
	}
	return db.Transaction(ctx, func(ctx context.Context) error {
		res, err := db.Exec(ctx, "update facility_sessions set starts_at = ?, ends_at = ?, updated_at = now() where property_id = ? and facility_id = ? and id = ?",
			from, to, prop.ID, facilityID, sessionID)
		if db.IsUniqueViolation(err) {
			return ErrFacilitySessionTaken
		}
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return sql.ErrNoRows
		}
		return core.LogActivity(ctx, new(prop.ID), actor, "facility_session.updated", "facility", facilityID, map[string]any{"session_id": sessionID, "starts_at": from, "ends_at": to})
	})
}

func DeleteFacilitySession(ctx context.Context, prop *models.Property, actor *models.User, facilityID, sessionID int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		res, err := db.Exec(ctx, "delete from facility_sessions where property_id = ? and facility_id = ? and id = ?", prop.ID, facilityID, sessionID)
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return sql.ErrNoRows
		}
		return core.LogActivity(ctx, new(prop.ID), actor, "facility_session.deleted", "facility", facilityID, map[string]any{"session_id": sessionID})
	})
}
