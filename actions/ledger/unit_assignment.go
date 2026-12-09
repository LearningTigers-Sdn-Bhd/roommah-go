package ledger

import (
	"context"
	"errors"
	"slices"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/model"

	"app/actions/core"
	"app/actions/inventory"
	"app/events"
	"app/models"
)

var (
	ErrUnitAssignmentClosed = errors.New("Only confirmed or checked-in stays can change units.")
	ErrNightInvalid         = errors.New("Choose a night within this stay.")
	ErrNightInPast          = errors.New("Cannot change unit assignment for a night before the current business date.")
	ErrWholeStayRequired    = errors.New("Changing unit type must start on the arrival night.")
	ErrAssignmentUnchanged  = errors.New("This stay is already assigned to that unit from the selected night.")
	ErrNoFreeUnit           = errors.New("No free unit is available for the whole stay.")
)

type UnitAssignmentPreview struct {
	DayUseLabel     string        `json:"day_use_label,omitempty"`
	FromNight       string        `json:"from_night"`
	FirstAssignment bool          `json:"first_assignment"`
	FreeUnits       []models.Unit `json:"free_units"`
}

func autoAssignUnitsEnabled(ctx context.Context, propertyID int64) (bool, error) {
	on, err := db.SelectOne[bool](ctx, "select auto_assign_units from property_settings where property_id = ?", propertyID)
	if db.IsNotFound(err) {
		return true, nil
	}
	return on, err
}

// PreviewStayUnitAssignment lists free units from fromNight to departure, excluding this stay, and whether a reason is required.
func PreviewStayUnitAssignment(ctx context.Context, prop *models.Property, stayID int64, fromNight *date.Date) (UnitAssignmentPreview, error) {
	stay, err := model.Query[models.Stay]().WhereEq("property_id", prop.ID).WhereEq("id", stayID).First(ctx)
	if err != nil {
		return UnitAssignmentPreview{}, err
	}
	if stay.IsDayUse() {
		return previewDayUseMove(ctx, prop, stay)
	}
	start := stay.ArrivalDate
	if fromNight != nil {
		start = *fromNight
	} else if start.Before(prop.BusinessDate) {
		start = prop.BusinessDate
	}
	atStart, err := model.Query[models.StayNight]().WhereEq("stay_id", stay.ID).WhereEq("date", start).First(ctx)
	firstAssignment := err == nil && atStart.UnitID == nil
	units, err := inventory.FreeUnitsInAutoAssignOrder(ctx, prop.ID, stay.UnitTypeID, stay.ID, start, stay.DepartureDate)
	if err != nil {
		return UnitAssignmentPreview{}, err
	}
	return UnitAssignmentPreview{FromNight: start.String(), FirstAssignment: firstAssignment, FreeUnits: units}, nil
}

// AssignStayUnit assigns or moves a confirmed/checked-in stay to targetUnitID from fromNight onward (defaulting to arrival).
// A first assignment (fromNight has no unit yet) makes reason optional; moving an assigned unit requires a reason.
func AssignStayUnit(ctx context.Context, prop *models.Property, actor *models.User, stayID, targetUnitID int64, fromNight *date.Date, reason string) (models.Stay, error) {
	var oldTypeID int64
	updated, err := db.TransactionValue(ctx, func(ctx context.Context) (models.Stay, error) {
		stay, prevType, err := assignStayUnitTx(ctx, prop, actor, stayID, targetUnitID, fromNight, reason)
		oldTypeID = prevType
		return stay, err
	})
	if err != nil {
		return models.Stay{}, err
	}
	dispatchAssignmentEvents(ctx, prop.ID, updated, oldTypeID)
	return updated, nil
}

