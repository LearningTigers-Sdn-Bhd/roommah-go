package housekeeping

import (
	"context"
	"errors"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions/core"
	"app/models"
)

var (
	ErrBedStatusInvalid           = errors.New("choose a valid housekeeping status")
	ErrBedStatusTransitionInvalid = errors.New("cannot move this bed to the requested housekeeping status")
	ErrBedBlockedForCleaning      = errors.New("this bed or dorm unit is blocked and cannot change housekeeping status")
)

func UpdateBedHousekeepingStatus(
	ctx context.Context,
	prop *models.Property,
	actor *models.User,
	unitID, bedID int64,
	next models.HousekeepingStatus,
	canInspect bool,
) (models.Bed, error) {
	if !next.Valid() {
		return models.Bed{}, ErrBedStatusInvalid
	}
	if next == models.HousekeepingInspected && !canInspect {
		return models.Bed{}, ErrInspectPermissionRequired
	}
	return db.TransactionValue(ctx, func(ctx context.Context) (models.Bed, error) {
		unit, err := db.SelectOne[models.Unit](ctx, "select * from units where id = ? and property_id = ? for update", unitID, prop.ID)
		if err != nil {
			return models.Bed{}, err
		}
		bed, err := db.SelectOne[models.Bed](ctx, "select * from beds where id = ? and unit_id = ? and archived_at is null for update", bedID, unit.ID)
		if err != nil {
			return models.Bed{}, err
		}
		blocked, err := isBedBlockedOnDate(ctx, prop.ID, unit.ID, bed.ID, prop.BusinessDate)
		if err != nil {
			return models.Bed{}, err
		}
		if blocked {
			return models.Bed{}, ErrBedBlockedForCleaning
		}
		if !bed.HousekeepingStatus.CanTransitionTo(next) {
			return models.Bed{}, ErrBedStatusTransitionInvalid
		}
		prev := bed.HousekeepingStatus
		now := date.Now(ctx)
		bed.HousekeepingStatus = next
		bed.StatusChangedAt = &now
		if actor != nil {
			bed.StatusChangedBy = new(actor.ID)
		}
		if err := model.Save(ctx, &bed); err != nil {
			return models.Bed{}, err
		}
		if err := SyncDormUnitStatusTx(ctx, prop.ID, unit.ID); err != nil {
			return models.Bed{}, err
		}
		err = core.LogActivity(ctx, new(prop.ID), actor, "bed_status.changed", "bed", bed.ID, map[string]any{
			"unit_id": unit.ID, "from": prev, "to": next,
		})
		return bed, err
	})
}

// UpdateUnitHousekeepingStatus sets a unit's housekeeping status; for dorm units, every active bed takes the same status.
func UpdateUnitHousekeepingStatus(
	ctx context.Context,
	prop *models.Property,
	actor *models.User,
	unitID int64,
	next models.HousekeepingStatus,
	canInspect bool,
) (models.Unit, error) {
	if !next.Valid() {
		return models.Unit{}, ErrBedStatusInvalid
	}
	if next == models.HousekeepingInspected && !canInspect {
		return models.Unit{}, ErrInspectPermissionRequired
	}
	return db.TransactionValue(ctx, func(ctx context.Context) (models.Unit, error) {
		unit, err := db.SelectOne[models.Unit](ctx, "select * from units where id = ? and property_id = ? and archived_at is null for update", unitID, prop.ID)
		if err != nil {
			return models.Unit{}, err
		}
		blocked, err := isUnitBlockedOnDate(ctx, prop.ID, unit.ID, prop.BusinessDate)
		if err != nil {
			return models.Unit{}, err
		}
		if blocked {
			return models.Unit{}, ErrUnitBlockedForCleaning
		}
		now := date.Now(ctx)
		prev := unit.HousekeepingStatus
		unit.HousekeepingStatus = next
		if err := model.Save(ctx, &unit); err != nil {
			return models.Unit{}, err
		}
		if err := setActiveDormBedsStatusTx(ctx, unit.ID, next, actor, now); err != nil {
			return models.Unit{}, err
		}
		err = core.LogActivity(ctx, new(prop.ID), actor, "unit_status.changed", "unit", unit.ID, map[string]any{
			"from": prev, "to": next,
		})
		return unit, err
	})
}

// SyncDormUnitStatusTx updates a dorm unit's housekeeping_status from its active beds:
// Dirty if any active bed is dirty, Inspected if every active bed is inspected, else Clean.
func SyncDormUnitStatusTx(ctx context.Context, propertyID, unitID int64) error {
	statuses, err := db.Select[models.HousekeepingStatus](ctx, `
		select housekeeping_status from beds where unit_id = ? and archived_at is null
	`, unitID)
	if err != nil || len(statuses) == 0 {
		return err
	}
	target := models.HousekeepingClean
	allInspected := true
	for _, s := range statuses {
		if s == models.HousekeepingDirty {
			target = models.HousekeepingDirty
			allInspected = false
			break
		}
		if s != models.HousekeepingInspected {
			allInspected = false
		}
	}
	if allInspected {
		target = models.HousekeepingInspected
	}
	_, err = db.Exec(ctx, `
		update units set housekeeping_status = ?, updated_at = now()
		where id = ? and property_id = ? and housekeeping_status <> ?
	`, string(target), unitID, propertyID, string(target))
	return err
}

// MarkBedDirtyFromAuditTx marks one checked-in bed dirty during night audit, syncs its dorm unit, and creates a turnover task.
func MarkBedDirtyFromAuditTx(ctx context.Context, propertyID, bedID int64, stayID *int64, nextDate date.Date) error {
	bed, err := db.SelectOne[models.Bed](ctx, `
		select b.* from beds b join units u on u.id = b.unit_id
		where b.id = ? and u.property_id = ?
	`, bedID, propertyID)
	if err != nil {
		return err
	}
	now := date.Now(ctx)
	if _, err := db.Exec(ctx, "update beds set housekeeping_status = 'dirty', status_changed_at = ?, updated_at = ? where id = ?", now, now, bed.ID); err != nil {
		return err
	}
	if err := SyncDormUnitStatusTx(ctx, propertyID, bed.UnitID); err != nil {
		return err
	}
	return CreateTurnoverTaskFromAudit(ctx, propertyID, bed.UnitID, stayID, nextDate)
}

func setActiveDormBedsStatusTx(ctx context.Context, unitID int64, status models.HousekeepingStatus, actor *models.User, now any) error {
	var actorID *int64
	if actor != nil {
		actorID = new(actor.ID)
	}
	_, err := db.Exec(ctx, `
		update beds
		set housekeeping_status = ?, status_changed_by = ?, status_changed_at = ?, updated_at = ?
		where unit_id = ? and archived_at is null
	`, string(status), actorID, now, now, unitID)
	return err
}

func isBedBlockedOnDate(ctx context.Context, propertyID, unitID, bedID int64, d date.Date) (bool, error) {
	return db.SelectOne[bool](ctx, `
		select exists(
			select 1 from unit_blocks
			where property_id = ? and unit_id = ? and (bed_id is null or bed_id = ?)
			  and completed_at is null and starts_on <= ? and ends_on >= ?
		)
	`, propertyID, unitID, bedID, d, d)
}
