package doorlocks

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions/core"
	"app/models"
	"app/services"
)

const keyportFlagCheckInTime = 128

var (
	ErrKeyportLockNotInStay          = errors.New("That lock is not in this stay's unit.")
	ErrKeyportStayNotCheckedIn       = errors.New("The guest must be checked in before a card can be made.")
	ErrKeyportIdempotencyMismatch    = errors.New("That request was already used. Reload the page and try again.")
	ErrKeyportJobAlreadyWaiting      = errors.New("A key card for this stay is already waiting at the desk PC.")
	ErrKeyportDeparturePassed        = errors.New("The departure time has passed, so a card cannot be made.")
	ErrKeyportNoCardSerial           = errors.New("No card was made for this stay yet, so there is nothing to change.")
	ErrKeyportCheckInFlagUnsupported = errors.New("The check-in-time card flag is not supported yet.")
	ErrKeyportJobTypeInvalid         = errors.New("Invalid key card job type.")
)

type CreateKeyportJobInput struct {
	StayID         int64
	LockID         int64
	Type           models.KeyportJobType
	Flags          int
	IdempotencyKey string
}

func CreateKeyportJob(ctx context.Context, prop *models.Property, actor *models.User, input CreateKeyportJobInput) (models.KeyportJob, error) {
	if !models.IsValidKeyportJobType(input.Type) {
		return models.KeyportJob{}, ErrKeyportJobTypeInvalid
	}
	if input.Flags&keyportFlagCheckInTime != 0 {
		return models.KeyportJob{}, ErrKeyportCheckInFlagUnsupported
	}
	stay, lock, err := loadStayAndELock(ctx, prop.ID, input.StayID, input.LockID)
	if err != nil {
		return models.KeyportJob{}, err
	}
	return db.TransactionValue(ctx, func(ctx context.Context) (models.KeyportJob, error) {
		return createKeyportJobTx(ctx, prop, actor, stay, lock, input)
	})
}

func QueueStayKeyCards(ctx context.Context, propertyID, stayID int64) error {
	prop, err := model.Find[models.Property](ctx, propertyID)
	if err != nil || prop.Status != models.PropertyLive {
		return nil
	}
	allowed, err := AllowsProvider(ctx, &prop, models.LockProviderELock)
	if err != nil || !allowed {
		return nil
	}
	hasDevice, err := db.Table("keyport_devices").WhereEq("property_id", prop.ID).WhereNull("revoked_at").Exists(ctx)
	if err != nil || !hasDevice {
		return nil
	}
	stay, err := model.Query[models.Stay]().WhereEq("id", stayID).WhereEq("property_id", prop.ID).First(ctx)
	if err != nil || stay.Status != models.StayCheckedIn || stay.UnitID == nil {
		return nil
	}
	lock, err := model.Query[models.DoorLock]().
		WhereEq("property_id", prop.ID).WhereEq("unit_id", *stay.UnitID).WhereEq("provider", models.LockProviderELock).First(ctx)
	if db.IsNotFound(err) {
		return nil
	}
	if err != nil {
		return err
	}
	_, _ = CreateKeyportJob(ctx, &prop, nil, CreateKeyportJobInput{
		StayID:         stay.ID,
		LockID:         lock.ID,
		Type:           models.KeyportJobIssue,
		IdempotencyKey: fmt.Sprintf("checkin:%d:%d", stay.ID, lock.ID),
	})
	return nil
}

func loadStayAndELock(ctx context.Context, propertyID, stayID, lockID int64) (models.Stay, models.DoorLock, error) {
	stay, err := model.Query[models.Stay]().WhereEq("id", stayID).WhereEq("property_id", propertyID).With("guest", "unit").First(ctx)
	if err != nil {
		return models.Stay{}, models.DoorLock{}, err
	}
	lock, err := model.Query[models.DoorLock]().WhereEq("id", lockID).WhereEq("property_id", propertyID).With("unit").First(ctx)
	if err != nil {
		return models.Stay{}, models.DoorLock{}, err
	}
	if !lock.IsELock() || lock.LockNo == nil {
		return models.Stay{}, models.DoorLock{}, ErrNotELock
	}
	return stay, lock, nil
}

func createKeyportJobTx(
	ctx context.Context,
	prop *models.Property,
	actor *models.User,
	stay models.Stay,
	lock models.DoorLock,
	input CreateKeyportJobInput,
) (models.KeyportJob, error) {
	serial, err := validateKeyportJobRules(ctx, prop, stay, lock, input)
	if err != nil {
		return models.KeyportJob{}, err
	}
	key := strings.TrimSpace(input.IdempotencyKey)
	if key != "" {
		existing, findErr := model.Query[models.KeyportJob]().WhereEq("idempotency_key", key).First(ctx)
		if findErr == nil {
			if existing.PropertyID == prop.ID && existing.StayID != nil && *existing.StayID == stay.ID &&
				existing.DoorLockID != nil && *existing.DoorLockID == lock.ID && existing.Type == input.Type {
				return existing, nil
			}
			return models.KeyportJob{}, ErrKeyportIdempotencyMismatch
		}
		if !db.IsNotFound(findErr) {
			return models.KeyportJob{}, findErr
		}
	}
	waiting, err := db.SelectOne[bool](ctx, `
		select exists(select 1 from keyport_jobs where property_id = ? and stay_id = ? and door_lock_id = ? and status in ('pending', 'claimed'))
	`, prop.ID, stay.ID, lock.ID)
	if err != nil {
		return models.KeyportJob{}, err
	}
	if waiting {
		return models.KeyportJob{}, ErrKeyportJobAlreadyWaiting
	}
	return insertKeyportJobTx(ctx, prop, actor, stay, lock, input, key, serial)
}

