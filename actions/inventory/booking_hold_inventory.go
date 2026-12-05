package inventory

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/models"
)

func loadHeldUnitCounts(ctx context.Context, propertyID int64, from, to date.Date) (map[typeDateKey]int, error) {
	rows, err := db.Select[struct {
		UnitTypeID int64
		Day        date.Date
		Count      int
	}](ctx, `
		select h.unit_type_id, days.day::date as day, count(distinct h.unit_id) as count
		from booking_held_inventory h
		join units u on u.property_id = h.property_id and u.id = h.unit_id
		cross join lateral generate_series(greatest(h.arrival_date, ?::date),
			least(h.departure_date, ?::date) - 1, interval '1 day') as days(day)
		where h.property_id = ? and h.status = 'held' and h.expires_at > ?
			and u.status = 'available' and u.archived_at is null
			and not exists(select 1 from unit_blocks b where b.property_id = h.property_id and b.unit_id = h.unit_id
				and b.completed_at is null and days.day::date between b.starts_on and b.ends_on)
			and not exists(select 1 from stay_nights n join stays s on s.id = n.stay_id
				where s.property_id = h.property_id and n.unit_id = h.unit_id and n.date = days.day::date
					and s.status in ('confirmed', 'checked_in', 'checked_out'))
		group by h.unit_type_id, days.day::date
	`, from, to, propertyID, date.Now(ctx))
	if err != nil {
		return nil, err
	}
	counts := make(map[typeDateKey]int, len(rows))
	for _, row := range rows {
		counts[typeDateKey{typeID: row.UnitTypeID, day: row.Day}] = row.Count
	}
	return counts, nil
}

func ChooseBookingUnit(units []models.Unit, preferred int64) *int64 {
	if len(units) == 0 {
		return nil
	}
	for i := range units {
		if units[i].ID == preferred {
			return &units[i].ID
		}
	}
	return &units[0].ID
}
