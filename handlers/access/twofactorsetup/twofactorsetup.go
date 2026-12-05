package twofactorsetup

import (
	"go.laravel.com/hash"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/access"
	"app/models"
)

type ConfirmPassword struct {
	Password string `json:"password"`
}

func (f *ConfirmPassword) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Password, rule.Required),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[ConfirmPassword]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	if !hash.Check(form.Password, user.Password) {
		return web.Invalid("password", "The provided password does not match your current password.")
	}

	if _, err := access.BeginTwoFactorSetup(r, user); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("account.security.edit").With("status", "Scan the QR code and enter a 6-digit code to finish enabling two-factor authentication.")
}

func Destroy(r *web.Request) *web.Response {
	form, err := r.Validate[ConfirmPassword]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	if !hash.Check(form.Password, user.Password) {
		return web.Invalid("password", "The provided password does not match your current password.")
	}

	if err := access.DisableTwoFactor(r, user); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("account.security.edit").With("status", "Two-factor authentication disabled.")
}
