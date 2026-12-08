package inventory

import (
	"context"
	"errors"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/model"

	"app/actions/core"
	"app/events"
	"app/models"
)

var (
	ErrUnitGroupNameTaken      = errors.New("a unit group with this name already exists")
	ErrUnitGroupHasActiveUnits = errors.New("cannot delete a unit group that still has active units")
	ErrUnitNameTaken           = errors.New("an active unit with this name already exists")
	ErrUnitHasAssignedFuture   = errors.New("unit has stays assigned on or after the current business date; move them first")
	ErrUnitTypeInactiveForNew  = errors.New("choose an active unit type")
	ErrUnitArchivedReadOnly    = errors.New("restore this unit before editing it")
)

type UnitInput struct {
	UnitTypeID  int64
	UnitGroupID *int64
	Name        string
}

func CreateUnitGroup(ctx context.Context, prop *models.Property, actor *models.User, name string) (models.UnitGroup, error) {
	clean := strings.TrimSpace(name)
	return db.TransactionValue(ctx, func(ctx context.Context) (models.UnitGroup, error) {
		taken, err := unitGroupNameTaken(ctx, prop.ID, clean, 0)
		if err != nil {
			return models.UnitGroup{}, err
		}
		if taken {
			return models.UnitGroup{}, ErrUnitGroupNameTaken
		}

		maxPos, err := db.SelectOne[int](ctx, "select coalesce(max(position), 0) from unit_groups where property_id = ?", prop.ID)
		if err != nil {
			return models.UnitGroup{}, err
		}

		group := models.UnitGroup{PropertyID: prop.ID, Name: clean, Position: maxPos + 1}
		if err := model.Create(ctx, &group); err != nil {
			return models.UnitGroup{}, err
		}
		err = core.LogActivity(ctx, new(prop.ID), actor, "unit_group.created", "unit_group", group.ID, map[string]any{"name": group.Name})
		return group, err
	})
}

func UpdateUnitGroup(ctx context.Context, prop *models.Property, actor *models.User, groupID int64, name string) (models.UnitGroup, error) {
	clean := strings.TrimSpace(name)
	return db.TransactionValue(ctx, func(ctx context.Context) (models.UnitGroup, error) {
		group, err := model.Query[models.UnitGroup]().WhereEq("id", groupID).WhereEq("property_id", prop.ID).First(ctx)
		if err != nil {
			return models.UnitGroup{}, err
		}
		taken, err := unitGroupNameTaken(ctx, prop.ID, clean, group.ID)
		if err != nil {
			return models.UnitGroup{}, err
		}
		if taken {
			return models.UnitGroup{}, ErrUnitGroupNameTaken
		}

		group.Name = clean
		if err := model.Save(ctx, &group); err != nil {
			return models.UnitGroup{}, err
		}
		err = core.LogActivity(ctx, new(prop.ID), actor, "unit_group.updated", "unit_group", group.ID, map[string]any{"name": group.Name})
		return group, err
	})
}

func DeleteUnitGroup(ctx context.Context, prop *models.Property, actor *models.User, groupID int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		group, err := model.Query[models.UnitGroup]().WhereEq("id", groupID).WhereEq("property_id", prop.ID).First(ctx)
		if err != nil {
			return err
		}

		hasActive, err := db.SelectOne[bool](ctx, `
			select exists(select 1 from units where property_id = ? and unit_group_id = ? and archived_at is null)
		`, prop.ID, group.ID)
		if err != nil {
			return err
		}
		if hasActive {
			return ErrUnitGroupHasActiveUnits
		}

		if _, err := db.Exec(ctx, "delete from unit_groups where id = ? and property_id = ?", group.ID, prop.ID); err != nil {
			return err
		}

		return core.LogActivity(ctx, new(prop.ID), actor, "unit_group.deleted", "unit_group", group.ID, map[string]any{"name": group.Name})
	})
}

