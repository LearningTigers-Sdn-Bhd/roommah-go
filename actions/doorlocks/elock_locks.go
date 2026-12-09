package doorlocks

import (
	"context"
	"errors"
	"regexp"
	"strconv"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions/core"
	"app/models"
)

var (
	ErrInvalidLockNo      = errors.New("Use building.floor.room, for example 1.2.203. Building and floor are 1 to 255.")
	ErrLockNoTaken        = errors.New("That lock number is already used at this property.")
	ErrNotELock           = errors.New("That lock does not use key cards.")
	ErrELockUnitInvalid   = errors.New("That unit is not available or already has a lock.")
	ErrELockHasWaitingJob = errors.New("A key card job is waiting at this lock. Cancel it first.")
	ErrELockHeldByGuest   = errors.New("A guest who is still checked in has a card for this lock. Erase it first, or wait for check-out.")
	elockNoPattern        = regexp.MustCompile(`^(\d{1,3})\.(\d{1,3})\.(\d{1,6})(?:\.(\d{1,3}))?$`)
)

func ValidateELockNo(raw string) error {
	m := elockNoPattern.FindStringSubmatch(strings.TrimSpace(raw))
	if m == nil {
		return ErrInvalidLockNo
	}
	building, _ := strconv.Atoi(m[1])
	floor, _ := strconv.Atoi(m[2])
	if building < 1 || building > 255 || floor < 1 || floor > 255 {
		return ErrInvalidLockNo
	}
	if m[4] != "" {
		subroom, _ := strconv.Atoi(m[4])
		if subroom > 127 {
			return ErrInvalidLockNo
		}
	}
	return nil
}

func AddELockLock(ctx context.Context, prop *models.Property, actor *models.User, name, lockNo string, unitID *int64) (models.DoorLock, error) {
	name, lockNo = strings.TrimSpace(name), strings.TrimSpace(lockNo)
	if err := ValidateELockNo(lockNo); err != nil {
		return models.DoorLock{}, err
	}
	return db.TransactionValue(ctx, func(ctx context.Context) (models.DoorLock, error) {
		if err := ensureELockUniqueAndUnit(ctx, prop.ID, 0, lockNo, unitID); err != nil {
			return models.DoorLock{}, err
		}
		now := date.Now(ctx)
		lock := models.DoorLock{
			PropertyID: prop.ID,
			UnitID:     normalizeOptionalID(unitID),
			Provider:   models.LockProviderELock,
			LockNo:     &lockNo,
			Name:       name,
			SyncedAt:   &now,
		}
		if err := model.Create(ctx, &lock); err != nil {
			return models.DoorLock{}, err
		}
		err := core.LogActivity(ctx, new(prop.ID), actor, "door-locks.elock-added", "door_lock", lock.ID, map[string]any{
			"lock_no": lockNo, "unit_id": lock.UnitID,
		})
		return lock, err
	})
}

func UpdateELockLock(ctx context.Context, prop *models.Property, actor *models.User, lockID int64, name, lockNo string, unitID *int64) (models.DoorLock, error) {
	name, lockNo = strings.TrimSpace(name), strings.TrimSpace(lockNo)
	if err := ValidateELockNo(lockNo); err != nil {
		return models.DoorLock{}, err
	}
	return db.TransactionValue(ctx, func(ctx context.Context) (models.DoorLock, error) {
		lock, err := model.Query[models.DoorLock]().WhereEq("id", lockID).WhereEq("property_id", prop.ID).LockForUpdate().First(ctx)
		if err != nil {
			return models.DoorLock{}, err
		}
		if !lock.IsELock() {
			return models.DoorLock{}, ErrNotELock
		}
		if err := ensureELockUniqueAndUnit(ctx, prop.ID, lock.ID, lockNo, unitID); err != nil {
			return models.DoorLock{}, err
		}
		lock.Name = name
		lock.LockNo = &lockNo
		lock.UnitID = normalizeOptionalID(unitID)
		if err := model.Save(ctx, &lock); err != nil {
			return models.DoorLock{}, err
		}
		err = core.LogActivity(ctx, new(prop.ID), actor, "door-locks.elock-updated", "door_lock", lock.ID, map[string]any{
			"lock_no": lockNo, "unit_id": lock.UnitID,
		})
		return lock, err
	})
}

func RemoveELockLock(ctx context.Context, prop *models.Property, actor *models.User, lockID int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		lock, err := model.Query[models.DoorLock]().WhereEq("id", lockID).WhereEq("property_id", prop.ID).LockForUpdate().First(ctx)
		if err != nil {
			return err
		}
		if !lock.IsELock() {
			return ErrNotELock
		}
		waiting, err := db.SelectOne[bool](ctx, `
			select exists(select 1 from keyport_jobs where property_id = ? and door_lock_id = ? and status in ('pending', 'claimed'))
		`, prop.ID, lock.ID)
		if err != nil {
			return err
		}
		if waiting {
			return ErrELockHasWaitingJob
		}
		held, err := elockHeldByCheckedInStay(ctx, prop.ID, lock.ID)
		if err != nil {
			return err
		}
		if held {
			return ErrELockHeldByGuest
		}
		if err := core.LogActivity(ctx, new(prop.ID), actor, "door-locks.elock-removed", "door_lock", lock.ID, map[string]any{
			"lock_no": lock.LockNo,
		}); err != nil {
			return err
		}
		_, err = db.Exec(ctx, "delete from door_locks where id = ? and property_id = ?", lock.ID, prop.ID)
		return err
	})
}

func ensureELockUniqueAndUnit(ctx context.Context, propertyID, excludeLockID int64, lockNo string, unitID *int64) error {
	taken, err := db.SelectOne[bool](ctx, `
		select exists(select 1 from door_locks where property_id = ? and lock_no = ? and id <> ?)
	`, propertyID, lockNo, excludeLockID)
	if err != nil {
		return err
	}
	if taken {
		return ErrLockNoTaken
	}
	uid := normalizeOptionalID(unitID)
	if uid == nil {
		return nil
	}
	validUnit, err := db.SelectOne[bool](ctx, `
		select exists(select 1 from units where id = ? and property_id = ? and archived_at is null)
	`, *uid, propertyID)
	if err != nil {
		return err
	}
	if !validUnit {
		return ErrELockUnitInvalid
	}
	inUse, err := db.SelectOne[bool](ctx, `
		select exists(select 1 from door_locks where property_id = ? and unit_id = ? and id <> ?)
	`, propertyID, *uid, excludeLockID)
	if err != nil {
		return err
	}
	if inUse {
		return ErrELockUnitInvalid
	}
	return nil
}

func elockHeldByCheckedInStay(ctx context.Context, propertyID, lockID int64) (bool, error) {
	return db.SelectOne[bool](ctx, `
		select exists(
			select 1 from (
				select distinct on (j.stay_id) j.type
				from keyport_jobs j
				join stays s on s.id = j.stay_id and s.property_id = j.property_id
				where j.property_id = ? and j.door_lock_id = ?
				  and j.stay_id is not null and s.status = 'checked_in'
				  and j.status = 'succeeded'
				  and j.type in ('guest_card.issue', 'guest_card.rewrite', 'guest_card.erase')
				order by j.stay_id, j.id desc
			) latest
			where latest.type <> 'guest_card.erase'
		)
	`, propertyID, lockID)
}

func normalizeOptionalID(id *int64) *int64 {
	if id == nil || *id <= 0 {
		return nil
	}
	return new(*id)
}
