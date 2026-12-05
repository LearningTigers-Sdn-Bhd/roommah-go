package emailverificationnotifications

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions/access"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if user.EmailVerifiedAt != nil {
		return access.RedirectAfterLogin(r, user)
	}
	if err := auth.SendVerificationLink(r, user); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "verificationStatus", "A new verification link is on its way. Check your inbox and spam folder.")
	return web.RedirectRoute("verification.notice")
}
