package inventory

import (
	"context"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/models"
)

// FreeDayUseUnits checks concrete units without consuming any nightly capacity.
func FreeDayUseUnits(ctx context.Context, propertyID, unitTypeID int64, day date.Date, start, end int, exceptStayID int64) ([]models.Unit, error) {
	return db.Select[models.Unit](ctx, `
		with slot as (
			select ?::date as day, ?::int as starts, ?::int as ends, ?::bigint as except_stay,
				coalesce(ps.check_in_time, '15:00')::time as check_in,
				coalesce(ps.check_out_time, '11:00')::time as check_out
			from properties p left join property_settings ps on ps.property_id = p.id
			where p.id = ?
		)
		select u.* from units u join unit_types ut on ut.id = u.unit_type_id and ut.sell_unit = 'unit'
		cross join slot d
		where u.property_id = ? and u.unit_type_id = ? and u.status = 'available' and u.archived_at is null
			and not exists (
				select 1 from unit_blocks b where b.property_id = u.property_id and b.unit_id = u.id
					and b.completed_at is null and d.day between b.starts_on and b.ends_on
			)
			and not exists (
				select 1 from stays s where s.property_id = u.property_id and s.unit_id = u.id
					and s.id <> d.except_stay and s.arrival_date = d.day and s.stay_type = 'day_use'
					and s.status in ('confirmed', 'checked_in', 'checked_out')
					and s.day_use_start < d.ends and coalesce(s.day_use_vacated, s.day_use_end) > greatest(d.starts, s.day_use_start)
			)
			and not exists (
				select 1 from stay_nights n join stays s on s.id = n.stay_id
				left join beds b on b.id = n.bed_id
				where s.property_id = u.property_id and (n.unit_id = u.id or b.unit_id = u.id) and s.id <> d.except_stay
					and s.status in ('confirmed', 'checked_in', 'checked_out')
					and ((n.date = d.day and d.check_in < time '00:00' + make_interval(mins => d.ends))
						or (n.date = d.day - 1 and time '00:00' + make_interval(mins => d.starts) < d.check_out)
						or (n.date = d.day and exists (
							select 1 from stay_nights prev left join beds pb on pb.id = prev.bed_id
							where prev.stay_id = n.stay_id and prev.date = d.day - 1
								and (prev.unit_id = u.id or pb.unit_id = u.id)
						)))
			)
			and not exists (
				select 1 from booking_held_inventory h where h.property_id = u.property_id and h.unit_id = u.id
					and h.status = 'held' and h.expires_at > ?
					and ((h.arrival_date < d.day and h.departure_date > d.day)
						or (h.arrival_date = d.day and d.check_in < time '00:00' + make_interval(mins => d.ends))
						or (h.departure_date = d.day and time '00:00' + make_interval(mins => d.starts) < d.check_out))
			)
		order by u.position, u.name, u.id
	`, day, start, end, exceptStayID, propertyID, propertyID, unitTypeID, date.Now(ctx))
}

// overnightDayUseConflict matches both boundary days and every full day in between.
// Callers bind arrival and departure through the day_use_stay CTE.
const overnightDayUseConflict = `
	select 1 from stays d
	left join property_settings ps on ps.property_id = d.property_id
	cross join day_use_stay requested
	where d.property_id = u.property_id and d.unit_id = u.id and d.stay_type = 'day_use'
		and d.status in ('confirmed', 'checked_in', 'checked_out') and d.day_use_vacated is null
		and d.arrival_date between requested.arrival and requested.departure
		and (
			(d.arrival_date > requested.arrival and d.arrival_date < requested.departure)
			or (d.arrival_date = requested.arrival and
				time '00:00' + make_interval(mins => d.day_use_end) > coalesce(ps.check_in_time, '15:00')::time)
			or (d.arrival_date = requested.departure and
				time '00:00' + make_interval(mins => d.day_use_start) < coalesce(ps.check_out_time, '11:00')::time)
		)
`

func OvernightConflictsWithDayUse(ctx context.Context, propertyID, unitID int64, arrival, departure date.Date) (bool, error) {
	return db.SelectOne[bool](ctx, `
		with day_use_stay as (select ?::date as arrival, ?::date as departure)
		select exists(select 1 from units u where u.property_id = ? and u.id = ?
			and exists (`+overnightDayUseConflict+`))
	`, arrival, departure, propertyID, unitID)
}

func ParseLocalClock(clock string) (int, error) {
	t, err := time.Parse("15:04", clock)
	if err != nil {
		return 0, err
	}
	return t.Hour()*60 + t.Minute(), nil
}
