package ledger

import (
	"context"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions/core"
	"app/actions/inventory"
	"app/models"
)

type BedAssignmentPreview struct {
	FromNight       string       `json:"from_night"`
	FirstAssignment bool         `json:"first_assignment"`
	FreeBeds        []models.Bed `json:"free_beds"`
}

func PreviewStayBedAssignment(ctx context.Context, prop *models.Property, stayID int64, fromNight *date.Date) (BedAssignmentPreview, error) {
	stay, err := model.Query[models.Stay]().WhereEq("property_id", prop.ID).WhereEq("id", stayID).First(ctx)
	if err != nil {
		return BedAssignmentPreview{}, err
	}
	start := stay.ArrivalDate
	if fromNight != nil {
		start = *fromNight
	} else if start.Before(prop.BusinessDate) {
		start = prop.BusinessDate
	}
	atStart, err := model.Query[models.StayNight]().WhereEq("stay_id", stay.ID).WhereEq("date", start).First(ctx)
	firstAssignment := err == nil && atStart.BedID == nil
	beds, err := inventory.FreeBedsInAutoAssignOrder(ctx, prop.ID, stay.UnitTypeID, stay.ID, start, stay.DepartureDate)
	if err != nil {
		return BedAssignmentPreview{}, err
	}
	return BedAssignmentPreview{FromNight: start.String(), FirstAssignment: firstAssignment, FreeBeds: beds}, nil
}

// AssignStayBed assigns or moves a confirmed/checked-in bed stay to targetBedID from fromNight onward.
func AssignStayBed(ctx context.Context, prop *models.Property, actor *models.User, stayID, targetBedID int64, fromNight *date.Date, reason string) (models.Stay, error) {
	var oldTypeID int64
	updated, err := db.TransactionValue(ctx, func(ctx context.Context) (models.Stay, error) {
		stay, prevType, err := assignStayBedTx(ctx, prop, actor, stayID, targetBedID, fromNight, reason)
		oldTypeID = prevType
		return stay, err
	})
	if err != nil {
		return models.Stay{}, err
	}
	dispatchAssignmentEvents(ctx, prop.ID, updated, oldTypeID)
	return updated, nil
}

func autoAssignBedLockedStayTx(ctx context.Context, prop *models.Property, actor *models.User, stay models.Stay, from date.Date) (models.Stay, error) {
	free, err := inventory.FreeBedsInAutoAssignOrder(ctx, prop.ID, stay.UnitTypeID, stay.ID, from, stay.DepartureDate)
	if err != nil {
		return models.Stay{}, err
	}
	if len(free) == 0 {
		return models.Stay{}, ErrNoFreeUnit
	}
	chosen := free[0]
	if _, err := db.Exec(ctx, "update stay_nights set bed_id = ?, unit_id = null where stay_id = ? and date >= ?", chosen.ID, stay.ID, from); err != nil {
		return models.Stay{}, err
	}
	stay.BedID, stay.UnitID, stay.Overbooked = new(chosen.ID), nil, false
	if err := model.Save(ctx, &stay); err != nil {
		return models.Stay{}, err
	}
	return stay, core.LogActivity(ctx, &prop.ID, actor, "reservation.bed_assigned", "stay", stay.ID, map[string]any{
		"bed_id": chosen.ID, "auto_assigned": true,
	})
}

