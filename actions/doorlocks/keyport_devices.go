package doorlocks

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"math/big"
	"strings"
	"time"
	"unicode"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions/access/apitokens"
	"app/actions/core"
	"app/models"
	"app/services"
)

const pairingAlphabet = "ABCDEFGHJKMNPQRSTUVWXYZ23456789"

var ErrKeyportDeviceNotRevoked = errors.New("Revoke the computer first, then remove it.")

type KeyportAPIErrorValue struct {
	Code models.KeyportAPIError
}

func (e KeyportAPIErrorValue) Error() string { return e.Code.Message() }

type KeyportPairingResult struct {
	DeviceID     string `json:"device_id"`
	DeviceToken  string `json:"device_token"`
	PropertyCode string `json:"property_code"`
	PropertyName string `json:"property_name"`
	PollSeconds  int    `json:"poll_seconds"`
}

type KeyportReaderInput struct {
	Kind  string `json:"kind"`
	State string `json:"state"`
}

type KeyportHeartbeatInput struct {
	AgentVersion      *string
	Simulator         bool
	Readers           []KeyportReaderInput
	ClientCodePresent bool
}

func CreateKeyportPairingCode(ctx context.Context, prop *models.Property, actor *models.User) (string, time.Time, error) {
	code := generatePairingCode()
	expiresAt := date.Now(ctx).Add(time.Duration(services.From(ctx).KeyportPairingMinutes) * time.Minute)
	err := db.Transaction(ctx, func(ctx context.Context) error {
		var createdBy *int64
		if actor != nil {
			createdBy = new(actor.ID)
		}
		row := models.KeyportPairingCode{
			PropertyID: prop.ID,
			CreatedBy:  createdBy,
			CodeHash:   sha256Hex(code),
			ExpiresAt:  expiresAt,
		}
		if err := model.Create(ctx, &row); err != nil {
			return err
		}
		return core.LogActivity(ctx, new(prop.ID), actor, "door-locks.keyport-code-created", "property", prop.ID, nil)
	})
	return code, expiresAt, err
}

func PairKeyportDevice(ctx context.Context, code, deviceName string, platform, agentVersion *string) (KeyportPairingResult, error) {
	canon := canonicalPairingCode(code)
	if canon == "" {
		return KeyportPairingResult{}, KeyportAPIErrorValue{Code: models.KeyportErrInvalidPairingCode}
	}
	return db.TransactionValue(ctx, func(ctx context.Context) (KeyportPairingResult, error) {
		row, err := model.Query[models.KeyportPairingCode]().WhereEq("code_hash", sha256Hex(canon)).LockForUpdate().First(ctx)
		if db.IsNotFound(err) {
			return KeyportPairingResult{}, KeyportAPIErrorValue{Code: models.KeyportErrInvalidPairingCode}
		}
		if err != nil {
			return KeyportPairingResult{}, err
		}
		now := date.Now(ctx)
		if row.UsedAt != nil {
			return KeyportPairingResult{}, KeyportAPIErrorValue{Code: models.KeyportErrPairingCodeUsed}
		}
		if !row.ExpiresAt.After(now) {
			return KeyportPairingResult{}, KeyportAPIErrorValue{Code: models.KeyportErrPairingCodeExpired}
		}
		prop, err := model.Find[models.Property](ctx, row.PropertyID)
		if err != nil {
			return KeyportPairingResult{}, err
		}
		allowed, err := AllowsProvider(ctx, &prop, models.LockProviderELock)
		if err != nil {
			return KeyportPairingResult{}, err
		}
		if !allowed || prop.Status == models.PropertySuspended {
			return KeyportPairingResult{}, KeyportAPIErrorValue{Code: models.KeyportErrDoorLocksDisabled}
		}
		return finishKeyportPairingTx(ctx, &prop, &row, strings.TrimSpace(deviceName), platform, agentVersion, now)
	})
}

func finishKeyportPairingTx(
	ctx context.Context,
	prop *models.Property,
	row *models.KeyportPairingCode,
	deviceName string,
	platform, agentVersion *string,
	now time.Time,
) (KeyportPairingResult, error) {
	token, plain, err := apitokens.IssueTx(ctx, prop.ID, nil, deviceName, models.APIAbilityKeyport)
	if err != nil {
		return KeyportPairingResult{}, err
	}
	device := models.KeyportDevice{
		PublicID:     newKeyportPublicID("dev_"),
		PropertyID:   prop.ID,
		APITokenID:   token.ID,
		Name:         deviceName,
		Platform:     core.TrimOptional(platform),
		AgentVersion: core.TrimOptional(agentVersion),
		LastSeenAt:   &now,
	}
	if err := model.Create(ctx, &device); err != nil {
		return KeyportPairingResult{}, err
	}
	row.UsedAt = &now
	row.DeviceID = new(device.ID)
	if err := model.Save(ctx, row); err != nil {
		return KeyportPairingResult{}, err
	}
	if err := core.LogActivity(ctx, new(prop.ID), nil, "door-locks.keyport-paired", "keyport_device", device.ID, nil); err != nil {
		return KeyportPairingResult{}, err
	}
	return KeyportPairingResult{
		DeviceID:     device.PublicID,
		DeviceToken:  plain,
		PropertyCode: prop.Code,
		PropertyName: prop.Name,
		PollSeconds:  services.From(ctx).KeyportPollSeconds,
	}, nil
}

