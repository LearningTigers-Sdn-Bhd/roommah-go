package reports

import (
	"context"
	"strconv"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/numeric"

	"app/models"
)

type roomBookChangeKind string

const (
	bookChangeNew    roomBookChangeKind = "new"
	bookChangeCancel roomBookChangeKind = "cancellation"
	bookChangeAmend  roomBookChangeKind = "amendment"
	bookChangeNoShow roomBookChangeKind = "no-show"
)

var bookChangeLabels = []struct {
	kind  roomBookChangeKind
	label string
}{
	{bookChangeNew, "New bookings"},
	{bookChangeCancel, "Cancellations"},
	{bookChangeAmend, "Amendments"},
	{bookChangeNoShow, "No-shows"},
}

type bookedChange struct {
	Kind              roomBookChangeKind
	At                string
	StayID            int64
	Reference         string
	Guest             string
	Unit              string
	PreviousArrival   *date.Date
	PreviousDeparture *date.Date
	Arrival           date.Date
	Departure         date.Date
	Revenue           numeric.Decimal
	RevenueChange     *numeric.Decimal
	NightChange       int
	Source            string
	Staff             string
	Reason            string
}

func roomBooksChangeRows(ctx context.Context, prop *models.Property, f Filters) ([]bookedChange, error) {
	zone, from, to := timestampRange(ctx, prop.ID, f)
	return db.Select[bookedChange](ctx, roomBooksChangesQuery, prop.ID, from, to, zone)
}

const roomBooksChangesQuery = `
	with scope as (select ?::bigint as property_id, ?::timestamptz as starts, ?::timestamptz as ends, ?::text as zone),
		events as (
			select s.id as stay_id, s.created_at as at, 'new' as kind, s.created_by as user_id, a.properties as details
			from scope p join stays s on s.property_id = p.property_id and s.created_at >= p.starts and s.created_at < p.ends
			left join lateral (select properties from activity_logs a where a.property_id = p.property_id and a.subject_type = 'stay'
				and a.subject_id = s.id and a.event = 'reservation.created' order by a.id limit 1) a on true
			union all
			select a.subject_id, a.created_at, case
				when a.event = 'reservation.no_show' or a.properties->>'to' = 'no_show' then 'no-show'
				when a.properties->>'to' = 'cancelled' then 'cancellation' else 'amendment' end,
				a.causer_id, a.properties
			from scope p join activity_logs a on a.property_id = p.property_id and a.created_at >= p.starts and a.created_at < p.ends
			where a.subject_type = 'stay' and (a.event in ('reservation.no_show', 'reservation.extended_by_audit')
				or (a.event = 'reservation.status_changed' and a.properties->>'to' in ('cancelled','no_show'))
				or (a.event = 'reservation.timeline_updated' and (
					a.properties->>'old_arrival' is distinct from a.properties->>'new_arrival'
					or a.properties->>'old_departure' is distinct from a.properties->>'new_departure')))
		), booked_totals as (
			select n.stay_id, sum(n.amount) as revenue from stay_nights n
			join (select distinct stay_id from events) e on e.stay_id = n.stay_id group by n.stay_id
		), rows as (
			select e.*, p.zone, s.reference, g.name as guest, coalesce(u.name, 'Unassigned') as unit,
				(e.details->>'old_arrival')::date as previous_arrival, (e.details->>'old_departure')::date as previous_departure,
				coalesce((e.details->>'new_arrival')::date, (e.details->>'arrival')::date, s.arrival_date) as arrival,
				coalesce((e.details->>'new_departure')::date, (e.details->>'new_departure_date')::date, (e.details->>'departure')::date, s.departure_date) as departure,
				coalesce((e.details->>'new_total')::numeric, (e.details->>'booked_total')::numeric, t.revenue, 0) as revenue,
				coalesce(bs.name, '') as source, coalesce(actor.name, '') as staff
			from scope p join events e on true join stays s on s.id = e.stay_id and s.property_id = p.property_id and not s.test_booking
			join guests g on g.id = s.guest_id and g.property_id = p.property_id
			left join units u on u.id = s.unit_id and u.property_id = p.property_id
			left join stay_groups sg on sg.id = s.stay_group_id and sg.property_id = p.property_id
			left join booking_sources bs on bs.id = coalesce(s.booking_source_id, sg.booking_source_id) and bs.property_id = p.property_id
			left join users actor on actor.id = e.user_id
			left join booked_totals t on t.stay_id = s.id
		)
	select kind, to_char(at at time zone zone, 'YYYY-MM-DD HH24:MI') as at, stay_id, reference, guest, unit, previous_arrival,
		previous_departure, arrival, departure, revenue, source, staff, coalesce(details->>'reason', '') as reason,
		case kind when 'new' then departure - arrival when 'amendment' then
			(departure - arrival) - (coalesce(previous_departure, departure - 1) - coalesce(previous_arrival, arrival))
			else -(departure - arrival) end as night_change,
		case kind when 'new' then revenue when 'amendment' then (details->>'new_total')::numeric - (details->>'old_total')::numeric
			else -revenue end as revenue_change
	from rows order by at, stay_id, kind
`

func roomBooksChanges(changes []bookedChange) []Section {
	sections := make([]Section, 0, len(bookChangeLabels)+1)
	for _, kind := range bookChangeLabels {
		section := Section{Title: kind.label, Columns: labels("Time|Reservation|Guest|Unit|Previous arrival|Previous departure|Arrival|Departure|#Nights|=Rate|$Revenue|#Room nights change|$Revenue change|Source|Staff|Reason"),
			Rows: [][]string{}, BookingColumn: new(1), BookingIDs: map[string]int64{}}
		for _, entry := range changes {
			if entry.Kind != kind.kind {
				continue
			}
			section.BookingIDs[entry.Reference] = entry.StayID
			section.Rows = append(section.Rows, bookChangeCells(entry))
		}
		sections = append(sections, section)
	}
	return append(sections, bookChangeImpact(changes, false))
}

func bookChangeCells(entry bookedChange) []string {
	oldArrival, oldDeparture, change := "", "", ""
	if entry.PreviousArrival != nil {
		oldArrival = entry.PreviousArrival.String()
	}
	if entry.PreviousDeparture != nil {
		oldDeparture = entry.PreviousDeparture.String()
	}
	if entry.RevenueChange != nil {
		change = entry.RevenueChange.Round(2).String()
	}
	nights := entry.Arrival.DaysUntil(entry.Departure)
	return []string{entry.At, entry.Reference, entry.Guest, entry.Unit, oldArrival, oldDeparture, entry.Arrival.String(), entry.Departure.String(),
		strconv.Itoa(nights), ratio(entry.Revenue, nights).String(), entry.Revenue.Round(2).String(), strconv.Itoa(entry.NightChange), change,
		entry.Source, entry.Staff, entry.Reason}
}
