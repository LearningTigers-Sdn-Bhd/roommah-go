package transport

import (
	"context"
	"strings"

	"go.laravel.com/db"

	"app/models"
)

type RouteInput struct {
	Mode                  models.TransportMode `json:"mode"`
	Name                  string               `json:"name"`
	Place                 string               `json:"place"`
	Minutes               *int                 `json:"minutes"`
	Seats                 *int                 `json:"seats"`
	PerPersonChargeItemID *int64               `json:"per_person_charge_item_id"`
	PrivateChargeItemID   *int64               `json:"private_charge_item_id"`
	DefaultVehicleID      *int64               `json:"default_vehicle_id"`
	Active                *bool                `json:"active"`
}

// RouteRow is a route with the names the list shows.
type RouteRow struct {
	models.TransportRoute
	PerPersonFare   *string `json:"per_person_fare"`
	PerPersonAmount *string `json:"per_person_amount"`
	PrivateFare     *string `json:"private_fare"`
	PrivateAmount   *string `json:"private_amount"`
	VehicleName     *string `json:"vehicle_name"`
	Departures      int     `json:"departures"`
}

// Routes lists the routes of the given modes, by mode, then name.
func Routes(ctx context.Context, propertyID int64, modes []models.TransportMode) ([]RouteRow, error) {
	return db.Select[RouteRow](ctx, `
		select r.*, pp.name per_person_fare, pp.default_amount::text per_person_amount,
			pr.name private_fare, pr.default_amount::text private_amount, v.name vehicle_name,
			(select count(*) from transport_departures d where d.route_id = r.id) departures
		from transport_routes r
		left join charge_items pp on pp.id = r.per_person_charge_item_id
		left join charge_items pr on pr.id = r.private_charge_item_id
		left join transport_vehicles v on v.id = r.default_vehicle_id
		where r.property_id = ? and r.archived_at is null and r.mode = any(?)
		order by r.mode = 'road', lower(r.name), r.id`, propertyID, modeStrings(modes))
}

// FindRoute returns a route of a mode the property uses, or ErrNotFound.
func FindRoute(ctx context.Context, prop *models.Property, id int64) (models.TransportRoute, error) {
	route, err := db.SelectOne[models.TransportRoute](ctx, "select * from transport_routes where property_id = ? and id = ? and archived_at is null", prop.ID, id)
	if db.IsNotFound(err) {
		return route, ErrNotFound
	}
	if err != nil {
		return route, err
	}
	return route, requireMode(ctx, prop, route.Mode)
}

// SaveRoute adds a route (id 0) or changes one. The mode is set once.
func SaveRoute(ctx context.Context, prop *models.Property, actor *models.User, id int64, input RouteInput) (models.TransportRoute, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (models.TransportRoute, error) {
		route := models.TransportRoute{PropertyID: prop.ID, Mode: input.Mode, Active: true}
		if id > 0 {
			found, err := FindRoute(ctx, prop, id)
			if err != nil {
				return route, err
			}
			route = found
		} else if err := requireMode(ctx, prop, route.Mode); err != nil {
			return route, err
		}
		if err := lockDispatch(ctx, prop.ID, route.Mode); err != nil {
			return route, err
		}
		if id > 0 {
			var err error
			route, err = FindRoute(ctx, prop, id)
			if err != nil {
				return route, err
			}
		}
		if err := checkRouteInput(ctx, prop.ID, route, input); err != nil {
			return route, err
		}
		route.Name, route.Place = strings.TrimSpace(input.Name), strings.TrimSpace(input.Place)
		route.Minutes, route.Seats = input.Minutes, input.Seats
		route.PerPersonChargeItemID, route.PrivateChargeItemID = input.PerPersonChargeItemID, input.PrivateChargeItemID
		route.DefaultVehicleID = input.DefaultVehicleID
		if input.Active != nil {
			route.Active = *input.Active
		}
		if err := saveUnique(ctx, &route, id == 0, "name", "A route of this mode already has this name."); err != nil {
			return route, err
		}
		return route, logSaved(ctx, prop, actor, "transport_route", route.ID, id == 0, map[string]any{"name": route.Name, "mode": route.Mode})
	})
}

func checkRouteInput(ctx context.Context, propertyID int64, route models.TransportRoute, input RouteInput) error {
	if input.Minutes != nil && (*input.Minutes < 1 || *input.Minutes > 1440) {
		return refuse("minutes", "minutes", "Enter minutes from 1 to 1440.")
	}
	if input.Seats != nil && (*input.Seats < 1 || *input.Seats > 9999) {
		return refuse("seats", "seats", "Enter seats from 1 to 9999, or leave it empty for no limit.")
	}
	if ok, err := fareFits(ctx, propertyID, input.PerPersonChargeItemID, models.ChargingPerGuest, route.PerPersonChargeItemID); err != nil || !ok {
		return orRefuse(err, "fare", "per_person_charge_item_id", "Pick an available fare charged per guest.")
	}
	if ok, err := fareFits(ctx, propertyID, input.PrivateChargeItemID, models.ChargingPerItem, route.PrivateChargeItemID); err != nil || !ok {
		return orRefuse(err, "fare", "private_charge_item_id", "Pick an available fare charged once per trip.")
	}
	if ok, err := vehicleFits(ctx, propertyID, route.Mode, input.DefaultVehicleID, route.DefaultVehicleID); err != nil || !ok {
		return orRefuse(err, "vehicle", "default_vehicle_id", "Pick an available vehicle of this mode.")
	}
	return nil
}

func orRefuse(err error, code, field, message string) error {
	if err != nil {
		return err
	}
	return refuse(code, field, message)
}

// vehicleFits reports whether a vehicle is an available one of the mode. The row's current vehicle always fits.
func vehicleFits(ctx context.Context, propertyID int64, mode models.TransportMode, id, current *int64) (bool, error) {
	if id == nil || (current != nil && *current == *id) {
		return true, nil
	}
	return db.SelectOne[bool](ctx, "select exists (select from transport_vehicles where property_id = ? and id = ? and mode = ? and active)", propertyID, *id, mode)
}
