package doorlocks

import (
	"context"
	"errors"

	"go.laravel.com/db"
	"go.laravel.com/feature"
	"go.laravel.com/model"

	"app/actions/core"
	"app/features"
	"app/models"
)

var ErrNoDoorLockProvider = errors.New("Keep at least one door lock provider turned on.")

func AllowsProvider(ctx context.Context, prop *models.Property, provider models.LockProvider) (bool, error) {
	if prop == nil || !models.IsValidLockProvider(provider) {
		return false, nil
	}
	active, err := feature.For(prop).Active(ctx, features.DoorLocks)
	if err != nil || !active {
		return false, err
	}
	setting, err := model.Query[models.PropertySetting]().WhereEq("property_id", prop.ID).First(ctx)
	if db.IsNotFound(err) {
		return true, nil
	}
	if err != nil {
		return false, err
	}
	if provider == models.LockProviderTTLock {
		return setting.DoorLockTTLockEnabled, nil
	}
	return setting.DoorLockELockEnabled, nil
}

func AllowedProviders(ctx context.Context, prop *models.Property) ([]models.LockProvider, error) {
	active, err := feature.For(prop).Active(ctx, features.DoorLocks)
	if err != nil || !active {
		return nil, err
	}
	setting, err := model.Query[models.PropertySetting]().WhereEq("property_id", prop.ID).First(ctx)
	if db.IsNotFound(err) {
		return []models.LockProvider{models.LockProviderTTLock, models.LockProviderELock}, nil
	}
	if err != nil {
		return nil, err
	}
	out := make([]models.LockProvider, 0, 2)
	if setting.DoorLockTTLockEnabled {
		out = append(out, models.LockProviderTTLock)
	}
	if setting.DoorLockELockEnabled {
		out = append(out, models.LockProviderELock)
	}
	return out, nil
}

func UpdateDoorLockProviders(ctx context.Context, actor *models.User, prop *models.Property, ttlockOn, elockOn bool) error {
	if !ttlockOn && !elockOn {
		return ErrNoDoorLockProvider
	}
	return db.Transaction(ctx, func(ctx context.Context) error {
		if _, err := core.EnsurePropertySettings(ctx, prop.ID); err != nil {
			return err
		}
		_, err := db.Table("property_settings").WhereEq("property_id", prop.ID).Update(ctx, db.Values{
			"door_lock_ttlock_enabled": ttlockOn,
			"door_lock_elock_enabled":  elockOn,
		})
		if err != nil {
			return err
		}
		return core.LogActivity(ctx, new(prop.ID), actor, "door_lock.providers_updated", "property", prop.ID, map[string]any{
			"ttlock": ttlockOn, "elock": elockOn,
		})
	})
}
