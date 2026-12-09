package kioskrevocations

import (
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/web"

	"app/actions/kiosk"
	"app/guards"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	id, err := r.PathInt("kiosk")
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	prop := guards.CurrentProperty(r)
	device, err := kiosk.Revoke(r, prop, models.CurrentUser(r), id)
	if db.IsNotFound(err) {
		return web.Abort(http.StatusNotFound)
	}
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"kiosk": device}).WithHeader("Cache-Control", "no-store")
}
