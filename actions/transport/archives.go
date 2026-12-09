package transport

import (
	"context"

	"go.laravel.com/db"

	"app/actions/core"
	"app/models"
)

func ArchiveRoute(ctx context.Context, prop *models.Property, actor *models.User, id int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		route, err := FindRoute(ctx, prop, id)
		if err != nil {
			return err
		}
		if err := lockDispatch(ctx, prop.ID, route.Mode); err != nil {
			return err
		}
		used, err := db.SelectOne[bool](ctx, `
			select exists(select 1 from transport_departures where property_id = ? and route_id = ? and active)
			or exists(select 1 from stay_transport_legs l
				join stays s on s.property_id = l.property_id and s.id = l.stay_id
				left join transport_departures d on d.property_id = l.property_id and d.id = l.departure_id
				where l.property_id = ? and (l.route_id = ? or d.route_id = ?) and s.status in ('confirmed', 'checked_in'))`,
			prop.ID, id, prop.ID, id, id)
		if err != nil {
			return err
		}
		if used {
			return refuse("route_in_use", "archive", "Turn off its departures and move any open trips before archiving this route.")
		}
		return archiveTransportSetting(ctx, prop.ID, actor, "transport_routes", "transport_route", id)
	})
}

func ArchiveVehicle(ctx context.Context, prop *models.Property, actor *models.User, id int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		mode, err := db.SelectOne[models.TransportMode](ctx, "select mode from transport_vehicles where property_id = ? and id = ? and archived_at is null", prop.ID, id)
		if err != nil {
			return archiveNotFound(err)
		}
		if err := requireMode(ctx, prop, mode); err != nil {
			return err
		}
		if err := lockDispatch(ctx, prop.ID, mode); err != nil {
			return err
		}
		used, err := db.SelectOne[bool](ctx, `select exists(select 1 from transport_runs where property_id = ? and vehicle_id = ?
			and date >= ? and cancelled_at is null)`, prop.ID, id, prop.BusinessDate)
		if err != nil {
			return err
		}
		if used {
			return refuse("vehicle_in_use", "archive", "Move its upcoming trips to another vehicle before archiving it.")
		}
		if err := archiveTransportSetting(ctx, prop.ID, actor, "transport_vehicles", "transport_vehicle", id); err != nil {
			return err
		}
		for _, table := range []string{"transport_routes", "transport_departures"} {
			if _, err := db.Exec(ctx, "update "+table+" set default_vehicle_id = null, updated_at = now() where property_id = ? and default_vehicle_id = ?", prop.ID, id); err != nil {
				return err
			}
		}
		return nil
	})
}

func ArchiveCrewMember(ctx context.Context, prop *models.Property, actor *models.User, id int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		for _, mode := range []models.TransportMode{models.TransportBoat, models.TransportRoad} {
			if err := lockDispatch(ctx, prop.ID, mode); err != nil {
				return err
			}
		}
		used, err := db.SelectOne[bool](ctx, `select exists(select 1 from transport_run_crew rc
			join transport_runs r on r.property_id = rc.property_id and r.id = rc.run_id
			where rc.property_id = ? and rc.crew_id = ? and r.date >= ? and r.cancelled_at is null)`, prop.ID, id, prop.BusinessDate)
		if err != nil {
			return err
		}
		if used {
			return refuse("crew_in_use", "archive", "Move their upcoming trips to another crew member before archiving them.")
		}
		if err := archiveTransportSetting(ctx, prop.ID, actor, "transport_crew", "transport_crew", id); err != nil {
			return err
		}
		_, err = db.Exec(ctx, "delete from transport_departure_crew where property_id = ? and crew_id = ?", prop.ID, id)
		return err
	})
}

func archiveTransportSetting(ctx context.Context, propertyID int64, actor *models.User, table, subject string, id int64) error {
	name, err := db.SelectOne[string](ctx, "update "+table+" set active = false, archived_at = now(), updated_at = now() where property_id = ? and id = ? and archived_at is null returning name",
		propertyID, id)
	if err != nil {
		return archiveNotFound(err)
	}
	return core.LogActivity(ctx, &propertyID, actor, subject+".archived", subject, id, map[string]any{"name": name})
}

func archiveNotFound(err error) error {
	if db.IsNotFound(err) {
		return ErrNotFound
	}
	return err
}