// AutoAssignStayUnit assigns the best free unit (door lock first, clean/inspected before dirty, group/unit position) for the whole stay.
func AutoAssignStayUnit(ctx context.Context, prop *models.Property, actor *models.User, stayID int64) (models.Stay, error) {
	var oldTypeID int64
	updated, err := db.TransactionValue(ctx, func(ctx context.Context) (models.Stay, error) {
		stay, err := LockStay(ctx, prop.ID, stayID)
		if err != nil {
			return models.Stay{}, err
		}
		oldTypeID = stay.UnitTypeID
		return autoAssignLockedStayTx(ctx, prop, actor, stay, stay.ArrivalDate)
	})
	if err != nil {
		return models.Stay{}, err
	}
	dispatchAssignmentEvents(ctx, prop.ID, updated, oldTypeID)
	return updated, nil
}

func autoAssignLockedStayTx(ctx context.Context, prop *models.Property, actor *models.User, stay models.Stay, from date.Date) (models.Stay, error) {
	if stay.IsDayUse() {
		return stay, ErrDayUseAction
	}
	if stay.Status != models.StayConfirmed && stay.Status != models.StayCheckedIn {
		return models.Stay{}, ErrUnitAssignmentClosed
	}
	ut, err := LockUnitType(ctx, prop.ID, stay.UnitTypeID)
	if err != nil {
		return models.Stay{}, err
	}
	if ut.IsBedType() {
		return autoAssignBedLockedStayTx(ctx, prop, actor, stay, from)
	}
	free, err := inventory.FreeUnitsInAutoAssignOrder(ctx, prop.ID, stay.UnitTypeID, stay.ID, from, stay.DepartureDate)
	if err != nil {
		return models.Stay{}, err
	}
	if len(free) == 0 {
		return models.Stay{}, ErrNoFreeUnit
	}
	chosen := free[0]
	if _, err := db.Exec(ctx, "update stay_nights set unit_id = ? where stay_id = ? and date >= ?", chosen.ID, stay.ID, from); err != nil {
		return models.Stay{}, err
	}
	stay.UnitID, stay.Overbooked = new(chosen.ID), false
	if err := model.Save(ctx, &stay); err != nil {
		return models.Stay{}, err
	}
	return stay, core.LogActivity(ctx, &prop.ID, actor, "reservation.unit_assigned", "stay", stay.ID, map[string]any{
		"unit_id": chosen.ID, "auto_assigned": true,
	})
}

func assignStayUnitTx(ctx context.Context, prop *models.Property, actor *models.User, stayID, targetUnitID int64, fromNight *date.Date, reason string) (models.Stay, int64, error) {
	stay, err := LockStay(ctx, prop.ID, stayID)
	if err != nil {
		return models.Stay{}, 0, err
	}
	target, err := model.Query[models.Unit]().WhereEq("property_id", prop.ID).WhereEq("id", targetUnitID).
		WhereEq("status", models.UnitAvailable).WhereNull("archived_at").First(ctx)
	if db.IsNotFound(err) && !stay.IsDayUse() {
		return models.Stay{}, 0, inventory.ErrUnitNotAvailable
	}
	if err != nil {
		return models.Stay{}, 0, err
	}
	if err := lockUnitTypesOrdered(ctx, prop.ID, stay.UnitTypeID, target.UnitTypeID); err != nil {
		return models.Stay{}, 0, err
	}
	if stay.IsDayUse() {
		moved, err := moveDayUseTx(ctx, prop, actor, stay, target, reason)
		return moved, stay.UnitTypeID, err
	}
	from := stay.ArrivalDate
	if fromNight != nil {
		from = *fromNight
	}
	nights, isFirst, err := validateUnitAssignmentTx(ctx, prop, stay, target, from, reason)
	if err != nil {
		return models.Stay{}, 0, err
	}
	previous := collectPreviousUnitIDs(nights)
	oldTypeID := stay.UnitTypeID
	if _, err := db.Exec(ctx, "update stay_nights set unit_id = ? where stay_id = ? and date >= ?", target.ID, stay.ID, from); err != nil {
		return models.Stay{}, 0, err
	}
	stay.UnitID, stay.UnitTypeID, stay.Overbooked = new(target.ID), target.UnitTypeID, false
	if err := model.Save(ctx, &stay); err != nil {
		return models.Stay{}, 0, err
	}
	if err := RecordBookingWebhook(ctx, prop, stay, models.WebhookBookingUpdated); err != nil {
		return stay, 0, err
	}
	ev := "reservation.unit_moved"
	if isFirst {
		ev = "reservation.unit_assigned"
	}
	err = core.LogActivity(ctx, &prop.ID, actor, ev, "stay", stay.ID, map[string]any{
		"from_night": from.String(), "unit_id": target.ID, "unit_type_id": target.UnitTypeID,
		"previous_unit_ids": previous, "reason": core.TrimOptional(&reason),
	})
	return stay, oldTypeID, err
}

