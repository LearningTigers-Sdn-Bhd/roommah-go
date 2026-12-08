package inventory

import (
	"context"
	"fmt"

	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/models"
)

type NightAvailability struct {
	Date      date.Date `json:"date"`
	Total     int       `json:"total"`
	Blocked   int       `json:"blocked"`
	Booked    int       `json:"booked"`
	Held      int       `json:"held"`
	Available int       `json:"available"`
}

func FreeUnits(ctx context.Context, propertyID, unitTypeID int64, arrival, departure date.Date) ([]models.Unit, error) {
	return FreeUnitsExcludingHold(ctx, propertyID, unitTypeID, arrival, departure, 0)
}

func FreeUnitsExcludingHold(ctx context.Context, propertyID, unitTypeID int64, arrival, departure date.Date, holdID int64) ([]models.Unit, error) {
	if !departure.After(arrival) {
		return []models.Unit{}, nil
	}

	lastNight := departure.AddDays(-1)
	units, err := db.Select[models.Unit](ctx, `
		with day_use_stay as (select ?::date as arrival, ?::date as departure)
		select u.*
		from units u
		where u.property_id = ?
			and u.unit_type_id = ?
			and u.status = 'available'
			and u.archived_at is null
			and not exists (
				select 1
				from stay_nights sn
				join stays s on s.id = sn.stay_id
				where (sn.unit_id = u.id or sn.bed_id in (select id from beds where unit_id = u.id))
					and sn.date >= ?
					and sn.date < ?
					and s.status in ('confirmed', 'checked_in', 'checked_out')
			)
			and not exists (
				select 1
				from unit_blocks ub
				where ub.property_id = u.property_id
					and ub.unit_id = u.id
					and ub.completed_at is null
					and ub.starts_on <= ?
					and ub.ends_on >= ?
			)
			and not exists (
				select 1 from booking_held_inventory bh
				where bh.property_id = u.property_id and bh.unit_id = u.id and bh.id <> ?
					and bh.status = 'held' and bh.expires_at > ?
					and bh.arrival_date < ? and bh.departure_date > ?
			)
			and not exists (`+overnightDayUseConflict+`)
		order by u.position asc, u.name asc, u.id asc
	`, arrival, departure, propertyID, unitTypeID, arrival, departure, lastNight, arrival, holdID, date.Now(ctx), departure, arrival)
	if err != nil {
		return nil, fmt.Errorf("query free units: %w", err)
	}

	return units, nil
}

// FreeUnitsInAutoAssignOrder returns units of unitTypeID free for [arrival, departure) (excluding excludeStayID),
// ordered like Estatell AutoAssignRooms: door-lock-linked first, then clean/inspected before dirty, then unit group position, then unit position.
func FreeUnitsInAutoAssignOrder(ctx context.Context, propertyID, unitTypeID, excludeStayID int64, arrival, departure date.Date) ([]models.Unit, error) {
	if !departure.After(arrival) {
		return []models.Unit{}, nil
	}
	lastNight := departure.AddDays(-1)
	units, err := db.Select[models.Unit](ctx, `
		with day_use_stay as (select ?::date as arrival, ?::date as departure)
		select u.*
		from units u
		left join unit_groups ug on ug.id = u.unit_group_id
		where u.property_id = ?
			and u.unit_type_id = ?
			and u.status = 'available'
			and u.archived_at is null
			and not exists (
				select 1 from stay_nights sn
				join stays s on s.id = sn.stay_id
				where (sn.unit_id = u.id or sn.bed_id in (select id from beds where unit_id = u.id))
					and s.id <> ?
					and sn.date >= ? and sn.date < ?
					and s.status in ('confirmed', 'checked_in', 'checked_out')
			)
			and not exists (
				select 1 from unit_blocks ub
				where ub.property_id = u.property_id and ub.unit_id = u.id
					and ub.completed_at is null and ub.starts_on <= ? and ub.ends_on >= ?
			)
			and not exists (
				select 1 from booking_held_inventory bh
				where bh.property_id = u.property_id and bh.unit_id = u.id
					and bh.status = 'held' and bh.expires_at > ?
					and bh.arrival_date < ? and bh.departure_date > ?
			)
			and not exists (`+overnightDayUseConflict+`)
		order by
			exists (select 1 from door_locks dl where dl.unit_id = u.id) desc,
			case when u.housekeeping_status = 'dirty' then 1 else 0 end asc,
			ug.position is null asc,
			ug.position asc,
			u.position asc,
			u.id asc
	`, arrival, departure, propertyID, unitTypeID, excludeStayID, arrival, departure, lastNight, arrival, date.Now(ctx), departure, arrival)
	if err != nil {
		return nil, fmt.Errorf("query auto-assign free units: %w", err)
	}
	return units, nil
}

