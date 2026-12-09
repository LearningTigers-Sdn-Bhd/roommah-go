package kiosk

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"math/big"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/feature"
	"go.laravel.com/model"

	"app/actions/access/apitokens"
	"app/actions/core"
	"app/features"
	"app/models"
)

const (
	pairingCodeAlphabet = "ABCDEFGHJKMNPQRSTUVWXYZ23456789"
	pairingCodeLifetime = 10 * time.Minute
	minIdleTimeout      = 15
	maxIdleTimeout      = 600
	defaultIdleTimeout  = 60
)

var (
	ErrKioskUnauthorized = errors.New("This pairing code is invalid or expired. Ask your property team for a new code.")
	ErrIdleTimeoutRange  = errors.New("Idle timeout must be between 15 and 600 seconds.")
)

type DeviceView struct {
	ID               int64              `json:"id"`
	Name             string             `json:"name"`
	DeviceName       *string            `json:"device_name"`
	Status           models.KioskStatus `json:"status"`
	PairingExpiresAt *time.Time         `json:"pairing_expires_at"`
	PairedAt         *time.Time         `json:"paired_at"`
	LastUsedAt       *time.Time         `json:"last_used_at"`
	RevokedAt        *time.Time         `json:"revoked_at"`
	CreatedAt        time.Time          `json:"created_at"`
}

type SettingsView struct {
	KeyMode            string `json:"key_mode"`
	WalkInEnabled      bool   `json:"walk_in_enabled"`
	IdleTimeoutSeconds int    `json:"idle_timeout_seconds"`
}

type PairingCreated struct {
	Kiosk       DeviceView `json:"kiosk"`
	PairingCode string     `json:"pairing_code"`
}

type PairResult struct {
	Token    string       `json:"token"`
	Property PairProperty `json:"property"`
}

type PairProperty struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

func ListDevices(ctx context.Context, prop *models.Property) ([]DeviceView, SettingsView, error) {
	rows, err := model.Query[models.Kiosk]().WhereEq("property_id", prop.ID).OrderByDesc("id").Get(ctx)
	if err != nil {
		return nil, SettingsView{}, err
	}
	now := date.Now(ctx)
	out := make([]DeviceView, len(rows))
	for i, row := range rows {
		out[i] = toDeviceView(row, now)
	}
	settings, err := GetSettings(ctx, prop.ID)
	return out, settings, err
}

func GetSettings(ctx context.Context, propertyID int64) (SettingsView, error) {
	setting, err := core.EnsurePropertySettings(ctx, propertyID)
	if err != nil {
		return SettingsView{}, err
	}
	timeout := setting.KioskIdleTimeoutSeconds
	if timeout < minIdleTimeout || timeout > maxIdleTimeout {
		timeout = defaultIdleTimeout
	}
	return SettingsView{
		KeyMode:            "pin",
		WalkInEnabled:      setting.KioskWalkInEnabled,
		IdleTimeoutSeconds: timeout,
	}, nil
}

func UpdateSettings(ctx context.Context, prop *models.Property, actor *models.User, walkInEnabled bool, idleTimeout int) (SettingsView, error) {
	if idleTimeout < minIdleTimeout || idleTimeout > maxIdleTimeout {
		return SettingsView{}, ErrIdleTimeoutRange
	}
	return db.TransactionValue(ctx, func(ctx context.Context) (SettingsView, error) {
		setting, err := core.EnsurePropertySettings(ctx, prop.ID)
		if err != nil {
			return SettingsView{}, err
		}
		setting.KioskWalkInEnabled = walkInEnabled
		setting.KioskIdleTimeoutSeconds = idleTimeout
		if err := model.Save(ctx, &setting); err != nil {
			return SettingsView{}, err
		}
		err = core.LogActivity(ctx, new(prop.ID), actor, "api-access.kiosk-settings-updated", "property", prop.ID, map[string]any{
			"fields": []string{"kiosk_walk_in_enabled", "kiosk_idle_timeout_seconds"},
		})
		return SettingsView{KeyMode: "pin", WalkInEnabled: walkInEnabled, IdleTimeoutSeconds: idleTimeout}, err
	})
}

func CreatePairing(ctx context.Context, prop *models.Property, actor *models.User, name string) (PairingCreated, error) {
	name = strings.TrimSpace(name)
	code := generatePairingCode()
	hash := hashPairingCode(code)
	now := date.Now(ctx)
	expires := now.Add(pairingCodeLifetime)

	row, err := db.TransactionValue(ctx, func(ctx context.Context) (models.Kiosk, error) {
		kiosk := models.Kiosk{
			PropertyID:       prop.ID,
			Name:             name,
			PairingCodeHash:  &hash,
			PairingExpiresAt: &expires,
		}
		if err := model.Create(ctx, &kiosk); err != nil {
			return models.Kiosk{}, err
		}
		err := core.LogActivity(ctx, new(prop.ID), actor, "api-access.kiosk-added", "kiosk", kiosk.ID, map[string]any{
			"name": name,
		})
		return kiosk, err
	})
	if err != nil {
		return PairingCreated{}, err
	}
	return PairingCreated{Kiosk: toDeviceView(row, now), PairingCode: code}, nil
}

