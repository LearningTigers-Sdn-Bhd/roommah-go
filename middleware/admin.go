package middleware

import (
	"net/http"

	"go.laravel.com/web"

	"app/models"
)

type EnsurePlatformAdmin struct {
	Forbidden bool
}

func (m EnsurePlatformAdmin) Handle(r *web.Request, next web.Next) *web.Response {
	user := models.CurrentUser(r)
	if user == nil || !user.IsAdmin || !user.IsActive() {
		if m.Forbidden {
			return web.Abort(http.StatusForbidden)
		}
		return web.Abort(http.StatusNotFound)
	}

	return next(r)
}
