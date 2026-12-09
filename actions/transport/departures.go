package transport

import (
	"context"
	"fmt"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions/core"
	"app/models"
)

type CrewPick struct {
	InChargeID   *int64  `json:"in_charge_id"`
	AssistantIDs []int64 `json:"assistant_ids"`
}

type DepartureInput struct {
	Direction        models.TransportDirection `json:"direction"`
	LeavesAt         string                    `json:"leaves_at"`
	ArrivesAt        string                    `json:"arrives_at"`
	PickupPoint      *string                   `json:"pickup_point"`
	Seats            *int                      `json:"seats"`
	ChargeItemID     *int64                    `json:"charge_item_id"`
	DefaultVehicleID *int64                    `json:"default_vehicle_id"`
	Crew             CrewPick                  `json:"crew"`
	Active           *bool                     `json:"active"`
}

// DepartureRow is a departure with its default crew and the counts its menu needs.
type DepartureRow struct {
	models.TransportDeparture
	FareName    *string `json:"fare_name"`
	VehicleName *string `json:"vehicle_name"`
	InChargeID  *int64  `json:"in_charge_id"`
	Assistants  []int64 `json:"assistant_ids"`
	Legs        int     `json:"legs"`
	Runs        int     `json:"runs"`
}

// Departures lists a route's departures by direction and leave time.
func Departures(ctx context.Context, propertyID, routeID int64) ([]DepartureRow, error) {
	return db.Select[DepartureRow](ctx, `
		select d.*, f.name fare_name, v.name vehicle_name,
			(select c.crew_id from transport_departure_crew c where c.departure_id = d.id and c.in_charge) in_charge_id,
			coalesce(array(select c.crew_id from transport_departure_crew c where c.departure_id = d.id and not c.in_charge order by c.crew_id), '{}') assistants,
			(select count(*) from stay_transport_legs l where l.departure_id = d.id) legs,
			(select count(*) from transport_runs r where r.departure_id = d.id) runs
		from transport_departures d
		left join charge_items f on f.id = d.charge_item_id
		left join transport_vehicles v on v.id = d.default_vehicle_id
		where d.property_id = ? and d.route_id = ?
		order by d.direction, d.leaves_at, d.id`, propertyID, routeID)
}

// SaveDeparture adds a departure to a boat route (id 0) or changes one.
func SaveDeparture(ctx context.Context, prop *models.Property, actor *models.User, routeID, id int64, input DepartureInput) (models.TransportDeparture, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (models.TransportDeparture, error) {
		if err := lockDispatch(ctx, prop.ID, models.TransportBoat); err != nil {
			return models.TransportDeparture{}, err
		}
		route, err := FindRoute(ctx, prop, routeID)
		if err != nil || route.Mode != models.TransportBoat {
			return models.TransportDeparture{}, orNotFound(err)
		}
		dep := models.TransportDeparture{PropertyID: prop.ID, RouteID: route.ID, Direction: input.Direction, Active: true}
		if id > 0 {
			if dep, err = lockDeparture(ctx, prop.ID, routeID, id); err != nil {
				return dep, err
			}
		}
		if err := checkDepartureInput(ctx, prop.ID, dep, input); err != nil {
			return dep, err
		}
		leaves, _ := clock(&input.LeavesAt)
		arrives, _ := clock(&input.ArrivesAt)
		dep.Direction, dep.LeavesAt, dep.ArrivesAt = input.Direction, *leaves, *arrives
		dep.PickupPoint, _ = trimmed(input.PickupPoint, 150)
		dep.Seats, dep.ChargeItemID, dep.DefaultVehicleID = input.Seats, input.ChargeItemID, input.DefaultVehicleID
		if input.Active != nil {
			dep.Active = *input.Active
		}
		if err := checkDepartureActive(ctx, prop.ID, route, dep); err != nil {
			return dep, err
		}
		message := fmt.Sprintf("A %s already leaves at %s.", lowerFirst(dep.Direction.Label(models.TransportBoat)), dep.LeavesAt)
		if err := saveUnique(ctx, &dep, id == 0, "leaves_at", message); err != nil {
			return dep, err
		}
		if err := syncCrew(ctx, prop.ID, "transport_departure_crew", "departure_id", dep.ID, input.Crew); err != nil {
			return dep, err
		}
		return dep, logSaved(ctx, prop, actor, "boat_departure", dep.ID, id == 0, map[string]any{"leaves_at": dep.LeavesAt, "direction": dep.Direction})
	})
}

func lockDeparture(ctx context.Context, propertyID, routeID, id int64) (models.TransportDeparture, error) {
	dep, err := db.SelectOne[models.TransportDeparture](ctx, "select * from transport_departures where property_id = ? and route_id = ? and id = ? for update", propertyID, routeID, id)
	if db.IsNotFound(err) {
		return dep, ErrNotFound
	}
	return dep, err
}

