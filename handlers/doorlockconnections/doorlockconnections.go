package doorlockconnections

import (
	"errors"
	"fmt"

	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	appmiddleware "app/middleware"
	"app/models"
	"app/services"
)

type UpdateConnection struct {
	Username       string `json:"username"`
	Password       string `json:"password"`
	Enabled        bool   `json:"enabled"`
	PasscodeMode   string `json:"passcode_mode"`
	PasscodeLength int    `json:"passcode_length"`
	IssueTiming    string `json:"issue_timing"`
}

func (f *UpdateConnection) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Username, rule.Required, rule.Max(120)),
		rule.Field(&f.Password, rule.Max(200)),
		rule.Field(&f.PasscodeMode, rule.In("generated", "custom")),
		rule.Field(&f.IssueTiming, rule.In("at_check_in", "pre_arrival")),
	)
}

func Update(r *web.Request) *web.Response {
	prop := appmiddleware.CurrentProperty(r)
	form, err := r.Validate[UpdateConnection]()
	if err != nil {
		return web.Fail(err)
	}
	_, err = actions.SaveDoorLockConnection(r, prop, models.CurrentUser(r), actions.SaveDoorLockConnectionInput{
		Username:       form.Username,
		Password:       form.Password,
		Enabled:        form.Enabled,
		PasscodeMode:   models.PasscodeMode(form.PasscodeMode),
		PasscodeLength: form.PasscodeLength,
		IssueTiming:    models.PasscodeIssueTiming(form.IssueTiming),
	})
	if err != nil {
		if errors.Is(err, services.ErrTTLockNotConfigured) || errors.Is(err, actions.ErrDoorLockPasswordNeeded) {
			return web.Invalid("username", err.Error())
		}
		var ttErr *services.TTLockError
		if errors.As(err, &ttErr) {
			return web.Invalid("username", ttErr.Error())
		}
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "TTLock settings saved.")
	return web.Redirect(fmt.Sprintf("/p/%s/settings/door-locks", prop.Code))
}