func validateUnitAssignmentTx(ctx context.Context, prop *models.Property, stay models.Stay, target models.Unit, from date.Date, reason string) ([]models.StayNight, bool, error) {
	if stay.Status != models.StayConfirmed && stay.Status != models.StayCheckedIn {
		return nil, false, ErrUnitAssignmentClosed
	}
	if from.Before(stay.ArrivalDate) || !from.Before(stay.DepartureDate) {
		return nil, false, ErrNightInvalid
	}
	if from.Before(prop.BusinessDate) {
		return nil, false, ErrNightInPast
	}
	nights, err := db.Select[models.StayNight](ctx, "select * from stay_nights where stay_id = ? and date >= ? order by date asc", stay.ID, from)
	if err != nil {
		return nil, false, err
	}
	if len(nights) == 0 {
		return nil, false, ErrNightInvalid
	}
	isFirst := nights[0].UnitID == nil
	if !isFirst && strings.TrimSpace(reason) == "" {
		return nil, false, ErrReasonRequired
	}
	changesType := target.UnitTypeID != stay.UnitTypeID
	if changesType {
		if from != stay.ArrivalDate {
			return nil, false, ErrWholeStayRequired
		}
		if _, err := model.Query[models.UnitType]().WhereEq("property_id", prop.ID).WhereEq("id", target.UnitTypeID).WhereEq("sell_unit", models.SellUnitUnit).WhereNull("archived_at").First(ctx); err != nil {
			return nil, false, inventory.ErrUnitNotAvailable
		}
	} else if allNightsHaveUnit(nights, target.ID) {
		return nil, false, ErrAssignmentUnchanged
	}
	free, err := inventory.IsUnitFreeExcludingStay(ctx, prop.ID, target.ID, stay.ID, from, stay.DepartureDate)
	if err != nil {
		return nil, false, err
	}
	if !free {
		return nil, false, inventory.ErrUnitNotAvailable
	}
	return nights, isFirst, nil
}

func lockUnitTypesOrdered(ctx context.Context, propertyID, a, b int64) error {
	ids := []int64{a}
	if b != a {
		ids = append(ids, b)
		slices.Sort(ids)
	}
	for _, id := range ids {
		if _, err := LockUnitType(ctx, propertyID, id); err != nil {
			return err
		}
	}
	return nil
}

func allNightsHaveUnit(nights []models.StayNight, unitID int64) bool {
	for _, n := range nights {
		if n.UnitID == nil || *n.UnitID != unitID {
			return false
		}
	}
	return true
}

func collectPreviousUnitIDs(nights []models.StayNight) []int64 {
	seen := map[int64]bool{}
	out := make([]int64, 0)
	for _, n := range nights {
		if n.UnitID != nil && !seen[*n.UnitID] {
			seen[*n.UnitID] = true
			out = append(out, *n.UnitID)
		}
	}
	return out
}

func dispatchAssignmentEvents(ctx context.Context, propertyID int64, stay models.Stay, oldTypeID int64) {
	_ = event.Dispatch(ctx, events.StayPasscodeSyncNeeded{PropertyID: propertyID, StayID: stay.ID})
	if oldTypeID != stay.UnitTypeID {
		for _, typeID := range []int64{oldTypeID, stay.UnitTypeID} {
			_ = event.Dispatch(ctx, events.ChannelARIDirty{
				PropertyID: propertyID, UnitTypeID: typeID, Kind: models.ARIKindAvailability,
				From: stay.ArrivalDate, To: stay.DepartureDate.AddDays(-1),
			})
		}
	}
}
