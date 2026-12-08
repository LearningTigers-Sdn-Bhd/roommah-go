package reports

import (
	"context"

	"app/models"
)

func stayMovements(kind string) func(context.Context, *models.Property, Filters) ([]Section, error) {
	const holdsInventory = "s.status in ('confirmed', 'checked_in', 'checked_out')"
	return func(ctx context.Context, property *models.Property, f Filters) ([]Section, error) {
		where := holdsInventory + " and s.arrival_date between ? and ?"
		order := "s.arrival_date, s.id"
		night := "s.arrival_date"
		switch kind {
		case "departures":
			where = holdsInventory + " and s.departure_date between ? and ?"
			order, night = "s.departure_date, s.id", "s.departure_date - 1"
		case "checked-out":
			where = "s.status = 'checked_out' and s.departure_date between ? and ?"
			order, night = "s.departure_date, s.id", "s.departure_date - 1"
		case "in-house":
			where = "s.status in ('checked_in', 'checked_out') and s.arrival_date <= ? and (s.departure_date > ? or (s.stay_type = 'day_use' and s.arrival_date = report.from_date))"
			night = "report.from_date"
		}
		zone, _, _ := timestampRange(ctx, property.ID, f)
		columns := "Reservation|Guest|Unit|Arrival|Departure|Checked in|Checked out|Status|#Adults|#Children|$Room total|$Paid|$Balance"
		var dimension, join string
		if kind == "arrivals" && f.MarketSegment {
			columns += "|Market segment"
			dimension = ", m.name"
			join = " left join market_segments m on m.id = s.market_segment_id and m.property_id = s.property_id"
		}
		if kind == "arrivals" && f.SalesPerson {
			columns += "|Sales person"
			dimension += ", sold_by.name"
			join += " left join users sold_by on sold_by.id = s.sales_person_id"
		}
		return table(ctx, columns, `
			with report as (select ?::bigint as property_id, ?::date as from_date, ?::text as zone),
			bookings as (
				select s.* from stays s
				join report on report.property_id = s.property_id
				where not s.test_booking and `+where+`
			), nights as (
				select sn.stay_id, sum(sn.amount) as amount from bookings s
				join stay_nights sn on sn.stay_id = s.id group by sn.stay_id
			), balances as (
				select f.stay_id, sum(fl.amount) as balance,
					-sum(fl.amount) filter(where fl.kind in ('payment','refund')) as paid
				from bookings s join folios f on f.property_id = s.property_id and f.stay_id = s.id and f.status <> 'voided'
				join folio_lines fl on fl.folio_id = f.id group by f.stay_id
			)
			select json_build_array(s.reference, g.name, coalesce(u.name, 'Unassigned'),
				s.arrival_date, case when s.stay_type = 'day_use' then s.departure_date::text || ' · Day use · ' ||
                    to_char(make_interval(mins => s.day_use_start), 'HH24:MI') || '–' ||
                    to_char(make_interval(mins => s.day_use_end), 'HH24:MI') else s.departure_date::text end,
                to_char(s.checked_in_at at time zone report.zone, 'YYYY-MM-DD HH24:MI'),
				to_char(s.checked_out_at at time zone report.zone, 'YYYY-MM-DD HH24:MI'),
				initcap(replace(s.status,'_', ' ')), s.adults, s.children, coalesce(s.day_use_amount, n.amount, 0),
				coalesce(b.paid, 0), coalesce(b.balance, 0)`+dimension+`)::text
			from bookings s cross join report
			join guests g on g.id = s.guest_id and g.property_id = s.property_id
			left join stay_nights sn on sn.stay_id = s.id and sn.date = `+night+`
			left join units u on u.id = coalesce(sn.unit_id, s.unit_id) and u.property_id = s.property_id
			left join nights n on n.stay_id = s.id left join balances b on b.stay_id = s.id `+join+`
			order by `+order, property.ID, f.From, zone, f.From, f.To)
	}
}

func bookingPerformance(ctx context.Context, property *models.Property, f Filters) ([]Section, error) {
	_, from, to := timestampRange(ctx, property.ID, f)
	heading, missing := "Source", "'Unspecified'"
	join := "left join booking_sources dim on dim.id = b.booking_source_id and dim.property_id = b.property_id"
	switch f.Group {
	case "market-segment":
		heading, missing = "Market segment", "'No market segment'"
		join = "left join market_segments dim on dim.id = b.market_segment_id and dim.property_id = b.property_id"
	case "sales-person":
		heading, missing = "Sales person", "'No sales person'"
		join = "left join users dim on dim.id = b.sales_person_id"
	}
	return table(ctx, heading+"|#Bookings|#Nights|#Guests|$Room total", `
		with booked as (select * from stays where property_id = ? and created_at >= ? and created_at < ?
			and not test_booking and status in ('confirmed','checked_in','checked_out')),
		nights as (select n.stay_id, count(*) as nights, sum(n.amount) as total
			from booked b join stay_nights n on n.stay_id = b.id group by n.stay_id)
		select json_build_array(coalesce(dim.name, `+missing+`), count(*), coalesce(sum(n.nights), 0),
			sum(b.adults + b.children), coalesce(sum(n.total), 0))::text
		from booked b left join nights n on n.stay_id = b.id `+join+`
		group by dim.id, dim.name order by coalesce(dim.name, `+missing+`), dim.id
	`, property.ID, from, to)
}

func bookingChanges(ctx context.Context, property *models.Property, f Filters) ([]Section, error) {
	zone, from, to := timestampRange(ctx, property.ID, f)
	return table(ctx, "Time|Change|Reservation|Arrival|Departure|Unit|Source", `
		with changes as (
			select s.id as stay_id, s.created_at as at, 'Booked' as change, s.id as sort_id
			from stays s where s.property_id = ? and s.created_at >= ? and s.created_at < ? and not s.test_booking
			union all
			select a.subject_id, a.created_at, case
				when a.event = 'reservation.no_show' then 'No-show'
				when a.event = 'reservation.status_changed' then 'Cancelled'
				else 'Dates changed'
			end, a.id
			from activity_logs a where a.property_id = ? and a.subject_type = 'stay' and a.created_at >= ? and a.created_at < ?
				and (a.event in ('reservation.no_show','reservation.extended_by_audit')
					or (a.event = 'reservation.timeline_updated' and (a.properties->>'old_arrival' is distinct from a.properties->>'new_arrival' or a.properties->>'old_departure' is distinct from a.properties->>'new_departure'))
					or (a.event = 'reservation.status_changed' and a.properties->>'to' = 'cancelled'))
		)
		select json_build_array(to_char(c.at at time zone ?, 'YYYY-MM-DD HH24:MI'), c.change, s.reference,
			s.arrival_date, s.departure_date, coalesce(u.name, 'Unassigned'), bs.name)::text
		from changes c join stays s on s.id = c.stay_id and s.property_id = ? and not s.test_booking
		left join units u on u.id = s.unit_id and u.property_id = s.property_id
		left join booking_sources bs on bs.id = s.booking_source_id and bs.property_id = s.property_id
		order by c.at, c.sort_id, c.change
	`, property.ID, from, to, property.ID, from, to, zone, property.ID)
}
