package transport

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions/core"
	"app/models"
)

type SailingInput struct {
	RunID       *int64                    `json:"run_id"`
	DepartureID *int64                    `json:"departure_id"`
	Date        date.Date                 `json:"date"`
	Direction   models.TransportDirection `json:"direction"`
	LeavesAt    *string                   `json:"leaves_at"`
	ArrivesAt   *string                   `json:"arrives_at"`
	PickupPoint *string                   `json:"pickup_point"`
	VehicleID   *int64                    `json:"vehicle_id"`
	Crew        CrewPick                  `json:"crew"`
}

func openDate(prop *models.Property, day date.Date) error {
	if day.IsZero() {
		return refuse("date", "date", "Choose a date.")
	}
	if day.Before(prop.BusinessDate) {
		return refuse("date_closed", "date", "Past dates are read only.")
	}
	return nil
}

// SaveSailing sets the boat, crew and times of a sailing. The first change of a departure's date stores its first sailing.
func SaveSailing(ctx context.Context, prop *models.Property, actor *models.User, input SailingInput) (models.TransportRun, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (models.TransportRun, error) {
		if err := requireMode(ctx, prop, models.TransportBoat); err != nil {
			return models.TransportRun{}, err
		}
		if err := lockDispatch(ctx, prop.ID, models.TransportBoat); err != nil {
			return models.TransportRun{}, err
		}
		run, err := sailingToChange(ctx, prop, input)
		if err != nil {
			return run, err
		}
		if err := openDate(prop, run.Date); err != nil {
			return run, err
		}
		if run.CancelledAt != nil {
			return run, refuse("departure_cancelled", "sailing", "Restore this departure before editing its sailings.")
		}
		if err := applySailingFields(ctx, prop.ID, &run, input); err != nil {
			return run, err
		}
		if err := model.Save(ctx, &run); err != nil {
			return run, err
		}
		if err := syncCrew(ctx, prop.ID, "transport_run_crew", "run_id", run.ID, input.Crew); err != nil {
			return run, err
		}
		return run, core.LogActivity(ctx, &prop.ID, actor, "boat_sailing.saved", "boat_sailing", run.ID, map[string]any{"date": run.Date.String()})
	})
}

func sailingToChange(ctx context.Context, prop *models.Property, input SailingInput) (models.TransportRun, error) {
	if input.RunID != nil {
		return lockSailing(ctx, prop.ID, *input.RunID)
	}
	if input.DepartureID == nil {
		return models.TransportRun{}, ErrNotFound
	}
	if err := openDate(prop, input.Date); err != nil {
		return models.TransportRun{}, err
	}
	return storeMainSailing(ctx, prop.ID, *input.DepartureID, input.Date)
}

func applySailingFields(ctx context.Context, propertyID int64, run *models.TransportRun, input SailingInput) error {
	if ok, err := vehicleFits(ctx, propertyID, models.TransportBoat, input.VehicleID, run.VehicleID); err != nil || !ok {
		return orRefuse(err, "boat_unavailable", "vehicle_id", "Pick an available boat.")
	}
	if err := checkCrew(ctx, propertyID, input.Crew, crewOf(ctx, run.ID)); err != nil {
		return err
	}
	leaves, okLeaves := clock(input.LeavesAt)
	arrives, okArrives := clock(input.ArrivesAt)
	if !okLeaves || !okArrives {
		return refuse("times", "leaves_at", "Enter Leaves and Arrives as HH:MM.")
	}
	if run.DepartureID == nil && (leaves == nil || arrives == nil) {
		return refuse("times", "leaves_at", "An extra trip needs Leaves and Arrives.")
	}
	if err := checkSailingTimes(ctx, propertyID, run.DepartureID, leaves, arrives); err != nil {
		return err
	}
	run.LeavesAt, run.ArrivesAt, run.VehicleID = leaves, arrives, input.VehicleID
	if run.DepartureID == nil {
		place, ok := trimmed(input.PickupPoint, 150)
		if !ok {
			return refuse("pickup_point", "pickup_point", "Enter a pick-up point of at most 150 characters.")
		}
		run.PickupPoint = place
	}
	return nil
}

