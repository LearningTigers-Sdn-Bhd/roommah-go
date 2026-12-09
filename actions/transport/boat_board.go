package transport

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/models"
)

type CrewOnRun struct {
	Key      string  `json:"-"`
	ID       int64   `json:"id"`
	Name     string  `json:"name"`
	Phone    *string `json:"phone"`
	InCharge bool    `json:"in_charge"`
}

// Sailing is one boat on one date. A departure with no stored run is its unstored first sailing ("dep:5").
type Sailing struct {
	Key           string                    `json:"key"`
	RunID         *int64                    `json:"run_id"`
	DepartureID   *int64                    `json:"departure_id"`
	Direction     models.TransportDirection `json:"direction"`
	LeavesAt      string                    `json:"leaves_at"`
	ArrivesAt     string                    `json:"arrives_at"`
	Changed       bool                      `json:"changed"`
	Place         string                    `json:"place"`
	VehicleID     *int64                    `json:"vehicle_id"`
	VehicleName   *string                   `json:"vehicle_name"`
	Limit         *int                      `json:"limit"`
	Main          bool                      `json:"main"`
	Extra         bool                      `json:"extra"`
	Cancelled     bool                      `json:"cancelled"`
	RouteArchived bool                      `json:"route_archived"`
	Boats         int                       `json:"boats"`
	Crew          []CrewOnRun               `json:"crew"`
	Pax           int                       `json:"pax"`
}

// Sailings lists the boats of a date in time order: stored runs, then the unstored first sailing of every
// departure without one. The limit is the boat's seats, else the departure's or the route's.
func Sailings(ctx context.Context, propertyID int64, day date.Date) ([]Sailing, error) {
	sailings, err := db.Select[Sailing](ctx, `
		select 'run:' || r.id key, r.id run_id, r.departure_id, r.direction, coalesce(r.leaves_at, d.leaves_at) leaves_at,
			coalesce(r.arrives_at, d.arrives_at, '') arrives_at,
			r.departure_id is not null and (r.leaves_at is not null or r.arrives_at is not null) changed,
			coalesce(r.pickup_point, d.pickup_point, rt.place, '') place, r.vehicle_id, v.name vehicle_name,
			coalesce(v.seats, d.seats, rt.seats) "limit",
			r.departure_id is not null and r.id = min(r.id) over (partition by r.departure_id) main,
			r.departure_id is null extra, r.cancelled_at is not null cancelled, rt.archived_at is not null route_archived,
			case when r.departure_id is null then 1 else count(*) over (partition by r.departure_id) end boats
		from transport_runs r
		left join transport_departures d on d.id = r.departure_id
		left join transport_routes rt on rt.id = d.route_id
		left join transport_vehicles v on v.id = r.vehicle_id
		where r.property_id = ? and r.mode = 'boat' and r.kind = 'guests' and r.date = ?
		union all
		select 'dep:' || d.id, null, d.id, d.direction, d.leaves_at, d.arrives_at, false, coalesce(d.pickup_point, rt.place),
			v.id, v.name, coalesce(v.seats, d.seats, rt.seats), true, false, false, rt.archived_at is not null, 1
		from transport_departures d
		join transport_routes rt on rt.id = d.route_id and rt.mode = 'boat'
		left join transport_vehicles v on v.id = coalesce(d.default_vehicle_id, rt.default_vehicle_id)
		where d.property_id = ? and not exists (select from transport_runs x where x.departure_id = d.id and x.date = ?)
			and ((d.active and rt.active) or exists (select from stay_transport_legs l join stays s on s.id = l.stay_id
				where l.departure_id = d.id and s.status in ('confirmed', 'checked_in', 'checked_out')
					and case when l.direction = 'in' then s.arrival_date else s.departure_date end = ?))
		order by leaves_at, key`, propertyID, day, propertyID, day, day)
	if err != nil {
		return nil, err
	}
	crew, err := crewOfDate(ctx, propertyID, day)
	if err != nil {
		return nil, err
	}
	for i := range sailings {
		sailings[i].Crew = crewFor(crew, sailings[i].Key)
	}
	return sailings, nil
}

