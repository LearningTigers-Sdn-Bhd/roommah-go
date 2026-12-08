package guards

import (
	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/web"
	"net/http"

	"app/models"
)

type RequireTemporaryPasswordChange struct{}

func (RequireTemporaryPasswordChange) Handle(r *web.Request, next web.Next) *web.Response {
	user := models.CurrentUser(r)
	if user == nil || !user.MustChangePassword || user.TemporaryPasswordExpiresAt == nil || r.RouteIs("logout") {
		return next(r)
	}
	if user.IsCompanyUser && r.Is("p", "p/*", "g", "g/*", "admin", "admin/*", "partner", "partner/*", "owner", "owner/*") {
		return web.Abort(http.StatusNotFound)
	}
	if !user.TemporaryPasswordExpiresAt.After(date.Now(r)) {
		if err := auth.Logout(r); err != nil {
			return web.Fail(err)
		}
		inertia.ClearHistory(r)
		return web.RedirectRoute("login").With("status", "This temporary password has expired. Ask the person who issued it for a new one.")
	}
	if r.RouteIs("account.password.*") {
		return next(r)
	}
	return web.RedirectRoute("account.password.edit")
}
