package inventory

import (
	"context"
	"errors"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions/core"
	"app/models"
)

var (
	ErrBedFeatureInactive        = errors.New("dorm beds are not enabled for this property")
	ErrBedUnitNotDorm            = errors.New("this unit cannot have beds because it is archived or its unit type sells whole units")
	ErrBedLabelInvalid           = errors.New("enter a bed label between 1 and 30 characters")
	ErrBedLabelTaken             = errors.New("an active bed in this unit already uses that label")
	ErrBedArchived               = errors.New("this bed is archived; restore it before editing")
	ErrBedAlreadyArchived        = errors.New("this bed is already archived")
	ErrBedRestoreBlocked         = errors.New("this bed cannot be restored because its unit is archived or another active bed uses the same label")
	ErrUnitHasBedsCannotSellUnit = errors.New("a unit with beds cannot move to a unit type that sells whole units")
	ErrBedNotAvailable           = errors.New("the selected bed is not available for these dates")
)

func PropertyBeds(ctx context.Context, propertyID int64) ([]models.Bed, error) {
	return db.Select[models.Bed](ctx, `
		select b.*
		from beds b
		join units u on u.id = b.unit_id
		where u.property_id = ?
		order by u.position asc, u.id asc, b.position asc, b.id asc
	`, propertyID)
}

func CreateBed(ctx context.Context, prop *models.Property, actor *models.User, unitID int64, label string) (models.Bed, error) {
	clean, err := cleanBedLabel(label)
	if err != nil {
		return models.Bed{}, err
	}
	var unitTypeID int64
	bed, err := db.TransactionValue(ctx, func(ctx context.Context) (models.Bed, error) {
		unit, ut, err := lockUnitWithType(ctx, prop.ID, unitID)
		if err != nil {
			return models.Bed{}, err
		}
		if unit.IsArchived() || !ut.IsBedType() {
			return models.Bed{}, ErrBedUnitNotDorm
		}
		unitTypeID = unit.UnitTypeID
		if taken, err := bedLabelTaken(ctx, unit.ID, clean, 0); err != nil || taken {
			if err != nil {
				return models.Bed{}, err
			}
			return models.Bed{}, ErrBedLabelTaken
		}
		maxPos, err := db.SelectOne[int](ctx, "select coalesce(max(position), 0) from beds where unit_id = ?", unit.ID)
		if err != nil {
			return models.Bed{}, err
		}
		bed := models.Bed{
			UnitID:             unit.ID,
			Label:              clean,
			Position:           maxPos + 1,
			HousekeepingStatus: unit.HousekeepingStatus,
		}
		if err := model.Create(ctx, &bed); err != nil {
			return models.Bed{}, err
		}
		err = core.LogActivity(ctx, new(prop.ID), actor, "bed.created", "bed", bed.ID, map[string]any{
			"unit_id": unit.ID, "label": bed.Label,
		})
		return bed, err
	})
	if err == nil && unitTypeID > 0 {
		dispatchFullUnitTypeAvailability(ctx, prop.ID, unitTypeID)
	}
	return bed, err
}

func UpdateBed(ctx context.Context, prop *models.Property, actor *models.User, unitID, bedID int64, label string) (models.Bed, error) {
	clean, err := cleanBedLabel(label)
	if err != nil {
		return models.Bed{}, err
	}
	return db.TransactionValue(ctx, func(ctx context.Context) (models.Bed, error) {
		bed, _, err := lockPropertyBed(ctx, prop.ID, unitID, bedID)
		if err != nil {
			return models.Bed{}, err
		}
		if bed.IsArchived() {
			return models.Bed{}, ErrBedArchived
		}
		if bed.Label == clean {
			return bed, nil
		}
		if taken, err := bedLabelTaken(ctx, bed.UnitID, clean, bed.ID); err != nil || taken {
			if err != nil {
				return models.Bed{}, err
			}
			return models.Bed{}, ErrBedLabelTaken
		}
		bed.Label = clean
		if err := model.Save(ctx, &bed); err != nil {
			return models.Bed{}, err
		}
		err = core.LogActivity(ctx, new(prop.ID), actor, "bed.updated", "bed", bed.ID, map[string]any{
			"unit_id": bed.UnitID, "label": bed.Label,
		})
		return bed, err
	})
}