func CreateUnit(ctx context.Context, prop *models.Property, actor *models.User, input UnitInput) (models.Unit, error) {
	name := strings.TrimSpace(input.Name)
	unit, err := db.TransactionValue(ctx, func(ctx context.Context) (models.Unit, error) {
		if err := ensureActiveUnitType(ctx, prop.ID, input.UnitTypeID); err != nil {
			return models.Unit{}, err
		}
		if err := ensureUnitGroupBelongs(ctx, prop.ID, input.UnitGroupID); err != nil {
			return models.Unit{}, err
		}
		if taken, err := unitNameTaken(ctx, prop.ID, name, 0); err != nil || taken {
			if err != nil {
				return models.Unit{}, err
			}
			return models.Unit{}, ErrUnitNameTaken
		}

		maxPos, err := db.SelectOne[int](ctx, "select coalesce(max(position), 0) from units where property_id = ?", prop.ID)
		if err != nil {
			return models.Unit{}, err
		}

		unit := models.Unit{
			PropertyID:         prop.ID,
			UnitTypeID:         input.UnitTypeID,
			UnitGroupID:        input.UnitGroupID,
			Name:               name,
			Status:             models.UnitAvailable,
			HousekeepingStatus: models.HousekeepingClean,
			Position:           maxPos + 1,
		}
		if err := model.Create(ctx, &unit); err != nil {
			return models.Unit{}, err
		}
		err = core.LogActivity(ctx, new(prop.ID), actor, "unit.created", "unit", unit.ID, map[string]any{"name": unit.Name})
		return unit, err
	})
	if err == nil {
		dispatchFullUnitTypeAvailability(ctx, prop.ID, unit.UnitTypeID)
	}
	return unit, err
}

func UpdateUnit(ctx context.Context, prop *models.Property, actor *models.User, unitID int64, input UnitInput) (models.Unit, error) {
	name := strings.TrimSpace(input.Name)
	var oldTypeID int64
	unit, err := db.TransactionValue(ctx, func(ctx context.Context) (models.Unit, error) {
		unit, err := db.SelectOne[models.Unit](ctx, "select * from units where id = ? and property_id = ? for update", unitID, prop.ID)
		if err != nil {
			return models.Unit{}, err
		}
		if unit.IsArchived() {
			return models.Unit{}, ErrUnitArchivedReadOnly
		}
		if err := ensureUnitGroupBelongs(ctx, prop.ID, input.UnitGroupID); err != nil {
			return models.Unit{}, err
		}
		if taken, err := unitNameTaken(ctx, prop.ID, name, unit.ID); err != nil || taken {
			if err != nil {
				return models.Unit{}, err
			}
			return models.Unit{}, ErrUnitNameTaken
		}
		oldTypeID = unit.UnitTypeID
		if input.UnitTypeID != unit.UnitTypeID {
			if err := guardUnitTypeChange(ctx, prop, unit.ID, input.UnitTypeID); err != nil {
				return models.Unit{}, err
			}
		}

		unit.UnitTypeID = input.UnitTypeID
		unit.UnitGroupID = input.UnitGroupID
		unit.Name = name
		if err := model.Save(ctx, &unit); err != nil {
			return models.Unit{}, err
		}
		err = core.LogActivity(ctx, new(prop.ID), actor, "unit.updated", "unit", unit.ID, map[string]any{"name": unit.Name})
		return unit, err
	})
	if err == nil && oldTypeID != unit.UnitTypeID {
		dispatchFullUnitTypeAvailability(ctx, prop.ID, oldTypeID)
		dispatchFullUnitTypeAvailability(ctx, prop.ID, unit.UnitTypeID)
	}
	return unit, err
}

func ArchiveUnit(ctx context.Context, prop *models.Property, actor *models.User, unitID int64) (models.Unit, error) {
	unit, err := db.TransactionValue(ctx, func(ctx context.Context) (models.Unit, error) {
		unit, err := db.SelectOne[models.Unit](ctx, "select * from units where id = ? and property_id = ? for update", unitID, prop.ID)
		if err != nil {
			return models.Unit{}, err
		}
		if unit.IsArchived() {
			return unit, nil
		}

		now := date.Now(ctx)
		unit.Status = models.UnitArchived
		unit.ArchivedAt = &now
		if err := model.Save(ctx, &unit); err != nil {
			return models.Unit{}, err
		}

		// End open current and upcoming blocks so availability never subtracts archived units.
		_, err = db.Exec(ctx, `
			update unit_blocks set completed_at = ?, updated_at = ?
			where property_id = ? and unit_id = ? and completed_at is null and ends_on >= ?
		`, now, now, prop.ID, unit.ID, prop.BusinessDate)
		if err != nil {
			return models.Unit{}, err
		}

		err = core.LogActivity(ctx, new(prop.ID), actor, "unit.archived", "unit", unit.ID, map[string]any{"name": unit.Name})
		return unit, err
	})
	if err == nil {
		dispatchFullUnitTypeAvailability(ctx, prop.ID, unit.UnitTypeID)
	}
	return unit, err
}