func lockSailing(ctx context.Context, propertyID, runID int64) (models.TransportRun, error) {
	run, err := db.SelectOne[models.TransportRun](ctx, `select * from transport_runs
		where property_id = ? and id = ? and mode = 'boat' and kind = 'guests' for update`, propertyID, runID)
	if db.IsNotFound(err) {
		return run, ErrNotFound
	}
	return run, err
}

func lockBoatDeparture(ctx context.Context, propertyID, departureID int64) (models.TransportDeparture, error) {
	dep, err := db.SelectOne[models.TransportDeparture](ctx, `select d.* from transport_departures d
		join transport_routes r on r.property_id = d.property_id and r.id = d.route_id and r.mode = 'boat'
		where d.property_id = ? and d.id = ? and r.archived_at is null for update of d`, propertyID, departureID)
	if db.IsNotFound(err) {
		return dep, ErrNotFound
	}
	return dep, err
}

// storeMainSailing returns the departure's first stored sailing of the date, storing it from the timetable when there is none.
func storeMainSailing(ctx context.Context, propertyID, departureID int64, day date.Date) (models.TransportRun, error) {
	dep, err := lockBoatDeparture(ctx, propertyID, departureID)
	if err != nil {
		return models.TransportRun{}, err
	}
	run, err := db.SelectOne[models.TransportRun](ctx, `select * from transport_runs where departure_id = ? and date = ? order by id limit 1 for update`, dep.ID, day)
	if !db.IsNotFound(err) {
		return run, err
	}
	vehicleID, err := db.SelectOne[*int64](ctx, "select coalesce(?::bigint, default_vehicle_id) from transport_routes where id = ?", dep.DefaultVehicleID, dep.RouteID)
	if err != nil {
		return run, err
	}
	run = models.TransportRun{PropertyID: propertyID, Mode: models.TransportBoat, Date: day, Kind: models.RunGuests,
		Direction: &dep.Direction, DepartureID: &dep.ID, VehicleID: vehicleID}
	if err := model.Create(ctx, &run); err != nil {
		return run, err
	}
	_, err = db.Exec(ctx, `insert into transport_run_crew (property_id, run_id, crew_id, in_charge)
		select property_id, ?, crew_id, in_charge from transport_departure_crew where property_id = ? and departure_id = ?`, run.ID, propertyID, dep.ID)
	return run, err
}

// AddSailing adds another boat to a departure on a date, or an extra trip that is not on the timetable.
func AddSailing(ctx context.Context, prop *models.Property, actor *models.User, input SailingInput) (models.TransportRun, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (models.TransportRun, error) {
		run := models.TransportRun{PropertyID: prop.ID, Mode: models.TransportBoat, Date: input.Date, Kind: models.RunGuests}
		if err := requireMode(ctx, prop, models.TransportBoat); err != nil {
			return run, err
		}
		if err := openDate(prop, input.Date); err != nil {
			return run, err
		}
		if err := lockDispatch(ctx, prop.ID, models.TransportBoat); err != nil {
			return run, err
		}
		event := "boat_sailing.extra_added"
		if input.DepartureID != nil {
			main, err := storeMainSailing(ctx, prop.ID, *input.DepartureID, input.Date)
			if err != nil {
				return run, err
			}
			if main.CancelledAt != nil {
				return run, refuse("departure_cancelled", "sailing", "Restore this departure before adding a boat.")
			}
			run.DepartureID, run.Direction, event = main.DepartureID, main.Direction, "boat_sailing.boat_added"
		} else if !input.Direction.Valid() {
			return run, refuse("direction", "direction", "Pick Boat in or Boat out.")
		} else {
			run.Direction = &input.Direction
		}
		if err := applySailingFields(ctx, prop.ID, &run, input); err != nil {
			return run, err
		}
		if err := model.Create(ctx, &run); err != nil {
			return run, err
		}
		if err := syncCrew(ctx, prop.ID, "transport_run_crew", "run_id", run.ID, input.Crew); err != nil {
			return run, err
		}
		return run, core.LogActivity(ctx, &prop.ID, actor, event, "boat_sailing", run.ID, map[string]any{"date": run.Date.String()})
	})
}