// crewOfDate is the crew of every run on the date ("run:12") and of every departure ("dep:5"), in charge first.
func crewOfDate(ctx context.Context, propertyID int64, day date.Date) ([]CrewOnRun, error) {
	return db.Select[CrewOnRun](ctx, `
		select 'run:' || rc.run_id key, c.id, c.name, c.phone, rc.in_charge
		from transport_run_crew rc join transport_runs r on r.id = rc.run_id join transport_crew c on c.id = rc.crew_id
		where r.property_id = ? and r.date = ?
		union all
		select 'dep:' || dc.departure_id, c.id, c.name, c.phone, dc.in_charge
		from transport_departure_crew dc join transport_crew c on c.id = dc.crew_id
		where c.property_id = ?
		order by in_charge desc, name`, propertyID, day, propertyID)
}

func crewFor(all []CrewOnRun, key string) []CrewOnRun {
	out := []CrewOnRun{}
	for _, member := range all {
		if member.Key == key {
			out = append(out, member)
		}
	}
	return out
}

// JobRow is a boat or van job with its vehicle and crew.
type JobRow struct {
	models.TransportRun
	VehicleName *string     `json:"vehicle_name"`
	Crew        []CrewOnRun `json:"crew"`
}

func jobsOfDate(ctx context.Context, propertyID int64, mode models.TransportMode, day date.Date) ([]JobRow, error) {
	jobs, err := db.Select[JobRow](ctx, `
		select r.*, v.name vehicle_name from transport_runs r left join transport_vehicles v on v.id = r.vehicle_id
		where r.property_id = ? and r.mode = ? and r.kind = 'job' and r.date = ? order by r.leaves_at, r.id`, propertyID, mode, day)
	if err != nil || len(jobs) == 0 {
		return []JobRow{}, err
	}
	crew, err := crewOfDate(ctx, propertyID, day)
	for i := range jobs {
		jobs[i].Crew = crewFor(crew, runKeyOf(jobs[i].ID))
	}
	return jobs, err
}

func runKeyOf(id int64) string { return "run:" + itoa(id) }

// BoatBoard is the Boat Trips board of one date.
type BoatBoard struct {
	Date     date.Date   `json:"date"`
	Sailings []Sailing   `json:"sailings"`
	Legs     []LegRow    `json:"legs"`
	NotSet   []NotSetRow `json:"not_set"`
	Jobs     []JobRow    `json:"jobs"`
}

// BoatBoardFor reads the board of a date: sailings with their pax, the guest rows, boat jobs and stays with no boat set.
func BoatBoardFor(ctx context.Context, prop *models.Property, day date.Date) (BoatBoard, error) {
	board := BoatBoard{Date: day}
	if err := requireMode(ctx, prop, models.TransportBoat); err != nil {
		return board, err
	}
	var err error
	if board.Sailings, err = Sailings(ctx, prop.ID, day); err != nil {
		return board, err
	}
	if board.Legs, err = legRows(ctx, prop.ID, models.TransportBoat, day); err != nil {
		return board, err
	}
	pax := map[string]int{}
	for _, leg := range board.Legs {
		pax[leg.RunKey] += leg.Adults + leg.Children
	}
	for i := range board.Sailings {
		board.Sailings[i].Pax = pax[board.Sailings[i].Key]
	}
	if board.NotSet, err = boatNotSet(ctx, prop.ID, day); err != nil {
		return board, err
	}
	board.Jobs, err = jobsOfDate(ctx, prop.ID, models.TransportBoat, day)
	return board, err
}

// HideGuests blanks lead guest names and phones for staff without guest access.
func (b *BoatBoard) HideGuests() {
	for i := range b.Legs {
		b.Legs[i].Guest, b.Legs[i].Phone = "", nil
	}
	for i := range b.NotSet {
		b.NotSet[i].Guest, b.NotSet[i].Phone = "", nil
	}
}
