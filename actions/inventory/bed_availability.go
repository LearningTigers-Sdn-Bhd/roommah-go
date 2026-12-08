package inventory

import (
	"context"
	"fmt"

	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/models"
)

type WholeDormOption struct {
	ID     int64   `json:"id"`
	Label  string  `json:"label"`
	BedIDs []int64 `json:"bedIds"`
}

func FreeBeds(ctx context.Context, propertyID, unitTypeID int64, arrival, departure date.Date) ([]models.Bed, error) {
	return FreeBedsInAutoAssignOrder(ctx, propertyID, unitTypeID, 0, arrival, departure)
}

// FreeBedsInAutoAssignOrder returns active beds of unitTypeID free for [arrival, departure),
// ordered by door-lock unit first, clean/inspected bed before dirty, unit group position, unit position, bed position.
func FreeBedsInAutoAssignOrder(ctx context.Context, propertyID, unitTypeID, excludeStayID int64, arrival, departure date.Date) ([]models.Bed, error) {
	if !departure.After(arrival) {
		return []models.Bed{}, nil
	}
	lastNight := departure.AddDays(-1)
	beds, err := db.Select[models.Bed](ctx, `
		with day_use_stay as (select ?::date as arrival, ?::date as departure)
		select b.*
		from beds b
		join units u on u.id = b.unit_id
		left join unit_groups ug on ug.id = u.unit_group_id
		where u.property_id = ?
			and u.unit_type_id = ?
			and u.status = 'available'
			and u.archived_at is null
			and b.archived_at is null
			and not exists (`+overnightDayUseConflict+`)
			and not exists (
				select 1 from stay_nights sn
				join stays s on s.id = sn.stay_id
				where (sn.bed_id = b.id or sn.unit_id = u.id)
					and s.id <> ?
					and sn.date >= ? and sn.date < ?
					and s.status in ('confirmed', 'checked_in', 'checked_out')
			)
			and not exists (
				select 1 from unit_blocks ub
				where ub.property_id = u.property_id
					and ub.unit_id = u.id
					and (ub.bed_id is null or ub.bed_id = b.id)
					and ub.completed_at is null
					and ub.starts_on <= ? and ub.ends_on >= ?
			)
			and not exists (
				select 1 from booking_held_inventory bh
				where bh.property_id = u.property_id and bh.unit_id = u.id
					and bh.status = 'held' and bh.expires_at > ?
					and bh.arrival_date < ? and bh.departure_date > ?
			)
		order by
			exists (select 1 from door_locks dl where dl.unit_id = u.id) desc,
			case when b.housekeeping_status = 'dirty' then 1 else 0 end asc,
			ug.position is null asc,
			ug.position asc,
			u.position asc,
			b.position asc,
			b.id asc
	`, arrival, departure, propertyID, unitTypeID, excludeStayID, arrival, departure, lastNight, arrival, date.Now(ctx), departure, arrival)
	if err != nil {
		return nil, fmt.Errorf("query free beds: %w", err)
	}
	return beds, nil
}

func IsBedFree(ctx context.Context, propertyID, bedID int64, arrival, departure date.Date) (bool, error) {
	return IsBedFreeExcludingStay(ctx, propertyID, bedID, 0, arrival, departure)
}

func IsBedFreeExcludingStay(ctx context.Context, propertyID, bedID, excludeStayID int64, arrival, departure date.Date) (bool, error) {
	if !departure.After(arrival) {
		return false, nil
	}
	type bedUnit struct {
		BedID  int64 `db:"bed_id"`
		UnitID int64 `db:"unit_id"`
	}
	bu, err := db.SelectOne[bedUnit](ctx, `
		select b.id as bed_id, u.id as unit_id
		from beds b
		join units u on u.id = b.unit_id
		where b.id = ? and u.property_id = ?
			and b.archived_at is null and u.status = 'available' and u.archived_at is null
	`, bedID, propertyID)
	if db.IsNotFound(err) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if conflict, err := OvernightConflictsWithDayUse(ctx, propertyID, bu.UnitID, arrival, departure); err != nil || conflict {
		return false, err
	}
	booked, err := db.SelectOne[bool](ctx, `
		select exists(
			select 1 from stay_nights sn
			join stays s on s.id = sn.stay_id
			where s.property_id = ?
				and (sn.bed_id = ? or sn.unit_id = ?)
				and s.id <> ?
				and sn.date >= ? and sn.date < ?
				and s.status in ('confirmed', 'checked_in', 'checked_out')
		)
	`, propertyID, bu.BedID, bu.UnitID, excludeStayID, arrival, departure)
	if err != nil || booked {
		return false, err
	}
	lastNight := departure.AddDays(-1)
	blocked, err := db.SelectOne[bool](ctx, `
		select exists(
			select 1 from unit_blocks
			where property_id = ? and unit_id = ?
				and (bed_id is null or bed_id = ?)
				and completed_at is null
				and starts_on <= ? and ends_on >= ?
		)
	`, propertyID, bu.UnitID, bu.BedID, lastNight, arrival)
	if err != nil || blocked {
		return false, err
	}
	held, err := db.SelectOne[bool](ctx, `
		select exists(
			select 1 from booking_held_inventory
			where property_id = ? and unit_id = ?
				and status = 'held' and expires_at > ?
				and arrival_date < ? and departure_date > ?
		)
	`, propertyID, bu.UnitID, date.Now(ctx), departure, arrival)
	return !held, err
}

