package transport

import (
	"context"
	"fmt"
	"regexp"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/models"
)

var flightPattern = regexp.MustCompile(`^[A-Z0-9 ]{1,10}$`)

// planLeg checks the input against the mode and returns the leg row to save.
func planLeg(ctx context.Context, prop *models.Property, stay models.Stay, mode models.TransportMode, dir models.TransportDirection, input LegInput, old models.StayTransportLeg, exists bool) (models.StayTransportLeg, error) {
	next := old
	if !exists {
		next = models.StayTransportLeg{PropertyID: prop.ID, StayID: stay.ID, Mode: mode, Direction: dir}
	}
	next.ChargeType = input.ChargeType
	note, ok := trimmed(input.Note, 255)
	if !ok {
		return next, refuse("note", "note", "Enter a note of at most 255 characters.")
	}
	if mode == models.TransportRoad {
		next.Note = note
		return planRoad(ctx, prop.ID, next, old, input)
	}
	if input.ChargeType == models.ChargePerPerson && input.Note == nil {
		note = old.Note
	}
	next.Note = note
	return planBoat(ctx, prop.ID, stay, next, old, input)
}

func planRoad(ctx context.Context, propertyID int64, next, old models.StayTransportLeg, input LegInput) (models.StayTransportLeg, error) {
	if err := checkRoute(ctx, propertyID, models.TransportRoad, input.RouteID, old.RouteID, true); err != nil {
		return next, err
	}
	at, ok := clock(input.Time)
	if at == nil || !ok {
		return next, refuse("time_required", "time", "Enter the pick-up time as HH:MM.")
	}
	var flight *string
	if input.FlightNumber != nil && strings.TrimSpace(*input.FlightNumber) != "" {
		value := strings.ToUpper(strings.Join(strings.Fields(*input.FlightNumber), " "))
		if !flightPattern.MatchString(value) {
			return next, refuse("flight", "flight_number", "Enter a flight number of letters, digits and spaces, at most 10.")
		}
		flight = &value
	}
	if input.Bags != nil && (*input.Bags < 0 || *input.Bags > 99) {
		return next, refuse("bags", "bags", "Enter bags from 0 to 99.")
	}
	next.RouteID, next.DepartureID, next.Time, next.FlightNumber, next.Bags = input.RouteID, nil, at, flight, input.Bags
	return next, nil
}

func planBoat(ctx context.Context, propertyID int64, stay models.Stay, next, old models.StayTransportLeg, input LegInput) (models.StayTransportLeg, error) {
	next.FlightNumber, next.Bags = nil, nil
	if input.ChargeType == models.ChargePerPerson {
		return planScheduled(ctx, propertyID, stay, next, old, input)
	}
	at, ok := clock(input.Time)
	if at == nil || !ok {
		return next, refuse("time_required", "time", "Enter the boat time as HH:MM.")
	}
	next.Time, next.DepartureID, next.RunID, next.RouteID = at, nil, nil, nil
	if input.ChargeType == models.ChargeOwn {
		return next, nil
	}
	routeID := input.RouteID
	if routeID == nil {
		picked, err := onlyCharterRoute(ctx, propertyID, next.Direction)
		if err != nil {
			return next, err
		}
		routeID = picked
	}
	if err := checkRoute(ctx, propertyID, models.TransportBoat, routeID, old.RouteID, false); err != nil {
		return next, err
	}
	next.RouteID = routeID
	return next, nil
}

func planScheduled(ctx context.Context, propertyID int64, stay models.Stay, next, old models.StayTransportLeg, input LegInput) (models.StayTransportLeg, error) {
	if input.DepartureID == nil {
		return next, refuse("departure_not_found", "departure_id", "Pick an available boat.")
	}
	dep, err := db.SelectOne[models.TransportDeparture](ctx, `
		select d.* from transport_departures d join transport_routes r on r.id = d.route_id and r.property_id = d.property_id
		where d.property_id = ? and d.id = ? and d.direction = ? and r.mode = 'boat'
			and ((d.active and r.active) or d.id = ?)`, propertyID, *input.DepartureID, next.Direction, old.DepartureID)
	if db.IsNotFound(err) {
		return next, refuse("departure_not_found", "departure_id", "Pick an available boat.")
	}
	if err != nil {
		return next, err
	}
	day := legDate(stay, next.Direction)
	cancelled, err := db.SelectOne[bool](ctx, "select exists (select from transport_runs where departure_id = ? and date = ? and cancelled_at is not null)", dep.ID, day)
	if err != nil {
		return next, err
	}
	if cancelled {
		return next, refuse("departure_cancelled", "departure_id", fmt.Sprintf("The %s %s does not run on %s.",
			dep.LeavesAt, lowerFirst(dep.Direction.Label(models.TransportBoat)), day.Format("2 Jan")))
	}
	runID := old.RunID
	if !sameID(old.DepartureID, &dep.ID) {
		runID = nil
	}
	if input.RunID != nil {
		if runID, err = sailingOfDeparture(ctx, propertyID, dep.ID, day, *input.RunID); err != nil {
			return next, err
		}
	}
	next.DepartureID, next.RunID, next.RouteID, next.Time = &dep.ID, runID, nil, nil
	return next, nil
}

