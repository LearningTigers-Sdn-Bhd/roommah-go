package middleware

import (
	"net/http"

	"go.laravel.com/web"

	"app/models"
)

type EnsurePlatformAdmin struct{}

func (EnsurePlatformAdmin) Handle(r *web.Request, next web.Next) *web.Response {
	user := models.CurrentUser(r)
	if user == nil || !user.IsAdmin || !user.IsActive() {
		return web.Abort(http.StatusNotFound)
	}

	return next(r)
}
