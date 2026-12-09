package doorlocks

import (
	"context"
	"crypto/md5"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	"go.laravel.com/crypt"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions/core"
	"app/integrations/ttlock"
	"app/models"
	"app/services"
)

var (
	ErrDoorLockNotConnected   = errors.New("connect a TTLock account first")
	ErrDoorLockGatewayNeeded  = errors.New("this action needs a TTLock gateway installed at the lock")
	ErrDoorLockUnitAlreadySet = errors.New("this unit is already linked to another lock")
	ErrDoorLockPasswordNeeded = errors.New("enter your TTLock account password to connect")
	ErrNotTTLock              = errors.New("that lock does not support TTLock actions")
)

type SaveDoorLockConnectionInput struct {
	Username       string
	Password       string
	Enabled        bool
	PasscodeMode   models.PasscodeMode
	PasscodeLength int
	IssueTiming    models.PasscodeIssueTiming
}

func SaveDoorLockConnection(ctx context.Context, prop *models.Property, actor *models.User, input SaveDoorLockConnectionInput) (models.DoorLockConnection, error) {
	svc := services.From(ctx)
	if !svc.TTLockConfigured() {
		return models.DoorLockConnection{}, ttlock.ErrNotConfigured
	}
	existing, err := model.Query[models.DoorLockConnection]().WhereEq("property_id", prop.ID).First(ctx)
	isNew := db.IsNotFound(err)
	if err != nil && !isNew {
		return models.DoorLockConnection{}, err
	}

	mode, timing, length := normalizeDoorLockSettings(input)
	now := date.Now(ctx)
	accEnc, refEnc, expiresAt, err := resolveTTLockTokens(ctx, svc, existing, isNew, input.Username, input.Password, now)
	if err != nil {
		return models.DoorLockConnection{}, err
	}

	conn := existing
	if isNew {
		conn = models.DoorLockConnection{PropertyID: prop.ID}
	}
	conn.TTLockUsername = strings.TrimSpace(input.Username)
	conn.AccessTokenEncrypted = accEnc
	conn.RefreshTokenEncrypted = refEnc
	conn.TokenExpiresAt = expiresAt
	conn.Enabled = input.Enabled
	conn.PasscodeMode = mode
	conn.PasscodeLength = length
	conn.IssueTiming = timing
	conn.LastTestedAt = &now
	conn.LastError = nil

	if isNew {
		err = model.Create(ctx, &conn)
	} else {
		err = model.Save(ctx, &conn)
	}
	if err != nil {
		return models.DoorLockConnection{}, err
	}
	// Never log password or tokens.
	_ = core.LogActivity(ctx, new(prop.ID), actor, "door_lock.connection_saved", "door_lock_connection", conn.ID, map[string]any{
		"enabled": conn.Enabled, "mode": conn.PasscodeMode, "timing": conn.IssueTiming,
	})
	return conn, nil
}

func normalizeDoorLockSettings(input SaveDoorLockConnectionInput) (models.PasscodeMode, models.PasscodeIssueTiming, int) {
	mode := input.PasscodeMode
	if mode != models.PasscodeModeCustom {
		mode = models.PasscodeModeGenerated
	}
	timing := input.IssueTiming
	if timing != models.PasscodeTimingPreArrival {
		timing = models.PasscodeTimingCheckIn
	}
	length := input.PasscodeLength
	if length < 4 || length > 9 {
		length = 6
	}
	return mode, timing, length
}

func resolveTTLockTokens(
	ctx context.Context,
	svc *services.Services,
	existing models.DoorLockConnection,
	isNew bool,
	username, password string,
	now time.Time,
) (string, string, time.Time, error) {
	if strings.TrimSpace(password) == "" {
		if isNew {
			return "", "", time.Time{}, ErrDoorLockPasswordNeeded
		}
		return existing.AccessTokenEncrypted, existing.RefreshTokenEncrypted, existing.TokenExpiresAt, nil
	}
	sum := md5.Sum([]byte(password))
	tok, err := svc.TTLock.Authenticate(ctx, username, hex.EncodeToString(sum[:]))
	if err != nil {
		return "", "", time.Time{}, err
	}
	accEnc, err := crypt.EncryptString(ctx, tok.AccessToken)
	if err != nil {
		return "", "", time.Time{}, err
	}
	refEnc, err := crypt.EncryptString(ctx, tok.RefreshToken)
	if err != nil {
		return "", "", time.Time{}, err
	}
	ttl := tok.ExpiresIn
	if ttl <= 0 {
		ttl = 7776000
	}
	return accEnc, refEnc, now.Add(time.Duration(ttl) * time.Second), nil
}

func EnsureValidTTLockToken(ctx context.Context, conn *models.DoorLockConnection) (string, error) {
	svc := services.From(ctx)
	if !svc.TTLockConfigured() {
		return "", ttlock.ErrNotConfigured
	}
	now := date.Now(ctx)
	if conn.TokenExpiresAt.After(now.Add(5 * time.Minute)) {
		return crypt.DecryptString(ctx, conn.AccessTokenEncrypted)
	}
	refreshPlain, err := crypt.DecryptString(ctx, conn.RefreshTokenEncrypted)
	if err != nil {
		return "", err
	}
	tok, err := svc.TTLock.RefreshToken(ctx, refreshPlain)
	if err != nil {
		msg := err.Error()
		conn.LastError = &msg
		_ = model.Save(ctx, conn)
		return "", err
	}
	accEnc, err := crypt.EncryptString(ctx, tok.AccessToken)
	if err != nil {
		return "", err
	}
	refEnc := conn.RefreshTokenEncrypted
	if strings.TrimSpace(tok.RefreshToken) != "" {
		if enc, err := crypt.EncryptString(ctx, tok.RefreshToken); err == nil {
			refEnc = enc
		}
	}
	ttl := tok.ExpiresIn
	if ttl <= 0 {
		ttl = 7776000
	}
	conn.AccessTokenEncrypted = accEnc
	conn.RefreshTokenEncrypted = refEnc
	conn.TokenExpiresAt = now.Add(time.Duration(ttl) * time.Second)
	conn.LastError = nil
	if err := model.Save(ctx, conn); err != nil {
		return "", err
	}
	return tok.AccessToken, nil
}