func validateKeyportJobRules(
	ctx context.Context,
	prop *models.Property,
	stay models.Stay,
	lock models.DoorLock,
	input CreateKeyportJobInput,
) (*string, error) {
	inStayUnit := stay.UnitID != nil && lock.UnitID != nil && *stay.UnitID == *lock.UnitID
	var lastSerial *string
	if !inStayUnit || input.Type == models.KeyportJobRewrite || input.Type == models.KeyportJobErase {
		var err error
		lastSerial, err = lastSucceededCardSerial(ctx, prop.ID, stay.ID, lock.ID)
		if err != nil {
			return nil, err
		}
	}
	if !inStayUnit && (input.Type != models.KeyportJobErase || lastSerial == nil) {
		return nil, ErrKeyportLockNotInStay
	}
	if (input.Type == models.KeyportJobIssue || input.Type == models.KeyportJobRewrite) && stay.Status != models.StayCheckedIn {
		return nil, ErrKeyportStayNotCheckedIn
	}
	if input.Type == models.KeyportJobIssue || input.Type == models.KeyportJobRewrite {
		checkOut, _ := stayCheckOutLocal(ctx, prop, stay)
		if !checkOut.After(date.Now(ctx)) {
			return nil, ErrKeyportDeparturePassed
		}
	}
	if (input.Type == models.KeyportJobRewrite || input.Type == models.KeyportJobErase) && lastSerial == nil {
		return nil, ErrKeyportNoCardSerial
	}
	if input.Type == models.KeyportJobIssue || input.Type == models.KeyportJobRead {
		return nil, nil
	}
	return lastSerial, nil
}

func insertKeyportJobTx(
	ctx context.Context,
	prop *models.Property,
	actor *models.User,
	stay models.Stay,
	lock models.DoorLock,
	input CreateKeyportJobInput,
	key string,
	expectedSerial *string,
) (models.KeyportJob, error) {
	now := date.Now(ctx)
	checkOut, loc := stayCheckOutLocal(ctx, prop, stay)
	checkInAt := now
	if stay.CheckedInAt != nil {
		checkInAt = *stay.CheckedInAt
	}
	var checkOutLocal *string
	if input.Type == models.KeyportJobIssue || input.Type == models.KeyportJobRewrite {
		s := checkOut.In(loc).Format(time.DateTime)
		checkOutLocal = &s
	}
	if key == "" {
		key = fmt.Sprintf("stay:%d:%d:%s:%s", stay.ID, lock.ID, input.Type, newKeyportPublicID(""))
	}
	roomLabel, guestLabel := keyportDisplayLabels(lock, stay)
	var issuedBy *int64
	if actor != nil {
		issuedBy = new(actor.ID)
	}
	job := models.KeyportJob{
		PublicID:       newKeyportPublicID("job_"),
		PropertyID:     prop.ID,
		DoorLockID:     new(lock.ID),
		StayID:         new(stay.ID),
		IssuedBy:       issuedBy,
		Type:           input.Type,
		Status:         models.KeyportJobPending,
		DisplayRoom:    roomLabel,
		DisplayGuest:   guestLabel,
		LockNo:         *lock.LockNo,
		CheckInLocal:   checkInAt.In(loc).Format(time.DateTime),
		CheckOutLocal:  checkOutLocal,
		Flags:          input.Flags,
		ExpectedSerial: expectedSerial,
		IdempotencyKey: key,
		ExpiresAt:      now.Add(time.Duration(services.From(ctx).KeyportJobMinutes) * time.Minute),
	}
	if err := model.Create(ctx, &job); err != nil {
		return models.KeyportJob{}, err
	}
	err := core.LogActivity(ctx, new(prop.ID), actor, "door-locks.keyport-job-created", "keyport_job", job.ID, map[string]any{
		"type": job.Type, "door_lock_id": lock.ID, "stay_id": stay.ID,
	})
	return job, err
}

func keyportDisplayLabels(lock models.DoorLock, stay models.Stay) (string, string) {
	roomLabel, guestLabel := lock.Name, "Guest"
	if lock.Unit != nil && strings.TrimSpace(lock.Unit.Name) != "" {
		roomLabel = lock.Unit.Name
	}
	if stay.Guest != nil && strings.TrimSpace(stay.Guest.Name) != "" {
		guestLabel = stay.Guest.Name
	}
	return roomLabel, guestLabel
}

func lastSucceededCardSerial(ctx context.Context, propertyID, stayID, lockID int64) (*string, error) {
	serial, err := db.SelectOne[string](ctx, `
		select serial from keyport_jobs
		where property_id = ? and stay_id = ? and door_lock_id = ?
		  and type in ('guest_card.issue', 'guest_card.rewrite')
		  and status = 'succeeded' and serial is not null
		order by id desc limit 1
	`, propertyID, stayID, lockID)
	if db.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &serial, nil
}

func stayCheckOutLocal(ctx context.Context, prop *models.Property, stay models.Stay) (time.Time, *time.Location) {
	_, endsUTC, loc := ComputeStayPasscodeWindow(ctx, prop, stay, models.PasscodeKindCustom)
	return endsUTC.In(loc), loc
}
