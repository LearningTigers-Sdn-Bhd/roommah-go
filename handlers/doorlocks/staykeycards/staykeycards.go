package staykeycards

import (
	"errors"
	"fmt"
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/doorlocks"
	"app/guards"
	"app/models"
)

type StoreKeyCardForm struct {
	DoorLockID int64                 `json:"door_lock_id"`
	Type       models.KeyportJobType `json:"type"`
	Key        string                `json:"key"`
}

func (f *StoreKeyCardForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.DoorLockID, rule.Required, rule.Min(1)),
		rule.Field(&f.Type, rule.Required, rule.In(models.KeyportJobIssue, models.KeyportJobRewrite, models.KeyportJobErase)),
		rule.Field(&f.Key, rule.Max(100)),
	)
}

func Store(r *web.Request) *web.Response {
	prop := guards.CurrentProperty(r)
	stayID, err := r.PathInt("stay")
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	form, err := r.Validate[StoreKeyCardForm]()
	if err != nil {
		return web.Fail(err)
	}
	_, err = doorlocks.CreateKeyportJob(r, prop, models.CurrentUser(r), doorlocks.CreateKeyportJobInput{
		StayID:         stayID,
		LockID:         form.DoorLockID,
		Type:           form.Type,
		IdempotencyKey: form.Key,
	})
	if err != nil {
		return mapStayKeyCardError(err)
	}
	inertia.Flash(r, "toast", "Waiting for the card. Put a blank card on the reader at the desk.")
	return web.Redirect(fmt.Sprintf("/p/%s/stays/%d", prop.Code, stayID))
}

func mapStayKeyCardError(err error) *web.Response {
	switch {
	case db.IsNotFound(err):
		return web.Abort(http.StatusNotFound)
	case errors.Is(err, doorlocks.ErrNotELock),
		errors.Is(err, doorlocks.ErrKeyportLockNotInStay),
		errors.Is(err, doorlocks.ErrKeyportStayNotCheckedIn),
		errors.Is(err, doorlocks.ErrKeyportIdempotencyMismatch),
		errors.Is(err, doorlocks.ErrKeyportJobAlreadyWaiting),
		errors.Is(err, doorlocks.ErrKeyportDeparturePassed),
		errors.Is(err, doorlocks.ErrKeyportNoCardSerial),
		errors.Is(err, doorlocks.ErrKeyportCheckInFlagUnsupported),
		errors.Is(err, doorlocks.ErrKeyportJobTypeInvalid):
		return web.Invalid("door_lock_id", err.Error())
	default:
		return web.Fail(err)
	}
}
