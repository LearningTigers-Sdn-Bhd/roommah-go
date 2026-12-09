package transport

import (
	"context"
	"fmt"
	"slices"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions/core"
	"app/actions/ledger"
	"app/models"
)

type LegInput struct {
	ChargeType   models.TransportChargeType `json:"charge_type"`
	RouteID      *int64                     `json:"route_id"`
	DepartureID  *int64                     `json:"departure_id"`
	RunID        *int64                     `json:"run_id"`
	Time         *string                    `json:"time"`
	FlightNumber *string                    `json:"flight_number"`
	Bags         *int                       `json:"bags"`
	Note         *string                    `json:"note"`
}

type LegResult struct {
	Leg        models.StayTransportLeg
	PostedKept bool
}

// SetLeg sets one leg of a stay, syncs its charge and logs it, all in one transaction.
func SetLeg(ctx context.Context, prop *models.Property, actor *models.User, stayID int64, mode models.TransportMode, dir models.TransportDirection, input LegInput) (LegResult, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (LegResult, error) {
		if err := lockDispatch(ctx, prop.ID, mode); err != nil {
			return LegResult{}, err
		}
		stay, err := lockStay(ctx, prop.ID, stayID)
		if err != nil {
			return LegResult{}, err
		}
		return setLegTx(ctx, prop, actor, stay, mode, dir, input)
	})
}

func lockStay(ctx context.Context, propertyID, stayID int64) (models.Stay, error) {
	stay, err := ledger.LockStay(ctx, propertyID, stayID)
	if db.IsNotFound(err) {
		return stay, ErrNotFound
	}
	return stay, err
}

func setLegTx(ctx context.Context, prop *models.Property, actor *models.User, stay models.Stay, mode models.TransportMode, dir models.TransportDirection, input LegInput) (LegResult, error) {
	if err := checkLegAccess(ctx, prop, stay, mode, dir); err != nil {
		return LegResult{}, err
	}
	if !slices.Contains(mode.ChargeTypes(), input.ChargeType) {
		return LegResult{}, refuse("charge_type", "charge_type", "Pick how this trip is charged.")
	}
	old, exists, err := findLeg(ctx, prop.ID, stay.ID, mode, dir)
	if err != nil {
		return LegResult{}, err
	}
	next, err := planLeg(ctx, prop, stay, mode, dir, input, old, exists)
	if err != nil {
		return LegResult{}, err
	}
	if exists && sameLeg(old, next) {
		return LegResult{Leg: old}, nil
	}
	chargeChanged := !exists || old.ChargeType != next.ChargeType || !sameID(old.RouteID, next.RouteID) || !sameID(old.DepartureID, next.DepartureID)
	if exists && (old.ChargeType != next.ChargeType || !sameID(old.DepartureID, next.DepartureID) || !sameID(old.RunID, next.RunID)) {
		next.TickedAt, next.TickedBy = nil, nil
	}
	if err := saveLeg(ctx, &next, exists); err != nil {
		return LegResult{}, err
	}
	if exists && mode == models.TransportRoad && old.RunID != nil &&
		(deref(old.Time) != deref(next.Time) || !sameID(old.RouteID, next.RouteID)) {
		if err := keepOnVan(ctx, prop, stay, &next, *old.RunID); err != nil {
			return LegResult{}, err
		}
	}
	result := LegResult{Leg: next}
	if chargeChanged {
		if result.PostedKept, err = syncLegCharge(ctx, prop, actor, stay, next); err != nil {
			return LegResult{}, err
		}
	}
	description, err := legDescription(ctx, next)
	if err != nil {
		return result, err
	}
	return result, core.LogActivity(ctx, &prop.ID, actor, "reservation.transport_leg_set", "stay", stay.ID, map[string]any{
		"mode": mode, "direction": dir, "charge_type": next.ChargeType, "description": description,
	})
}

// checkLegAccess: the mode is on, the stay can still change this leg, and boats are not on day use.
func checkLegAccess(ctx context.Context, prop *models.Property, stay models.Stay, mode models.TransportMode, dir models.TransportDirection) error {
	on, err := ModeOn(ctx, prop, mode)
	if err != nil {
		return err
	}
	if !on {
		return refuse("mode_off", "charge_type", mode.FeatureLabel()+" is not on for this property.")
	}
	if !legStayOpen(stay, dir) {
		return refuse("stay_not_open", "charge_type", fmt.Sprintf("This stay is %s, so its %s cannot change.",
			lowerFirst(stay.Status.Label()), lowerFirst(dir.Label(mode))))
	}
	if mode == models.TransportBoat && stay.IsDayUse() {
		return refuse("day_use", "charge_type", "Day use bookings have no boat trips.")
	}
	return nil
}

func legStayOpen(stay models.Stay, dir models.TransportDirection) bool {
	return dir.Valid() && (stay.Status == models.StayConfirmed || (dir == models.DirectionOut && stay.Status == models.StayCheckedIn))
}

func findLeg(ctx context.Context, propertyID, stayID int64, mode models.TransportMode, dir models.TransportDirection) (models.StayTransportLeg, bool, error) {
	leg, err := model.Query[models.StayTransportLeg]().WhereEq("property_id", propertyID).WhereEq("stay_id", stayID).WhereEq("mode", mode).WhereEq("direction", dir).First(ctx)
	if db.IsNotFound(err) {
		return leg, false, nil
	}
	return leg, err == nil, err
}

func saveLeg(ctx context.Context, leg *models.StayTransportLeg, exists bool) error {
	if exists {
		return model.Save(ctx, leg)
	}
	return model.Create(ctx, leg)
}

func sameLeg(a, b models.StayTransportLeg) bool {
	return a.ChargeType == b.ChargeType && sameID(a.RouteID, b.RouteID) && sameID(a.DepartureID, b.DepartureID) &&
		sameID(a.RunID, b.RunID) && deref(a.Time) == deref(b.Time) && deref(a.FlightNumber) == deref(b.FlightNumber) &&
		sameInt(a.Bags, b.Bags) && deref(a.Note) == deref(b.Note)
}

func sameID(a, b *int64) bool { return (a == nil && b == nil) || (a != nil && b != nil && *a == *b) }

func sameInt(a, b *int) bool { return (a == nil && b == nil) || (a != nil && b != nil && *a == *b) }

// ClearLeg removes a leg and its unposted charge. A van run left without legs goes too. Stay times never change.
func ClearLeg(ctx context.Context, prop *models.Property, actor *models.User, stayID int64, mode models.TransportMode, dir models.TransportDirection) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := lockDispatch(ctx, prop.ID, mode); err != nil {
			return err
		}
		stay, err := lockStay(ctx, prop.ID, stayID)
		if err != nil {
			return err
		}
		if err := checkLegAccess(ctx, prop, stay, mode, dir); err != nil {
			return err
		}
		leg, exists, err := findLeg(ctx, prop.ID, stay.ID, mode, dir)
		if err != nil || !exists {
			return err
		}
		if _, err := removeUnpostedCharges(ctx, prop.ID, leg.ID); err != nil {
			return err
		}
		if _, err := db.Exec(ctx, "delete from stay_transport_legs where property_id = ? and id = ?", prop.ID, leg.ID); err != nil {
			return err
		}
		if err := removeEmptyVanRun(ctx, prop.ID, leg.RunID); err != nil {
			return err
		}
		return core.LogActivity(ctx, &prop.ID, actor, "reservation.transport_leg_cleared", "stay", stay.ID, map[string]any{
			"mode": mode, "direction": dir, "charge_type": leg.ChargeType,
		})
	})
}