type wholeDormBedRow struct {
	UnitID   int64  `db:"unit_id"`
	UnitName string `db:"unit_name"`
	BedID    int64  `db:"bed_id"`
}

// FreeWholeDorms returns dorm units of unitTypeID that have at least one active bed and every active bed free for [arrival, departure).
func FreeWholeDorms(ctx context.Context, propertyID, unitTypeID int64, arrival, departure date.Date) ([]WholeDormOption, error) {
	if !departure.After(arrival) {
		return []WholeDormOption{}, nil
	}
	allBeds, err := db.Select[wholeDormBedRow](ctx, `
		select u.id as unit_id, u.name as unit_name, b.id as bed_id
		from units u
		join unit_types ut on ut.id = u.unit_type_id
		join beds b on b.unit_id = u.id and b.archived_at is null
		where u.property_id = ? and u.unit_type_id = ?
			and ut.sell_unit = 'bed' and u.status = 'available' and u.archived_at is null
		order by u.position asc, u.id asc, b.position asc, b.id asc
	`, propertyID, unitTypeID)
	if err != nil || len(allBeds) == 0 {
		return []WholeDormOption{}, err
	}
	freeBeds, err := FreeBeds(ctx, propertyID, unitTypeID, arrival, departure)
	if err != nil {
		return nil, err
	}
	freeSet := make(map[int64]bool, len(freeBeds))
	for _, b := range freeBeds {
		freeSet[b.ID] = true
	}
	return groupFreeWholeDorms(allBeds, freeSet), nil
}

func groupFreeWholeDorms(allBeds []wholeDormBedRow, freeSet map[int64]bool) []WholeDormOption {
	var out []WholeDormOption
	var cur *WholeDormOption
	allFree := true
	flush := func() {
		if cur != nil && allFree && len(cur.BedIDs) > 0 {
			out = append(out, *cur)
		}
	}
	for _, r := range allBeds {
		if cur == nil || cur.ID != r.UnitID {
			flush()
			cur = &WholeDormOption{ID: r.UnitID, Label: r.UnitName}
			allFree = true
		}
		cur.BedIDs = append(cur.BedIDs, r.BedID)
		if !freeSet[r.BedID] {
			allFree = false
		}
	}
	flush()
	if out == nil {
		return []WholeDormOption{}
	}
	return out
}

func loadBlockedBedCounts(ctx context.Context, propertyID int64, arrival, departure date.Date) (map[typeDateKey]int, error) {
	type row struct {
		UnitTypeID int64     `db:"unit_type_id"`
		BedID      int64     `db:"bed_id"`
		StartsOn   date.Date `db:"starts_on"`
		EndsOn     date.Date `db:"ends_on"`
	}
	lastNight := departure.AddDays(-1)
	rows, err := db.Select[row](ctx, `
		select u.unit_type_id, b.id as bed_id, ub.starts_on, ub.ends_on
		from unit_blocks ub
		join units u on u.id = ub.unit_id
		join unit_types ut on ut.id = u.unit_type_id
		join beds b on b.unit_id = u.id and b.archived_at is null
		where ub.property_id = ?
			and ut.sell_unit = 'bed'
			and ub.completed_at is null
			and u.status = 'available'
			and u.archived_at is null
			and (ub.bed_id is null or ub.bed_id = b.id)
			and ub.starts_on <= ?
			and ub.ends_on >= ?
	`, propertyID, lastNight, arrival)
	if err != nil {
		return nil, err
	}
	seen := map[typeDateKey]map[int64]bool{}
	for _, r := range rows {
		start, end := clampDateRange(r.StartsOn, r.EndsOn, arrival, lastNight)
		for d := start; !d.After(end); d = d.AddDays(1) {
			key := typeDateKey{typeID: r.UnitTypeID, day: d}
			if seen[key] == nil {
				seen[key] = map[int64]bool{}
			}
			seen[key][r.BedID] = true
		}
	}
	counts := make(map[typeDateKey]int, len(seen))
	for k, beds := range seen {
		counts[k] = len(beds)
	}
	return counts, nil
}

func clampDateRange(start, end, minDate, maxDate date.Date) (date.Date, date.Date) {
	if start.Before(minDate) {
		start = minDate
	}
	if end.After(maxDate) {
		end = maxDate
	}
	return start, end
}