func SyncDoorLocks(ctx context.Context, prop *models.Property, actor *models.User) (int, error) {
	conn, err := model.Query[models.DoorLockConnection]().WhereEq("property_id", prop.ID).First(ctx)
	if db.IsNotFound(err) {
		return 0, ErrDoorLockNotConnected
	}
	if err != nil {
		return 0, err
	}
	token, err := EnsureValidTTLockToken(ctx, &conn)
	if err != nil {
		return 0, err
	}
	devices, err := services.From(ctx).TTLock.ListLocks(ctx, token, 1, 200)
	if err != nil {
		msg := err.Error()
		conn.LastError = &msg
		_ = model.Save(ctx, &conn)
		return 0, err
	}

	now := date.Now(ctx)
	for _, dev := range devices {
		name := strings.TrimSpace(dev.LockAlias)
		if name == "" {
			name = strings.TrimSpace(dev.LockName)
		}
		if name == "" {
			name = fmt.Sprintf("Lock %d", dev.LockID)
		}
		existing, findErr := model.Query[models.DoorLock]().
			WhereEq("property_id", prop.ID).WhereEq("provider", models.LockProviderTTLock).WhereEq("ttlock_lock_id", dev.LockID).First(ctx)
		if findErr == nil {
			existing.Name = name
			existing.BatteryPercent = new(dev.ElectricQuantity)
			existing.HasGateway = dev.HasGateway == 1
			existing.SyncedAt = &now
			if err := model.Save(ctx, &existing); err != nil {
				return 0, err
			}
			continue
		}
		lock := models.DoorLock{
			PropertyID: prop.ID, Provider: models.LockProviderTTLock, TTLockLockID: new(dev.LockID), Name: name,
			BatteryPercent: new(dev.ElectricQuantity), HasGateway: dev.HasGateway == 1, SyncedAt: &now,
		}
		if err := model.Create(ctx, &lock); err != nil {
			return 0, err
		}
	}
	conn.LastTestedAt = &now
	conn.LastError = nil
	_ = model.Save(ctx, &conn)
	_ = core.LogActivity(ctx, new(prop.ID), actor, "door_lock.synced", "door_lock_connection", conn.ID, map[string]any{"count": len(devices)})
	return len(devices), nil
}

func LinkDoorLockUnit(ctx context.Context, prop *models.Property, actor *models.User, lockID int64, unitID *int64) (models.DoorLock, error) {
	lock, err := model.Query[models.DoorLock]().WhereEq("id", lockID).WhereEq("property_id", prop.ID).First(ctx)
	if err != nil {
		return models.DoorLock{}, err
	}
	if unitID != nil && *unitID > 0 {
		unit, err := model.Query[models.Unit]().WhereEq("id", *unitID).WhereEq("property_id", prop.ID).WhereNull("archived_at").First(ctx)
		if err != nil {
			return models.DoorLock{}, err
		}
		inUse, err := db.SelectOne[bool](ctx, `
			select exists(select 1 from door_locks where property_id = ? and unit_id = ? and id <> ?)
		`, prop.ID, unit.ID, lock.ID)
		if err != nil {
			return models.DoorLock{}, err
		}
		if inUse {
			return models.DoorLock{}, ErrDoorLockUnitAlreadySet
		}
		lock.UnitID = new(unit.ID)
	} else {
		lock.UnitID = nil
	}
	if err := model.Save(ctx, &lock); err != nil {
		return models.DoorLock{}, err
	}
	_ = core.LogActivity(ctx, new(prop.ID), actor, "door_lock.unit_linked", "door_lock", lock.ID, map[string]any{"unit_id": lock.UnitID})
	return lock, nil
}

func UnlockDoorLock(ctx context.Context, prop *models.Property, actor *models.User, lockID int64) error {
	lock, err := model.Query[models.DoorLock]().WhereEq("id", lockID).WhereEq("property_id", prop.ID).First(ctx)
	if err != nil {
		return err
	}
	if !lock.IsTTLock() || lock.TTLockLockID == nil {
		return ErrNotTTLock
	}
	if !lock.HasGateway {
		return ErrDoorLockGatewayNeeded
	}
	conn, err := model.Query[models.DoorLockConnection]().WhereEq("property_id", prop.ID).First(ctx)
	if db.IsNotFound(err) {
		return ErrDoorLockNotConnected
	}
	if err != nil {
		return err
	}
	token, err := EnsureValidTTLockToken(ctx, &conn)
	if err != nil {
		return err
	}
	if err := services.From(ctx).TTLock.Unlock(ctx, token, *lock.TTLockLockID); err != nil {
		return err
	}
	return core.LogActivity(ctx, new(prop.ID), actor, "door_lock.unlocked", "door_lock", lock.ID, map[string]any{"lock_name": lock.Name})
}
