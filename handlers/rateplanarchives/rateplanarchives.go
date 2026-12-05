package rateplanarchives

import (
	"errors"
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/web"

	"app/actions/inventory"
	"app/guards"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	id, err := r.PathInt("plan")
	if err != nil {
		return web.Fail(err)
	}
	prop := guards.CurrentProperty(r)
	if _, err := inventory.ArchiveRatePlan(r, prop, models.CurrentUser(r), id); err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		if errors.Is(err, inventory.ErrRatePlanLastActiveForType) {
			return web.Invalid("plan", err.Error())
		}
		return web.Fail(err)
	}

	return web.Redirect("/p/"+prop.Code+"/rates/plans").With("status", "Rate plan archived.")
}