// sailingOfDeparture checks a running boat of the departure on the date. The main sailing is stored as nil.
func sailingOfDeparture(ctx context.Context, propertyID, departureID int64, day date.Date, runID int64) (*int64, error) {
	type row struct {
		ID   int64
		Main bool
	}
	found, err := db.SelectOne[row](ctx, `
		select r.id, r.id = (select min(m.id) from transport_runs m where m.departure_id = r.departure_id and m.date = r.date) main
		from transport_runs r where r.property_id = ? and r.id = ? and r.departure_id = ? and r.date = ?
			and r.kind = 'guests' and r.cancelled_at is null`, propertyID, runID, departureID, day)
	if db.IsNotFound(err) {
		return nil, refuse("boat_not_found", "run_id", "Pick a boat of this departure on the date.")
	}
	if err != nil || found.Main {
		return nil, err
	}
	return &found.ID, nil
}

func checkRoute(ctx context.Context, propertyID int64, mode models.TransportMode, id, current *int64, required bool) error {
	if id == nil {
		if required {
			return refuse("route_not_found", "route_id", "Pick an available route.")
		}
		return nil
	}
	ok, err := db.SelectOne[bool](ctx, `select exists (select from transport_routes where property_id = ? and id = ? and mode = ?
		and (active or id = ?))`, propertyID, *id, mode, current)
	if err != nil || !ok {
		return orRefuse(err, "route_not_found", "route_id", "Pick an available route.")
	}
	return nil
}

// onlyCharterRoute picks the boat route for a charter: the only active one, else the only one serving the direction.
func onlyCharterRoute(ctx context.Context, propertyID int64, dir models.TransportDirection) (*int64, error) {
	ids, err := db.Select[int64](ctx, "select id from transport_routes where property_id = ? and mode = 'boat' and active order by id", propertyID)
	if err != nil || len(ids) <= 1 {
		if len(ids) == 1 {
			return &ids[0], err
		}
		return nil, err
	}
	serving, err := db.Select[int64](ctx, `select distinct r.id from transport_routes r join transport_departures d on d.route_id = r.id
		where r.property_id = ? and r.mode = 'boat' and r.active and d.active and d.direction = ?`, propertyID, dir)
	if err != nil || len(serving) != 1 {
		return nil, err
	}
	return &serving[0], nil
}

type placeTime struct {
	LeavesAt string
	Place    string
}

// legDescription is the activity line: "Boat in: Scheduled boat 09:00 (Kuala Besut jetty)." or "Transfer in: Shared, Airport to hotel at 10:30."
func legDescription(ctx context.Context, leg models.StayTransportLeg) (string, error) {
	head := leg.Direction.Label(leg.Mode) + ": " + leg.ChargeType.Label(leg.Mode)
	if leg.DepartureID != nil {
		row, err := db.SelectOne[placeTime](ctx, `
			select d.leaves_at, coalesce(d.pickup_point, r.place) place from transport_departures d
			join transport_routes r on r.id = d.route_id where d.id = ?`, *leg.DepartureID)
		return fmt.Sprintf("%s %s (%s).", head, row.LeavesAt, row.Place), err
	}
	if leg.Mode == models.TransportRoad && leg.RouteID != nil {
		name, err := db.SelectOne[string](ctx, "select name from transport_routes where id = ?", *leg.RouteID)
		return fmt.Sprintf("%s, %s at %s.", head, name, deref(leg.Time)), err
	}
	return fmt.Sprintf("%s %s.", head, deref(leg.Time)), nil
}
