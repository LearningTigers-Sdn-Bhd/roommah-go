package othersessions

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/access"
	"app/guards"
	"app/models"
)

type LogoutOtherDevices struct {
	Password string `json:"password"`
}

func (f *LogoutOtherDevices) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Password, rule.Required, auth.CurrentPassword))
}

// Destroy logs the user out on every other device. A new password hash changes the fingerprint each session
// carries, so other sessions and "remember me" cookies fail on their next request; this device keeps the new one.
func Destroy(r *web.Request) *web.Response {
	form, err := r.Validate[LogoutOtherDevices]()
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.UpdatePassword(r, form.Password); err != nil {
		return web.Fail(err)
	}
	if err := access.EndOtherSignInSessions(r, models.CurrentUser(r).ID, guards.CurrentSignInEventID(r)); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "You're signed out on your other devices.")
	return web.RedirectRoute("account.security.edit")
}
