package emailverifications

import (
	"errors"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/urls"
	"go.laravel.com/web"

	"app/actions/access"
	"app/models"
)

func Show(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if user.EmailVerifiedAt != nil {
		return access.RedirectAfterLogin(r, user)
	}
	return inertia.Render("Auth/VerifyEmail", inertia.Props{"email": user.Email})
}

func Update(r *web.Request) *web.Response {
	user, err := auth.VerifyEmail[models.User](r)
	switch {
	case errors.Is(err, urls.ErrExpired), errors.Is(err, urls.ErrInvalidSignature), errors.Is(err, auth.ErrInvalidVerificationLink):
		inertia.Flash(r, "verificationStatus", "This verification link expired or is invalid. Send a new link and open it after signing in.")
		return web.RedirectRoute("verification.notice")
	case err != nil:
		return web.Fail(err)
	}
	return access.RedirectAfterLogin(r, user)
}