func RestoreUnit(ctx context.Context, prop *models.Property, actor *models.User, unitID int64) (models.Unit, error) {
	unit, err := db.TransactionValue(ctx, func(ctx context.Context) (models.Unit, error) {
		unit, err := db.SelectOne[models.Unit](ctx, "select * from units where id = ? and property_id = ? for update", unitID, prop.ID)
		if err != nil {
			return models.Unit{}, err
		}
		if !unit.IsArchived() {
			return unit, nil
		}
		if taken, err := unitNameTaken(ctx, prop.ID, unit.Name, unit.ID); err != nil || taken {
			if err != nil {
				return models.Unit{}, err
			}
			return models.Unit{}, ErrUnitNameTaken
		}

		unit.Status = models.UnitAvailable
		unit.ArchivedAt = nil
		if err := model.Save(ctx, &unit); err != nil {
			return models.Unit{}, err
		}

		err = core.LogActivity(ctx, new(prop.ID), actor, "unit.restored", "unit", unit.ID, map[string]any{"name": unit.Name})
		return unit, err
	})
	if err == nil {
		dispatchFullUnitTypeAvailability(ctx, prop.ID, unit.UnitTypeID)
	}
	return unit, err
}

func dispatchFullUnitTypeAvailability(ctx context.Context, propertyID, unitTypeID int64) {
	today := core.PropertyToday(ctx, propertyID)
	_ = event.Dispatch(ctx, events.ChannelARIDirty{
		PropertyID: propertyID, UnitTypeID: unitTypeID, Kind: models.ARIKindAvailability,
		From: today, To: today.AddDays(ChannelARIHorizonDays),
	})
}

func guardUnitTypeChange(ctx context.Context, prop *models.Property, unitID, newTypeID int64) error {
	targetType, err := model.Query[models.UnitType]().WhereEq("id", newTypeID).WhereEq("property_id", prop.ID).First(ctx)
	if db.IsNotFound(err) {
		return ErrUnitTypeInactiveForNew
	}
	if err != nil {
		return err
	}
	if targetType.IsArchived() {
		return ErrUnitTypeInactiveForNew
	}

	if !targetType.IsBedType() {
		hasBeds, err := db.SelectOne[bool](ctx, "select exists(select 1 from beds where unit_id = ?)", unitID)
		if err != nil {
			return err
		}
		if hasBeds {
			return ErrUnitHasBedsCannotSellUnit
		}
	}

	hasStays, err := db.SelectOne[bool](ctx, `
		select exists(
			select 1 from stay_nights sn
			join stays s on s.id = sn.stay_id
			where s.property_id = ?
			  and (sn.unit_id = ? or sn.bed_id in (select id from beds where unit_id = ?))
			  and sn.date >= ?
			  and s.status in ('confirmed', 'checked_in', 'checked_out')
			union all
			select 1 from stays s
			where s.property_id = ? and s.unit_id = ? and s.stay_type = 'day_use'
			  and (s.status = 'checked_in' or
			       (s.arrival_date >= ? and s.status in ('confirmed', 'checked_out')))
		)
	`, prop.ID, unitID, unitID, prop.BusinessDate, prop.ID, unitID, prop.BusinessDate)
	if err != nil {
		return err
	}
	if hasStays {
		return ErrUnitHasAssignedFuture
	}

	return nil
}

func ensureActiveUnitType(ctx context.Context, propertyID, unitTypeID int64) error {
	ut, err := model.Query[models.UnitType]().WhereEq("id", unitTypeID).WhereEq("property_id", propertyID).First(ctx)
	if db.IsNotFound(err) {
		return ErrUnitTypeInactiveForNew
	}
	if err != nil {
		return err
	}
	if ut.IsArchived() {
		return ErrUnitTypeInactiveForNew
	}
	return nil
}

func ensureUnitGroupBelongs(ctx context.Context, propertyID int64, groupID *int64) error {
	if groupID == nil {
		return nil
	}
	_, err := model.Query[models.UnitGroup]().WhereEq("id", *groupID).WhereEq("property_id", propertyID).First(ctx)
	return err
}

func unitGroupNameTaken(ctx context.Context, propertyID int64, name string, ignoreID int64) (bool, error) {
	return db.SelectOne[bool](ctx, `
		select exists(select 1 from unit_groups where property_id = ? and lower(name) = lower(?) and id <> ?)
	`, propertyID, name, ignoreID)
}

func unitNameTaken(ctx context.Context, propertyID int64, name string, ignoreID int64) (bool, error) {
	return db.SelectOne[bool](ctx, `
		select exists(select 1 from units where property_id = ? and archived_at is null and lower(name) = lower(?) and id <> ?)
	`, propertyID, name, ignoreID)
}