func RecordKeyportHeartbeat(ctx context.Context, device *models.KeyportDevice, input KeyportHeartbeatInput) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		now := date.Now(ctx)
		version := device.AgentVersion
		if v := core.TrimOptional(input.AgentVersion); v != nil {
			version = v
		}
		_, err := db.Table("keyport_devices").WhereEq("id", device.ID).WhereEq("property_id", device.PropertyID).Update(ctx, db.Values{
			"last_seen_at":        now,
			"agent_version":       version,
			"simulator":           input.Simulator,
			"client_code_present": input.ClientCodePresent,
			"updated_at":          now,
		})
		if err != nil {
			return err
		}
		device.LastSeenAt = &now
		device.AgentVersion = version
		device.Simulator = input.Simulator
		device.ClientCodePresent = input.ClientCodePresent
		return replaceDeviceReadersTx(ctx, device.ID, device.PropertyID, input.Readers)
	})
}

func replaceDeviceReadersTx(ctx context.Context, deviceID, propertyID int64, readers []KeyportReaderInput) error {
	if _, err := db.Exec(ctx, "delete from keyport_device_readers where keyport_device_id = ? and property_id = ?", deviceID, propertyID); err != nil {
		return err
	}
	seen := make(map[string]bool, len(readers))
	for _, r := range readers {
		kind, state := strings.TrimSpace(r.Kind), strings.TrimSpace(r.State)
		if kind == "" || state == "" || seen[kind] {
			continue
		}
		seen[kind] = true
		row := models.KeyportDeviceReader{KeyportDeviceID: deviceID, PropertyID: propertyID, Kind: kind, State: state}
		if err := model.Create(ctx, &row); err != nil {
			return err
		}
	}
	return nil
}

func RevokeKeyportDevice(ctx context.Context, prop *models.Property, actor *models.User, deviceID int64) (bool, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (bool, error) {
		device, err := model.Query[models.KeyportDevice]().WhereEq("id", deviceID).WhereEq("property_id", prop.ID).LockForUpdate().First(ctx)
		if err != nil {
			return false, err
		}
		if device.RevokedAt != nil {
			return false, nil
		}
		now := date.Now(ctx)
		device.RevokedAt = &now
		if err := model.Save(ctx, &device); err != nil {
			return false, err
		}
		if _, err := apitokens.RevokeTx(ctx, prop.ID, actor, device.APITokenID); err != nil {
			return false, err
		}
		err = core.LogActivity(ctx, new(prop.ID), actor, "door-locks.keyport-revoked", "keyport_device", device.ID, nil)
		return err == nil, err
	})
}

func RemoveKeyportDevice(ctx context.Context, prop *models.Property, actor *models.User, deviceID int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		device, err := model.Query[models.KeyportDevice]().WhereEq("id", deviceID).WhereEq("property_id", prop.ID).LockForUpdate().First(ctx)
		if err != nil {
			return err
		}
		if device.RevokedAt == nil {
			return ErrKeyportDeviceNotRevoked
		}
		if err := core.LogActivity(ctx, new(prop.ID), actor, "door-locks.keyport-removed", "keyport_device", device.ID, nil); err != nil {
			return err
		}
		_, err = db.Exec(ctx, "delete from keyport_devices where id = ? and property_id = ?", device.ID, prop.ID)
		return err
	})
}

func FindActiveKeyportDeviceByToken(ctx context.Context, propertyID, tokenID int64) (models.KeyportDevice, error) {
	return model.Query[models.KeyportDevice]().
		WhereEq("property_id", propertyID).WhereEq("api_token_id", tokenID).WhereNull("revoked_at").First(ctx)
}

func generatePairingCode() string {
	var b strings.Builder
	limit := big.NewInt(int64(len(pairingAlphabet)))
	for i := range 8 {
		if i == 4 {
			b.WriteByte('-')
		}
		n, _ := rand.Int(rand.Reader, limit)
		b.WriteByte(pairingAlphabet[n.Int64()])
	}
	return b.String()
}

func canonicalPairingCode(raw string) string {
	var b strings.Builder
	for _, r := range strings.ToUpper(raw) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
		}
	}
	s := b.String()
	if len(s) != 8 {
		return ""
	}
	return s[:4] + "-" + s[4:]
}

func newKeyportPublicID(prefix string) string {
	buf := make([]byte, 12)
	_, _ = rand.Read(buf)
	return prefix + strings.ToUpper(hex.EncodeToString(buf))
}

func sha256Hex(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}
