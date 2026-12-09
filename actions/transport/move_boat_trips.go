package transport

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/actions/core"
	"app/models"
)

type MoveInput struct {
	LegIDs      []int64   `json:"leg_ids"`
	Date        date.Date `json:"date"`
	RunID       *int64    `json:"run_id"`
	DepartureID *int64    `json:"departure_id"`
}

func MoveBoatTrips(ctx context.Context, prop *models.Property, actor *models.User, input MoveInput) (bool, error) {
	if err := requireMode(ctx, prop, models.TransportBoat); err != nil {
		return false, err
	}
	if err := openDate(prop, input.Date); err != nil {
		return false, err
	}
	return db.TransactionValue(ctx, func(ctx context.Context) (bool, error) {
		if err := lockDispatch(ctx, prop.ID, models.TransportBoat); err != nil {
			return false, err
		}
		ids := uniqueIDs(input.LegIDs)
		legs, err := db.Select[models.StayTransportLeg](ctx, `select * from stay_transport_legs
			where property_id = ? and mode = 'boat' and id = any(?) order by stay_id, id`, prop.ID, ids)
		if err != nil {
			return false, err
		}
		if len(legs) == 0 || len(legs) != len(ids) {
			return false, ErrNotFound
		}
		posted := false
		for _, leg := range legs {
			kept, err := moveBoatLeg(ctx, prop, actor, leg, input)
			if err != nil {
				return false, err
			}
			posted = posted || kept
		}
		return posted, nil
	})
}

func moveBoatLeg(ctx context.Context, prop *models.Property, actor *models.User, leg models.StayTransportLeg, input MoveInput) (bool, error) {
	stay, err := lockStay(ctx, prop.ID, leg.StayID)
	if err != nil {
		return false, err
	}
	leg, err = lockLeg(ctx, prop, leg.ID)
	if err != nil {
		return false, err
	}
	if legDate(stay, leg.Direction) != input.Date || leg.ChargeType != models.ChargePerPerson {
		return false, refuse("trip_mismatch", "leg_ids", "Pick scheduled boat trips on this date.")
	}
	if err := checkLegAccess(ctx, prop, stay, leg.Mode, leg.Direction); err != nil {
		return false, err
	}
	departureID, err := moveDestination(ctx, prop.ID, leg.Direction, input)
	if err != nil {
		return false, err
	}
	var result LegResult
	if departureID != nil {
		result, err = setLegTx(ctx, prop, actor, stay, leg.Mode, leg.Direction,
			LegInput{ChargeType: leg.ChargeType, DepartureID: departureID, RunID: input.RunID})
		if err == nil && input.RunID == nil && result.Leg.RunID != nil {
			err = setBoatRun(ctx, prop.ID, leg.ID, nil)
		}
	} else if !sameID(leg.RunID, input.RunID) {
		err = setBoatRun(ctx, prop.ID, leg.ID, input.RunID)
	}
	if err != nil {
		return false, err
	}
	return result.PostedKept, core.LogActivity(ctx, &prop.ID, actor, "reservation.boat_trip_moved", "stay", stay.ID,
		map[string]any{"direction": leg.Direction, "departure_id": departureID, "run_id": input.RunID})
}

func moveDestination(ctx context.Context, propertyID int64, direction models.TransportDirection, input MoveInput) (*int64, error) {
	if input.RunID == nil {
		if input.DepartureID == nil {
			return nil, refuse("destination", "departure_id", "Choose a sailing.")
		}
		return input.DepartureID, nil
	}
	run, err := lockSailing(ctx, propertyID, *input.RunID)
	if err != nil {
		return nil, err
	}
	if run.Date != input.Date || run.Direction == nil || *run.Direction != direction || run.CancelledAt != nil {
		return nil, refuse("sailing_mismatch", "run_id", "Choose an available sailing of the same date and direction.")
	}
	return run.DepartureID, nil
}

func setBoatRun(ctx context.Context, propertyID, legID int64, runID *int64) error {
	_, err := db.Exec(ctx, `update stay_transport_legs set run_id = ?, ticked_at = null, ticked_by = null, updated_at = now()
		where property_id = ? and id = ?`, runID, propertyID, legID)
	return err
}
