package transport

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions/core"
	"app/models"
)

type VanInput struct {
	LegIDs    []int64 `json:"leg_ids"`
	VehicleID *int64  `json:"vehicle_id"`
	DriverID  *int64  `json:"driver_id"`
	Time      *string `json:"time"`
}

// PutOnVan puts road legs on one vehicle and driver, optionally at a new pick-up time. One refusal saves nothing.
func PutOnVan(ctx context.Context, prop *models.Property, actor *models.User, input VanInput) error {
	if err := requireMode(ctx, prop, models.TransportRoad); err != nil {
		return err
	}
	at, ok := clock(input.Time)
	if !ok {
		return refuse("time", "time", "Enter the pick-up time as HH:MM.")
	}
	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := lockDispatch(ctx, prop.ID, models.TransportRoad); err != nil {
			return err
		}
		if ok, err := vehicleFits(ctx, prop.ID, models.TransportRoad, input.VehicleID, nil); err != nil || !ok {
			return orRefuse(err, "vehicle", "vehicle_id", "Pick an available van.")
		}
		if err := checkCrew(ctx, prop.ID, CrewPick{InChargeID: input.DriverID}, nil); err != nil {
			if _, refusal := err.(*Refusal); refusal {
				return refuse("driver", "driver_id", "Pick an available driver.")
			}
			return err
		}
		legs, err := db.Select[models.StayTransportLeg](ctx, `select * from stay_transport_legs
			where property_id = ? and mode = 'road' and id = any(?) order by stay_id, id`, prop.ID, uniqueIDs(input.LegIDs))
		if err != nil {
			return err
		}
		if len(legs) == 0 || len(legs) != len(uniqueIDs(input.LegIDs)) {
			return ErrNotFound
		}
		for i := range legs {
			if err := assignVan(ctx, prop, actor, &legs[i], input.VehicleID, input.DriverID, at); err != nil {
				return err
			}
		}
		return nil
	})
}

func assignVan(ctx context.Context, prop *models.Property, actor *models.User, leg *models.StayTransportLeg, vehicleID, driverID *int64, at *string) error {
	stay, err := lockStay(ctx, prop.ID, leg.StayID)
	if err != nil {
		return err
	}
	current, err := lockLeg(ctx, prop, leg.ID)
	if err != nil {
		return err
	}
	*leg = current
	if err := openDate(prop, legDate(stay, leg.Direction)); err != nil {
		return err
	}
	if err := checkLegAccess(ctx, prop, stay, models.TransportRoad, leg.Direction); err != nil {
		return err
	}
	if at != nil && *at != deref(leg.Time) {
		props := map[string]any{"direction": leg.Direction, "from": deref(leg.Time), "to": *at}
		leg.Time = at
		if _, err := db.Exec(ctx, "update stay_transport_legs set time = ?, updated_at = now() where property_id = ? and id = ?", *at, prop.ID, leg.ID); err != nil {
			return err
		}
		if err := core.LogActivity(ctx, &prop.ID, actor, "reservation.transfer_time_changed", "stay", stay.ID, props); err != nil {
			return err
		}
	}
	if err := placeOnRun(ctx, prop.ID, stay, leg, vehicleID, driverID); err != nil {
		return err
	}
	return core.LogActivity(ctx, &prop.ID, actor, "reservation.transfer_assigned", "stay", stay.ID, map[string]any{
		"direction": leg.Direction, "vehicle_id": vehicleID, "driver_id": driverID,
	})
}

// placeOnRun puts a road leg on the run of its date, direction, time, vehicle and driver, adding the run when needed.
// With no vehicle and no driver the leg is on no run. A run left without legs is removed.
func placeOnRun(ctx context.Context, propertyID int64, stay models.Stay, leg *models.StayTransportLeg, vehicleID, driverID *int64) error {
	old := leg.RunID
	var runID *int64
	if vehicleID != nil || driverID != nil {
		day := legDate(stay, leg.Direction)
		found, err := db.Select[int64](ctx, `select r.id from transport_runs r
			where r.property_id = ? and r.mode = 'road' and r.kind = 'guests' and r.date = ? and r.direction = ? and r.leaves_at = ?
				and coalesce(r.vehicle_id, 0) = coalesce(?::bigint, 0)
				and coalesce((select c.crew_id from transport_run_crew c where c.run_id = r.id and c.in_charge), 0) = coalesce(?::bigint, 0)
			order by r.id limit 1`, propertyID, day, leg.Direction, deref(leg.Time), vehicleID, driverID)
		if err != nil {
			return err
		}
		if len(found) == 0 {
			run := models.TransportRun{PropertyID: propertyID, Mode: models.TransportRoad, Date: day, Kind: models.RunGuests,
				Direction: &leg.Direction, LeavesAt: leg.Time, VehicleID: vehicleID}
			if err := model.Create(ctx, &run); err != nil {
				return err
			}
			if err := syncCrew(ctx, propertyID, "transport_run_crew", "run_id", run.ID, CrewPick{InChargeID: driverID}); err != nil {
				return err
			}
			found = []int64{run.ID}
		}
		runID = &found[0]
	}
	leg.RunID = runID
	if _, err := db.Exec(ctx, "update stay_transport_legs set run_id = ?, updated_at = now() where property_id = ? and id = ?", runID, propertyID, leg.ID); err != nil {
		return err
	}
	if old != nil && !sameID(old, runID) {
		return removeEmptyVanRun(ctx, propertyID, old)
	}
	return nil
}

// keepOnVan moves a road leg whose time changed to the run of the new time, with the same vehicle and driver.
func keepOnVan(ctx context.Context, prop *models.Property, stay models.Stay, leg *models.StayTransportLeg, runID int64) error {
	type pair struct {
		VehicleID *int64
		DriverID  *int64
	}
	current, err := db.SelectOne[pair](ctx, `select r.vehicle_id, (select c.crew_id from transport_run_crew c where c.run_id = r.id and c.in_charge) driver_id
		from transport_runs r where r.property_id = ? and r.id = ?`, prop.ID, runID)
	if err != nil {
		return err
	}
	return placeOnRun(ctx, prop.ID, stay, leg, current.VehicleID, current.DriverID)
}

func removeEmptyVanRun(ctx context.Context, propertyID int64, runID *int64) error {
	if runID == nil {
		return nil
	}
	_, err := db.Exec(ctx, `delete from transport_runs r where r.property_id = ? and r.id = ? and r.mode = 'road' and r.kind = 'guests'
		and not exists (select from stay_transport_legs l where l.run_id = r.id)`, propertyID, *runID)
	return err
}
