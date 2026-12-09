package elocklocks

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

type ELockForm struct {
	Name   string `json:"name"`
	LockNo string `json:"lock_no"`
	UnitID *int64 `json:"unit_id"`
}

func (f *ELockForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(100)),
		rule.Field(&f.LockNo, rule.Required, rule.Max(40)),
	)
}

func Store(r *web.Request) *web.Response {
	prop := guards.CurrentProperty(r)
	form, err := r.Validate[ELockForm]()
	if err != nil {
		return web.Fail(err)
	}
	if _, err := doorlocks.AddELockLock(r, prop, models.CurrentUser(r), form.Name, form.LockNo, form.UnitID); err != nil {
		return mapELockError(err)
	}
	inertia.Flash(r, "toast", "eLock lock added.")
	return web.Redirect(settingsURL(prop.Code))
}

func Update(r *web.Request) *web.Response {
	prop := guards.CurrentProperty(r)
	lockID, err := r.PathInt("lock")
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	form, err := r.Validate[ELockForm]()
	if err != nil {
		return web.Fail(err)
	}
	if _, err := doorlocks.UpdateELockLock(r, prop, models.CurrentUser(r), lockID, form.Name, form.LockNo, form.UnitID); err != nil {
		return mapELockError(err)
	}
	inertia.Flash(r, "toast", "eLock lock saved.")
	return web.Redirect(settingsURL(prop.Code))
}

func Destroy(r *web.Request) *web.Response {
	prop := guards.CurrentProperty(r)
	lockID, err := r.PathInt("lock")
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	if err := doorlocks.RemoveELockLock(r, prop, models.CurrentUser(r), lockID); err != nil {
		return mapELockError(err)
	}
	inertia.Flash(r, "toast", "eLock lock removed.")
	return web.Redirect(settingsURL(prop.Code))
}

func mapELockError(err error) *web.Response {
	switch {
	case db.IsNotFound(err):
		return web.Abort(http.StatusNotFound)
	case errors.Is(err, doorlocks.ErrInvalidLockNo), errors.Is(err, doorlocks.ErrLockNoTaken):
		return web.Invalid("lock_no", err.Error())
	case errors.Is(err, doorlocks.ErrELockUnitInvalid):
		return web.Invalid("unit_id", err.Error())
	case errors.Is(err, doorlocks.ErrNotELock), errors.Is(err, doorlocks.ErrELockHasWaitingJob), errors.Is(err, doorlocks.ErrELockHeldByGuest):
		return web.Invalid("lock", err.Error())
	default:
		return web.Fail(err)
	}
}

func settingsURL(code string) string {
	return fmt.Sprintf("/p/%s/settings/door-locks", code)
}
