package accountsecurity

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions/access"
	"app/guards"
	"app/models"
)

const FlashRecoveryCodesKey = "two_factor_recovery_codes"

func Edit(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	pending, err := access.PendingTwoFactorSetup(r, user)
	if err != nil {
		return web.Fail(err)
	}

	recoveryCodes, _ := r.Session().Value[[]string](FlashRecoveryCodesKey)
	sessions, err := access.OpenSignInSessions(r, user.ID, guards.CurrentSignInEventID(r))
	if err != nil {
		return web.Fail(err)
	}
	trustedDevices, err := access.ListTrustedDevices(r, user)
	if err != nil {
		return web.Fail(err)
	}

	props := inertia.Props{
		"twoFactorEnabled": user.HasConfirmedTwoFactor(),
		"twoFactorPending": user.HasPendingTwoFactor(),
		"recoveryCodes":    recoveryCodes,
		"sessions":         sessions,
		"trustedDevices":   trustedDevices,
	}
	if pending != nil {
		props["setupKey"] = pending.SetupKey
		props["qrCodeDataUrl"] = pending.QRCodeDataURL
	}

	return inertia.Render("Account/Security", props)
}