func ArchiveBed(ctx context.Context, prop *models.Property, actor *models.User, unitID, bedID int64) (models.Bed, error) {
	var unitTypeID int64
	bed, err := db.TransactionValue(ctx, func(ctx context.Context) (models.Bed, error) {
		bed, unit, err := lockPropertyBed(ctx, prop.ID, unitID, bedID)
		if err != nil {
			return models.Bed{}, err
		}
		if bed.IsArchived() {
			return models.Bed{}, ErrBedAlreadyArchived
		}
		unitTypeID = unit.UnitTypeID
		now := date.Now(ctx)
		bed.ArchivedAt = &now
		if err := model.Save(ctx, &bed); err != nil {
			return models.Bed{}, err
		}
		_, err = db.Exec(ctx, `
			update unit_blocks set completed_at = ?, updated_at = ?
			where property_id = ? and bed_id = ? and completed_at is null and ends_on >= ?
		`, now, now, prop.ID, bed.ID, prop.BusinessDate)
		if err != nil {
			return models.Bed{}, err
		}
		err = core.LogActivity(ctx, new(prop.ID), actor, "bed.archived", "bed", bed.ID, map[string]any{
			"unit_id": bed.UnitID, "label": bed.Label,
		})
		return bed, err
	})
	if err == nil && unitTypeID > 0 {
		dispatchFullUnitTypeAvailability(ctx, prop.ID, unitTypeID)
	}
	return bed, err
}

func RestoreBed(ctx context.Context, prop *models.Property, actor *models.User, unitID, bedID int64) (models.Bed, error) {
	var unitTypeID int64
	bed, err := db.TransactionValue(ctx, func(ctx context.Context) (models.Bed, error) {
		bed, unit, err := lockPropertyBed(ctx, prop.ID, unitID, bedID)
		if err != nil {
			return models.Bed{}, err
		}
		if !bed.IsArchived() {
			return bed, nil
		}
		if unit.IsArchived() {
			return models.Bed{}, ErrBedRestoreBlocked
		}
		if taken, err := bedLabelTaken(ctx, bed.UnitID, bed.Label, bed.ID); err != nil || taken {
			if err != nil {
				return models.Bed{}, err
			}
			return models.Bed{}, ErrBedRestoreBlocked
		}
		unitTypeID = unit.UnitTypeID
		bed.ArchivedAt = nil
		if err := model.Save(ctx, &bed); err != nil {
			return models.Bed{}, err
		}
		err = core.LogActivity(ctx, new(prop.ID), actor, "bed.restored", "bed", bed.ID, map[string]any{
			"unit_id": bed.UnitID, "label": bed.Label,
		})
		return bed, err
	})
	if err == nil && unitTypeID > 0 {
		dispatchFullUnitTypeAvailability(ctx, prop.ID, unitTypeID)
	}
	return bed, err
}

func cleanBedLabel(raw string) (string, error) {
	clean := strings.TrimSpace(raw)
	if clean == "" || len([]rune(clean)) > 30 {
		return "", ErrBedLabelInvalid
	}
	return clean, nil
}

func lockUnitWithType(ctx context.Context, propertyID, unitID int64) (models.Unit, models.UnitType, error) {
	unit, err := db.SelectOne[models.Unit](ctx, "select * from units where id = ? and property_id = ? for update", unitID, propertyID)
	if err != nil {
		return models.Unit{}, models.UnitType{}, err
	}
	ut, err := model.Query[models.UnitType]().WhereEq("id", unit.UnitTypeID).WhereEq("property_id", propertyID).First(ctx)
	return unit, ut, err
}

func lockPropertyBed(ctx context.Context, propertyID, unitID, bedID int64) (models.Bed, models.Unit, error) {
	unit, err := db.SelectOne[models.Unit](ctx, "select * from units where id = ? and property_id = ? for update", unitID, propertyID)
	if err != nil {
		return models.Bed{}, models.Unit{}, err
	}
	bed, err := db.SelectOne[models.Bed](ctx, "select * from beds where id = ? and unit_id = ? for update", bedID, unit.ID)
	return bed, unit, err
}

func bedLabelTaken(ctx context.Context, unitID int64, label string, ignoreID int64) (bool, error) {
	return db.SelectOne[bool](ctx, `
		select exists(
			select 1 from beds
			where unit_id = ? and archived_at is null and lower(label) = lower(?) and id <> ?
		)
	`, unitID, label, ignoreID)
}
