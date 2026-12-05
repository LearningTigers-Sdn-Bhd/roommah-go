package twofactorconfirmations

import (
	"errors"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/access"
	"app/handlers/access/accountsecurity"
	"app/models"
)

type ConfirmTwoFactor struct {
	Code string `json:"code"`
}

func (f *ConfirmTwoFactor) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Code, rule.Required),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[ConfirmTwoFactor]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	codes, err := access.ConfirmTwoFactorSetup(r, user, form.Code)
	if err != nil {
		if errors.Is(err, access.ErrTwoFactorInvalidCode) {
			return web.Invalid("code", "The provided two-factor authentication code was invalid.")
		}
		if errors.Is(err, access.ErrTwoFactorNotPending) {
			return web.Invalid("code", "Start two-factor setup before confirming a code.")
		}
		return web.Fail(err)
	}

	return web.RedirectRoute("account.security.edit").
		With("status", "Two-factor authentication confirmed. Save your recovery codes now.").
		With(accountsecurity.FlashRecoveryCodesKey, codes)
}
