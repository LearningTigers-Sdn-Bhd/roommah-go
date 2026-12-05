package recoverycodes

import (
	"errors"

	"go.laravel.com/hash"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/access"
	"app/handlers/access/accountsecurity"
	"app/models"
)

type RegenerateForm struct {
	Password string `json:"password"`
}

func (f *RegenerateForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Password, rule.Required),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[RegenerateForm]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	if !hash.Check(form.Password, user.Password) {
		return web.Invalid("password", "The provided password does not match your current password.")
	}

	codes, err := access.RegenerateRecoveryCodes(r, user)
	if err != nil {
		if errors.Is(err, access.ErrTwoFactorNotConfirmed) {
			return web.Invalid("password", "Two-factor authentication is not enabled.")
		}
		return web.Fail(err)
	}

	return web.RedirectRoute("account.security.edit").
		With("status", "New recovery codes generated. Previous codes are no longer valid.").
		With(accountsecurity.FlashRecoveryCodesKey, codes)
}