func IsUnitFree(ctx context.Context, propertyID, unitID int64, arrival, departure date.Date) (bool, error) {
	return IsUnitFreeExcludingStay(ctx, propertyID, unitID, 0, arrival, departure)
}

func IsUnitFreeExcludingStay(ctx context.Context, propertyID, unitID, excludeStayID int64, arrival, departure date.Date) (bool, error) {
	if !departure.After(arrival) {
		return false, nil
	}

	booked, err := db.SelectOne[int64](ctx, `
		select count(*)
		from stay_nights sn
		join stays s on s.id = sn.stay_id
		where s.property_id = ?
			and (sn.unit_id = ? or sn.bed_id in (select id from beds where unit_id = ?))
			and s.id <> ?
			and sn.date >= ?
			and sn.date < ?
			and s.status in ('confirmed', 'checked_in', 'checked_out')
	`, propertyID, unitID, unitID, excludeStayID, arrival, departure)
	if err != nil {
		return false, fmt.Errorf("check unit availability: %w", err)
	}
	if booked > 0 {
		return false, nil
	}

	lastNight := departure.AddDays(-1)
	blocked, err := db.SelectOne[int64](ctx, `
		select count(*)
		from unit_blocks
		where property_id = ?
			and unit_id = ?
			and completed_at is null
			and starts_on <= ?
			and ends_on >= ?
	`, propertyID, unitID, lastNight, arrival)
	if err != nil {
		return false, fmt.Errorf("check unit blocks: %w", err)
	}

	if blocked > 0 {
		return false, nil
	}
	held, err := db.SelectOne[bool](ctx, `
		select exists(select 1 from booking_held_inventory
			where property_id = ? and unit_id = ? and status = 'held' and expires_at > ?
				and arrival_date < ? and departure_date > ?)
	`, propertyID, unitID, date.Now(ctx), departure, arrival)
	if held || err != nil {
		return false, err
	}
	conflict, err := OvernightConflictsWithDayUse(ctx, propertyID, unitID, arrival, departure)
	return !conflict, err
}

func UnitTypeAvailability(ctx context.Context, propertyID int64, unitTypeIDs []int64, arrival, departure date.Date) (map[int64][]NightAvailability, error) {
	result := make(map[int64][]NightAvailability, len(unitTypeIDs))
	if !departure.After(arrival) || len(unitTypeIDs) == 0 {
		return result, nil
	}

	totals, err := CountActiveUnitsByType(ctx, propertyID)
	if err != nil {
		return nil, err
	}
	blocked, err := loadBlockedUnitCounts(ctx, propertyID, arrival, departure)
	if err != nil {
		return nil, err
	}
	booked, err := loadBookedUnitCounts(ctx, propertyID, arrival, departure)
	if err != nil {
		return nil, err
	}

	held, err := loadHeldUnitCounts(ctx, propertyID, arrival, departure)
	if err != nil {
		return nil, err
	}

	for _, typeID := range unitTypeIDs {
		total := totals[typeID]
		var nights []NightAvailability
		for d := arrival; d.Before(departure); d = d.AddDays(1) {
			key := typeDateKey{typeID: typeID, day: d}
			blk := blocked[key]
			bkd := booked[key]
			avail := max(0, total-blk-bkd-held[key])
			nights = append(nights, NightAvailability{
				Date:      d,
				Total:     total,
				Blocked:   blk,
				Booked:    bkd,
				Held:      held[key],
				Available: avail,
			})
		}
		result[typeID] = nights
	}

	return result, nil
}

