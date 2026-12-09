package transport

import (
	"context"
	"fmt"

	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/models"
)

// LegRow is one leg on a board or manifest, with what the desk and the crew need to see.
type LegRow struct {
	ID                  int64                      `json:"id"`
	StayID              int64                      `json:"stay_id"`
	Reference           string                     `json:"reference"`
	Mode                models.TransportMode       `json:"mode"`
	Direction           models.TransportDirection  `json:"direction"`
	ChargeType          models.TransportChargeType `json:"charge_type"`
	ChargeLabel         string                     `json:"charge_label"`
	DepartureID         *int64                     `json:"departure_id"`
	RouteID             *int64                     `json:"route_id"`
	RouteName           *string                    `json:"route_name"`
	RouteMinutes        *int                       `json:"route_minutes"`
	Place               *string                    `json:"place"`
	RunID               *int64                     `json:"run_id"`
	RunKey              string                     `json:"run_key"`
	Time                *string                    `json:"time"`
	FlightNumber        *string                    `json:"flight_number"`
	Bags                *int                       `json:"bags"`
	Note                *string                    `json:"note"`
	Ticked              bool                       `json:"ticked"`
	Status              models.StayStatus          `json:"status"`
	Adults              int                        `json:"adults"`
	Children            int                        `json:"children"`
	Room                string                     `json:"room"`
	Guest               string                     `json:"guest"`
	Phone               *string                    `json:"phone"`
	Source              string                     `json:"source"`
	VehicleID           *int64                     `json:"vehicle_id"`
	VehicleName         *string                    `json:"vehicle_name"`
	VehicleRegistration *string                    `json:"vehicle_registration"`
	VehicleSeats        *int                       `json:"vehicle_seats"`
	DriverID            *int64                     `json:"driver_id"`
	DriverName          *string                    `json:"driver_name"`
	DriverWorksFor      *string                    `json:"driver_works_for"`
}

// stayColumns are the stay, guest and source columns of a board row. Source is the company, else
// "Direct booking" for direct and walk-in stays, else the booking source.
const stayColumns = `s.reference, s.status, s.adults, s.children, coalesce(u.name || ' · ' || bed.label, u.name, ut.name) room, g.name guest, g.phone,
	coalesce(co.name, case when bs.id is null or bs.type in ('direct', 'walk_in') then 'Direct booking' else bs.name end) source`

const stayJoins = `
	join unit_types ut on ut.id = s.unit_type_id and ut.property_id = s.property_id
	left join beds bed on bed.id = s.bed_id
	left join units u on u.id = coalesce(s.unit_id, bed.unit_id, s.whole_unit_id) and u.property_id = s.property_id
	join guests g on g.id = s.guest_id and g.property_id = s.property_id
	left join booking_sources bs on bs.id = s.booking_source_id and bs.property_id = s.property_id
	left join stay_groups sg on sg.id = s.stay_group_id and sg.property_id = s.property_id
	left join companies co on co.id = sg.company_id and co.property_id = s.property_id`

// legRows lists the legs of one mode on a date, of stays that are confirmed, checked in or checked out.
// A leg's run counts only on the leg's date; a scheduled boat with no run of its own is on its departure's first sailing.
func legRows(ctx context.Context, propertyID int64, mode models.TransportMode, day date.Date) ([]LegRow, error) {
	rows, err := db.Select[LegRow](ctx, `
		select l.id, l.stay_id, l.mode, l.direction, l.charge_type, l.departure_id, coalesce(l.route_id, d.route_id) route_id,
			rt.name route_name, rt.minutes route_minutes, coalesce(sr.pickup_point, d.pickup_point, rt.place) place, sr.id run_id,
			case when l.departure_id is null then l.time when l.direction = 'in' then coalesce(sr.arrives_at, d.arrives_at)
				else coalesce(sr.leaves_at, d.leaves_at) end "time",
			l.flight_number, l.bags, l.note, l.ticked_at is not null ticked, `+stayColumns+`,
			sr.vehicle_id, v.name vehicle_name, v.registration vehicle_registration, v.seats vehicle_seats,
			dc.id driver_id, dc.name driver_name, dc.works_for driver_works_for
		from stay_transport_legs l
		join stays s on s.id = l.stay_id and s.property_id = l.property_id`+stayJoins+`
		left join transport_departures d on d.id = l.departure_id
		left join transport_routes rt on rt.id = coalesce(l.route_id, d.route_id)
		left join lateral (select x.* from transport_runs x where x.property_id = l.property_id and x.date = ?
			and (x.id = l.run_id or (l.departure_id is not null and x.departure_id = l.departure_id))
			order by (x.id = coalesce(l.run_id, 0)) desc, x.id limit 1) sr on true
		left join transport_vehicles v on v.id = sr.vehicle_id
		left join lateral (select c.* from transport_run_crew rc join transport_crew c on c.id = rc.crew_id
			where rc.run_id = sr.id and rc.in_charge) dc on true
		where l.property_id = ? and l.mode = ? and not s.test_booking and s.status in ('confirmed', 'checked_in', 'checked_out')
			and case when l.direction = 'in' then s.arrival_date else s.departure_date end = ?
		order by "time" nulls last, l.id`, day, propertyID, mode, day)
	if err != nil {
		return nil, err
	}
	for i := range rows {
		rows[i].ChargeLabel = rows[i].ChargeType.Label(mode)
		rows[i].RunKey = runKey(rows[i])
	}
	return rows, nil
}

// runKey groups a row: a boat row under its sailing ("run:12", or "dep:5" for an unstored first sailing),
// a charter or own boat under its charge type, and a road row under its van run ("" for no van yet).
func runKey(row LegRow) string {
	switch {
	case row.Mode == models.TransportBoat && row.ChargeType != models.ChargePerPerson:
		return string(row.ChargeType)
	case row.RunID != nil:
		return fmt.Sprintf("run:%d", *row.RunID)
	case row.Mode == models.TransportBoat && row.DepartureID != nil:
		return fmt.Sprintf("dep:%d", *row.DepartureID)
	default:
		return ""
	}
}

// NotSetRow is an overnight stay arriving or leaving on the date with no boat leg in that direction.
type NotSetRow struct {
	StayID    int64                     `json:"stay_id"`
	Reference string                    `json:"reference"`
	Direction models.TransportDirection `json:"direction"`
	Status    models.StayStatus         `json:"status"`
	Adults    int                       `json:"adults"`
	Children  int                       `json:"children"`
	Room      string                    `json:"room"`
	Guest     string                    `json:"guest"`
	Phone     *string                   `json:"phone"`
	Source    string                    `json:"source"`
}

func boatNotSet(ctx context.Context, propertyID int64, day date.Date) ([]NotSetRow, error) {
	return db.Select[NotSetRow](ctx, `
		select s.id stay_id, dirs.dir direction, `+stayColumns+`
		from stays s cross join (values ('in'), ('out')) dirs(dir)`+stayJoins+`
		where s.property_id = ? and s.stay_type <> 'day_use' and not s.test_booking
			and ((dirs.dir = 'in' and s.arrival_date = ? and s.status = 'confirmed')
				or (dirs.dir = 'out' and s.departure_date = ? and s.status in ('confirmed', 'checked_in')))
			and not exists (select from stay_transport_legs l where l.stay_id = s.id and l.mode = 'boat' and l.direction = dirs.dir)
		order by dirs.dir, room, s.id`, propertyID, day, day)
}
