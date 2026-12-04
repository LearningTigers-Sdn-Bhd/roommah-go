package accountsecurity

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

const FlashRecoveryCodesKey = "two_factor_recovery_codes"

func Edit(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	pending, err := actions.PendingTwoFactorSetup(r, user)
	if err != nil {
		return web.Fail(err)
	}

	recoveryCodes, _ := r.Session().Value[[]string](FlashRecoveryCodesKey)

	props := inertia.Props{
		"twoFactorEnabled": user.HasConfirmedTwoFactor(),
		"twoFactorPending": user.HasPendingTwoFactor(),
		"recoveryCodes":    recoveryCodes,
	}
	if pending != nil {
		props["setupKey"] = pending.SetupKey
		props["qrCodeDataUrl"] = pending.QRCodeDataURL
	}

	return inertia.Render("Account/Security", props)
}