func AvailableForStay(nights []NightAvailability) int {
	if len(nights) == 0 {
		return 0
	}
	lowest := nights[0].Available
	for _, n := range nights[1:] {
		if n.Available < lowest {
			lowest = n.Available
		}
	}
	return lowest
}

type typeDateKey struct {
	typeID int64
	day    date.Date
}

func CountActiveUnitsByType(ctx context.Context, propertyID int64) (map[int64]int, error) {
	type row struct {
		UnitTypeID int64 `db:"unit_type_id"`
		Count      int   `db:"count"`
	}
	unitRows, err := db.Select[row](ctx, `
		select u.unit_type_id, count(*)::int as count
		from units u
		join unit_types ut on ut.id = u.unit_type_id
		where u.property_id = ? and u.status = 'available' and u.archived_at is null and ut.sell_unit = 'unit'
		group by u.unit_type_id
	`, propertyID)
	if err != nil {
		return nil, err
	}
	bedRows, err := db.Select[row](ctx, `
		select u.unit_type_id, count(*)::int as count
		from beds b
		join units u on u.id = b.unit_id
		join unit_types ut on ut.id = u.unit_type_id
		where u.property_id = ? and u.status = 'available' and u.archived_at is null
			and b.archived_at is null and ut.sell_unit = 'bed'
		group by u.unit_type_id
	`, propertyID)
	if err != nil {
		return nil, err
	}

	totals := make(map[int64]int, len(unitRows)+len(bedRows))
	for _, r := range unitRows {
		totals[r.UnitTypeID] = r.Count
	}
	for _, r := range bedRows {
		totals[r.UnitTypeID] = r.Count
	}
	return totals, nil
}

func loadBlockedUnitCounts(ctx context.Context, propertyID int64, arrival, departure date.Date) (map[typeDateKey]int, error) {
	type row struct {
		UnitTypeID int64     `db:"unit_type_id"`
		UnitID     int64     `db:"unit_id"`
		StartsOn   date.Date `db:"starts_on"`
		EndsOn     date.Date `db:"ends_on"`
	}
	lastNight := departure.AddDays(-1)
	rows, err := db.Select[row](ctx, `
		select u.unit_type_id, ub.unit_id, ub.starts_on, ub.ends_on
		from unit_blocks ub
		join units u on u.id = ub.unit_id
		join unit_types ut on ut.id = u.unit_type_id
		where ub.property_id = ?
			and ut.sell_unit = 'unit'
			and ub.bed_id is null
			and ub.completed_at is null
			and u.status = 'available'
			and u.archived_at is null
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
			seen[key][r.UnitID] = true
		}
	}

	bedCounts, err := loadBlockedBedCounts(ctx, propertyID, arrival, departure)
	if err != nil {
		return nil, err
	}
	counts := make(map[typeDateKey]int, len(seen)+len(bedCounts))
	for k, units := range seen {
		counts[k] = len(units)
	}
	for k, c := range bedCounts {
		counts[k] = c
	}
	return counts, nil
}

func loadBookedUnitCounts(ctx context.Context, propertyID int64, arrival, departure date.Date) (map[typeDateKey]int, error) {
	type row struct {
		UnitTypeID int64     `db:"unit_type_id"`
		Date       date.Date `db:"date"`
		Count      int       `db:"count"`
	}
	rows, err := db.Select[row](ctx, `
		select s.unit_type_id, sn.date, count(*)::int as count
		from stay_nights sn
		join stays s on s.id = sn.stay_id
		where s.property_id = ?
			and sn.date >= ?
			and sn.date < ?
			and s.status in ('confirmed', 'checked_in', 'checked_out')
		group by s.unit_type_id, sn.date
	`, propertyID, arrival, departure)
	if err != nil {
		return nil, err
	}

	counts := make(map[typeDateKey]int, len(rows))
	for _, r := range rows {
		counts[typeDateKey{typeID: r.UnitTypeID, day: r.Date}] = r.Count
	}
	return counts, nil
}
