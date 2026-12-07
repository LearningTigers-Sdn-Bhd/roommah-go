package rateextensions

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
	planID, err := r.PathInt("plan")
	if err != nil {
		return web.Fail(err)
	}
	prop := guards.CurrentProperty(r)
	if _, err := inventory.ExtendDailyRates(r, prop, models.CurrentUser(r), planID); err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		if errors.Is(err, inventory.ErrRatePlanArchived) || errors.Is(err, inventory.ErrRateNothingToExtend) || errors.Is(err, inventory.ErrDerivedRateHasNoOwnPrices) {
			return web.Invalid("plan", err.Error())
		}
		return web.Fail(err)
	}

	return web.Redirect("/p/"+prop.Code+"/rates/calendar").With("status", "Rates extended by 12 months.")
}