func Pair(ctx context.Context, rawCode string, deviceName *string) (PairResult, error) {
	norm := normalizePairingCode(rawCode)
	if len(norm) != 8 {
		return PairResult{}, ErrKioskUnauthorized
	}
	hash := hashPairingCode(norm)
	cleanDevice := core.TrimOptional(deviceName)

	return db.TransactionValue(ctx, func(ctx context.Context) (PairResult, error) {
		kiosk, err := db.SelectOne[models.Kiosk](ctx, "select * from kiosks where pairing_code_hash = ? for update", hash)
		if db.IsNotFound(err) {
			return PairResult{}, ErrKioskUnauthorized
		}
		if err != nil {
			return PairResult{}, err
		}
		now := date.Now(ctx)
		if kiosk.RevokedAt != nil || kiosk.PairingExpiresAt == nil || !now.Before(*kiosk.PairingExpiresAt) {
			return PairResult{}, ErrKioskUnauthorized
		}
		prop, err := model.Find[models.Property](ctx, kiosk.PropertyID)
		if err != nil || prop.Status == models.PropertySuspended {
			return PairResult{}, ErrKioskUnauthorized
		}
		active, err := feature.For(&prop).Active(ctx, features.Kiosks)
		if err != nil {
			return PairResult{}, err
		}
		if !active {
			return PairResult{}, ErrKioskUnauthorized
		}

		token, plain, err := apitokens.IssueTx(ctx, prop.ID, nil, kiosk.Name, models.APIAbilityKiosk)
		if err != nil {
			return PairResult{}, err
		}
		kiosk.APITokenID = new(token.ID)
		kiosk.PairingCodeHash = nil
		kiosk.PairingExpiresAt = nil
		kiosk.DeviceName = cleanDevice
		kiosk.PairedAt = &now
		if err := model.Save(ctx, &kiosk); err != nil {
			return PairResult{}, err
		}
		if err := core.LogActivity(ctx, new(prop.ID), nil, "api-access.kiosk-paired", "kiosk", kiosk.ID, map[string]any{
			"device_name": cleanDevice,
		}); err != nil {
			return PairResult{}, err
		}
		return PairResult{Token: plain, Property: PairProperty{ID: prop.ID, Name: prop.Name}}, nil
	})
}

func Revoke(ctx context.Context, prop *models.Property, actor *models.User, kioskID int64) (DeviceView, error) {
	now := date.Now(ctx)
	row, err := db.TransactionValue(ctx, func(ctx context.Context) (models.Kiosk, error) {
		kiosk, err := db.SelectOne[models.Kiosk](ctx, "select * from kiosks where property_id = ? and id = ? for update", prop.ID, kioskID)
		if err != nil {
			return models.Kiosk{}, err
		}
		if kiosk.RevokedAt != nil {
			return kiosk, nil
		}
		if kiosk.APITokenID != nil {
			if _, err := apitokens.RevokeTx(ctx, prop.ID, actor, *kiosk.APITokenID); err != nil {
				return models.Kiosk{}, err
			}
		}
		kiosk.RevokedAt = &now
		kiosk.PairingCodeHash = nil
		kiosk.PairingExpiresAt = nil
		if err := model.Save(ctx, &kiosk); err != nil {
			return models.Kiosk{}, err
		}
		err = core.LogActivity(ctx, new(prop.ID), actor, "api-access.token-revoked", "kiosk", kiosk.ID, map[string]any{
			"name": kiosk.Name,
		})
		return kiosk, err
	})
	if err != nil {
		return DeviceView{}, err
	}
	return toDeviceView(row, now), nil
}

func toDeviceView(row models.Kiosk, now time.Time) DeviceView {
	return DeviceView{
		ID: row.ID, Name: row.Name, DeviceName: row.DeviceName, Status: row.StatusAt(now),
		PairingExpiresAt: row.PairingExpiresAt, PairedAt: row.PairedAt,
		LastUsedAt: row.LastUsedAt, RevokedAt: row.RevokedAt, CreatedAt: row.CreatedAt,
	}
}

func generatePairingCode() string {
	maxIdx := big.NewInt(int64(len(pairingCodeAlphabet)))
	buf := make([]byte, 8)
	for i := range buf {
		n, _ := rand.Int(rand.Reader, maxIdx)
		buf[i] = pairingCodeAlphabet[n.Int64()]
	}
	return string(buf[:4]) + "-" + string(buf[4:])
}

func normalizePairingCode(raw string) string {
	var b strings.Builder
	for _, r := range strings.ToUpper(strings.TrimSpace(raw)) {
		if r == '-' || r == ' ' {
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}

func hashPairingCode(code string) string {
	sum := sha256.Sum256([]byte(normalizePairingCode(code)))
	return hex.EncodeToString(sum[:])
}
