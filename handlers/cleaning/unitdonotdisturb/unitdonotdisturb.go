package unitdonotdisturb

import (
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/web"

	"app/actions/housekeeping"
	"app/guards"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	return set(r, true)
}

func Destroy(r *web.Request) *web.Response {
	return set(r, false)
}

func set(r *web.Request, on bool) *web.Response {
	unitID, err := r.PathInt("unit")
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	prop := guards.CurrentProperty(r)
	err = housekeeping.SetDoNotDisturb(r, prop, models.CurrentUser(r), unitID, on)
	if db.IsNotFound(err) {
		return web.Abort(http.StatusNotFound)
	}
	if err != nil {
		return web.Fail(err)
	}
	return web.Redirect("/p/" + prop.Code + "/cleaning")
}
