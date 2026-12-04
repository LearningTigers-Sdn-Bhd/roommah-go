package middleware

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/models"
)

type LogoutDeactivatedUsers struct{}

func (LogoutDeactivatedUsers) Handle(r *web.Request, next web.Next) *web.Response {
	user := models.CurrentUser(r)
	if user != nil && !user.IsActive() {
		_ = auth.Logout(r)
		inertia.ClearHistory(r)
		return web.RedirectRoute("login").With("status", "Your account has been deactivated.")
	}

	return next(r)
}