func assignStayBedTx(ctx context.Context, prop *models.Property, actor *models.User, stayID, targetBedID int64, fromNight *date.Date, reason string) (models.Stay, int64, error) {
	stay, err := LockStay(ctx, prop.ID, stayID)
	if err != nil {
		return models.Stay{}, 0, err
	}
	bed, unit, err := findActivePropertyBed(ctx, prop.ID, targetBedID)
	if err != nil {
		return models.Stay{}, 0, err
	}
	if err := lockUnitTypesOrdered(ctx, prop.ID, stay.UnitTypeID, unit.UnitTypeID); err != nil {
		return models.Stay{}, 0, err
	}
	from := stay.ArrivalDate
	if fromNight != nil {
		from = *fromNight
	}
	nights, isFirst, err := validateBedAssignmentTx(ctx, prop, stay, bed, unit, from, reason)
	if err != nil {
		return models.Stay{}, 0, err
	}
	previous := collectPreviousBedIDs(nights)
	oldTypeID := stay.UnitTypeID
	if _, err := db.Exec(ctx, "update stay_nights set bed_id = ?, unit_id = null where stay_id = ? and date >= ?", bed.ID, stay.ID, from); err != nil {
		return models.Stay{}, 0, err
	}
	stay.BedID, stay.UnitID, stay.UnitTypeID, stay.Overbooked = new(bed.ID), nil, unit.UnitTypeID, false
	if err := model.Save(ctx, &stay); err != nil {
		return models.Stay{}, 0, err
	}
	if err := RecordBookingWebhook(ctx, prop, stay, models.WebhookBookingUpdated); err != nil {
		return stay, 0, err
	}
	ev := "reservation.bed_moved"
	if isFirst {
		ev = "reservation.bed_assigned"
	}
	err = core.LogActivity(ctx, &prop.ID, actor, ev, "stay", stay.ID, map[string]any{
		"from_night": from.String(), "bed_id": bed.ID, "unit_type_id": unit.UnitTypeID,
		"previous_bed_ids": previous, "reason": core.TrimOptional(&reason),
	})
	return stay, oldTypeID, err
}

func findActivePropertyBed(ctx context.Context, propertyID, bedID int64) (models.Bed, models.Unit, error) {
	bed, err := db.SelectOne[models.Bed](ctx, `
		select b.* from beds b
		join units u on u.id = b.unit_id
		where b.id = ? and u.property_id = ? and b.archived_at is null
			and u.status = 'available' and u.archived_at is null
	`, bedID, propertyID)
	if db.IsNotFound(err) {
		return models.Bed{}, models.Unit{}, inventory.ErrBedNotAvailable
	}
	if err != nil {
		return models.Bed{}, models.Unit{}, err
	}
	unit, err := model.Find[models.Unit](ctx, bed.UnitID)
	return bed, unit, err
}

func validateBedAssignmentTx(ctx context.Context, prop *models.Property, stay models.Stay, bed models.Bed, unit models.Unit, from date.Date, reason string) ([]models.StayNight, bool, error) {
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
	isFirst := nights[0].BedID == nil
	if !isFirst && strings.TrimSpace(reason) == "" {
		return nil, false, ErrReasonRequired
	}
	if err := validateBedTypeMove(ctx, prop.ID, stay, unit, from, nights, bed.ID); err != nil {
		return nil, false, err
	}
	free, err := inventory.IsBedFreeExcludingStay(ctx, prop.ID, bed.ID, stay.ID, from, stay.DepartureDate)
	if err != nil {
		return nil, false, err
	}
	if !free {
		return nil, false, inventory.ErrBedNotAvailable
	}
	return nights, isFirst, nil
}

func validateBedTypeMove(ctx context.Context, propertyID int64, stay models.Stay, targetUnit models.Unit, from date.Date, nights []models.StayNight, bedID int64) error {
	if targetUnit.UnitTypeID != stay.UnitTypeID {
		if from != stay.ArrivalDate {
			return ErrWholeStayRequired
		}
		ut, err := model.Query[models.UnitType]().WhereEq("property_id", propertyID).WhereEq("id", targetUnit.UnitTypeID).WhereNull("archived_at").First(ctx)
		if err != nil || !ut.IsBedType() {
			return inventory.ErrBedNotAvailable
		}
		linked, err := inventory.IsPlanLinkedToUnitType(ctx, stay.RatePlanID, ut.ID)
		if err != nil || !linked {
			return inventory.ErrBedNotAvailable
		}
		return nil
	}
	for _, n := range nights {
		if n.BedID == nil || *n.BedID != bedID {
			return nil
		}
	}
	return ErrAssignmentUnchanged
}

func collectPreviousBedIDs(nights []models.StayNight) []int64 {
	seen := map[int64]bool{}
	out := make([]int64, 0)
	for _, n := range nights {
		if n.BedID != nil && !seen[*n.BedID] {
			seen[*n.BedID] = true
			out = append(out, *n.BedID)
		}
	}
	return out
}
