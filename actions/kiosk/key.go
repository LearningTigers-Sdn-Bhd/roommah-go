package kiosk

import (
	"context"
	"time"

	"go.laravel.com/crypt"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions/doorlocks"
	"app/models"
)

const pinWaitWindow = 120 * time.Second

type PinView struct {
	Status     string  `json:"status"`
	Code       *string `json:"code,omitempty"`
	ValidFrom  *string `json:"valid_from,omitempty"`
	ValidUntil *string `json:"valid_until,omitempty"`
}

type KeyResponse struct {
	Pin PinView `json:"pin"`
}

// GetStayPin reads the stay's existing queued TTLock passcode rows without making any remote lock calls.
func GetStayPin(ctx context.Context, prop *models.Property, stay models.Stay) (KeyResponse, error) {
	active, err := doorlocks.AllowsProvider(ctx, prop, models.LockProviderTTLock)
	if err != nil || !active {
		return failedPin(), err
	}
	conn, err := model.Query[models.DoorLockConnection]().WhereEq("property_id", prop.ID).First(ctx)
	if db.IsNotFound(err) || (err == nil && !conn.Enabled) {
		return failedPin(), nil
	}
	if err != nil {
		return KeyResponse{}, err
	}

	locks, err := stayDoorLocks(ctx, prop.ID, stay)
	if err != nil || len(locks) == 0 {
		return failedPin(), err
	}

	now := date.Now(ctx)
	var firstReady *models.DoorPasscode
	hasPending := false

	for _, lock := range locks {
		state, row, err := lockPinState(ctx, prop.ID, stay, lock.ID, now)
		if err != nil {
			return KeyResponse{}, err
		}
		switch state {
		case "failed":
			return failedPin(), nil
		case "pending":
			hasPending = true
		case "ready":
			if firstReady == nil {
				firstReady = row
			}
		}
	}
	if hasPending || firstReady == nil {
		return KeyResponse{Pin: PinView{Status: "pending"}}, nil
	}
	plain, err := crypt.DecryptString(ctx, *firstReady.CodeEncrypted)
	if err != nil || plain == "" {
		return failedPin(), nil
	}
	from := firstReady.StartsAt.UTC().Format(time.RFC3339)
	until := firstReady.EndsAt.UTC().Format(time.RFC3339)
	return KeyResponse{Pin: PinView{
		Status:     "ready",
		Code:       &plain,
		ValidFrom:  &from,
		ValidUntil: &until,
	}}, nil
}

func stayDoorLocks(ctx context.Context, propertyID int64, stay models.Stay) ([]models.DoorLock, error) {
	unitID := stay.UnitID
	if unitID == nil && stay.BedID != nil {
		id, err := db.SelectOne[int64](ctx, "select unit_id from beds where property_id = ? and id = ?", propertyID, *stay.BedID)
		if err == nil {
			unitID = &id
		}
	}
	if unitID == nil {
		return nil, nil
	}
	return model.Query[models.DoorLock]().WhereEq("property_id", propertyID).WhereEq("unit_id", *unitID).
		WhereEq("provider", models.LockProviderTTLock).OrderBy("id").Get(ctx)
}

func lockPinState(ctx context.Context, propertyID int64, stay models.Stay, lockID int64, now time.Time) (string, *models.DoorPasscode, error) {
	row, err := model.Query[models.DoorPasscode]().
		WhereEq("property_id", propertyID).WhereEq("stay_id", stay.ID).WhereEq("door_lock_id", lockID).
		WhereIn("status", []models.PasscodeStatus{models.PasscodePending, models.PasscodeActive, models.PasscodeFailed}).
		Where("ends_at", ">", now).
		OrderByDesc("id").First(ctx)
	if db.IsNotFound(err) {
		if stay.CheckedInAt != nil && now.Sub(*stay.CheckedInAt) < pinWaitWindow {
			return "pending", nil, nil
		}
		return "failed", nil, nil
	}
	if err != nil {
		return "failed", nil, err
	}
	switch row.Status {
	case models.PasscodeActive:
		if row.CodeEncrypted == nil || *row.CodeEncrypted == "" {
			return "failed", nil, nil
		}
		return "ready", &row, nil
	case models.PasscodePending:
		return "pending", nil, nil
	default:
		return "failed", nil, nil
	}
}

func failedPin() KeyResponse {
	return KeyResponse{Pin: PinView{Status: "failed"}}
}