func checkDepartureInput(ctx context.Context, propertyID int64, dep models.TransportDeparture, input DepartureInput) error {
	if !input.Direction.Valid() {
		return refuse("direction", "direction", "Pick Boat in or Boat out.")
	}
	leaves, okLeaves := clock(&input.LeavesAt)
	arrives, okArrives := clock(&input.ArrivesAt)
	if leaves == nil || arrives == nil || !okLeaves || !okArrives {
		return refuse("times", "leaves_at", "Enter Leaves and Arrives as HH:MM.")
	}
	if *arrives <= *leaves {
		return refuse("times", "arrives_at", "Arrives must be after Leaves.")
	}
	if _, ok := trimmed(input.PickupPoint, 150); !ok {
		return refuse("pickup_point", "pickup_point", "Enter a pick-up point of at most 150 characters.")
	}
	if input.Seats != nil && (*input.Seats < 1 || *input.Seats > 9999) {
		return refuse("seats", "seats", "Enter seats from 1 to 9999, or leave it empty to use the route's.")
	}
	if dep.ID > 0 && dep.Direction != input.Direction {
		for _, table := range []string{"stay_transport_legs", "transport_runs"} {
			if used, err := departureUsed(ctx, dep.ID, table); err != nil || used {
				return orRefuse(err, "departure_in_use", "direction", "Bookings or sailings use this departure, so its direction cannot change.")
			}
		}
	}
	if ok, err := fareFits(ctx, propertyID, input.ChargeItemID, models.ChargingPerGuest, dep.ChargeItemID); err != nil || !ok {
		return orRefuse(err, "fare", "charge_item_id", "Pick an available fare charged per guest.")
	}
	if ok, err := vehicleFits(ctx, propertyID, models.TransportBoat, input.DefaultVehicleID, dep.DefaultVehicleID); err != nil || !ok {
		return orRefuse(err, "vehicle", "default_vehicle_id", "Pick an available boat.")
	}
	current, err := db.Select[int64](ctx, "select crew_id from transport_departure_crew where property_id = ? and departure_id = ?", propertyID, dep.ID)
	if err != nil {
		return err
	}
	return checkCrew(ctx, propertyID, input.Crew, current)
}

func checkDepartureActive(ctx context.Context, propertyID int64, route models.TransportRoute, dep models.TransportDeparture) error {
	fareID := dep.ChargeItemID
	if fareID == nil {
		fareID = route.PerPersonChargeItemID
	}
	if !dep.Active || fareID == nil {
		return nil
	}
	item, err := model.Query[models.ChargeItem]().WhereEq("property_id", propertyID).WhereEq("id", *fareID).First(ctx)
	if err != nil || item.Active {
		return err
	}
	return refuse("fare_off", "active", fmt.Sprintf("Turn the fare %s on first.", item.Name))
}

// DeleteDeparture deletes a departure that no leg and no run has used. Otherwise staff turn it off.
func DeleteDeparture(ctx context.Context, prop *models.Property, actor *models.User, routeID, id int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := lockDispatch(ctx, prop.ID, models.TransportBoat); err != nil {
			return err
		}
		if _, err := FindRoute(ctx, prop, routeID); err != nil {
			return err
		}
		dep, err := lockDeparture(ctx, prop.ID, routeID, id)
		if err != nil {
			return err
		}
		if used, err := departureUsed(ctx, dep.ID, "stay_transport_legs"); err != nil || used {
			return orRefuse(err, "departure_in_use", "departure", "Bookings use this departure. Turn it off instead.")
		}
		if used, err := departureUsed(ctx, dep.ID, "transport_runs"); err != nil || used {
			return orRefuse(err, "departure_has_sailings", "departure", "This departure has sailings on the board. Turn it off instead.")
		}
		if _, err := db.Exec(ctx, "delete from transport_departures where property_id = ? and id = ?", prop.ID, dep.ID); err != nil {
			return err
		}
		return core.LogActivity(ctx, &prop.ID, actor, "boat_departure.deleted", "boat_departure", dep.ID, map[string]any{"leaves_at": dep.LeavesAt})
	})
}

func departureUsed(ctx context.Context, departureID int64, table string) (bool, error) {
	return db.SelectOne[bool](ctx, "select exists (select from "+table+" where departure_id = ?)", departureID)
}

func orNotFound(err error) error {
	if err == nil {
		return ErrNotFound
	}
	return err
}

func lowerFirst(s string) string {
	if s == "" {
		return s
	}
	return string(s[0]+'a'-'A') + s[1:]
}
