package daypackagequotes

import (
	"errors"
	"net/http"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions/inventory"
	"app/guards"
	"app/models"
)

type quoteForm struct {
	RatePlanID int64     `json:"rate_plan_id"`
	Date       date.Date `json:"date"`
	Adults     int       `json:"adults"`
	ChildAges  []int     `json:"child_ages"`
}

func Store(r *web.Request) *web.Response {
	prop := guards.CurrentProperty(r)
	form, err := r.Bind[quoteForm]()
	if err != nil {
		return web.Fail(err)
	}
	if form.Adults < 1 {
		return web.Invalid("adults", "At least one adult is required.")
	}
	plan, err := model.Query[models.RatePlan]().WhereEq("property_id", prop.ID).WhereEq("id", form.RatePlanID).First(r)
	if db.IsNotFound(err) {
		return web.Abort(http.StatusNotFound)
	}
	if err != nil {
		return web.Fail(err)
	}
	bd, err := inventory.QuoteDayPackage(r, plan, form.Date, form.Adults, form.ChildAges)
	if err != nil {
		if errors.Is(err, inventory.ErrPackagePriceMissing) || errors.Is(err, inventory.ErrDayUsePlan) ||
			errors.Is(err, inventory.ErrChildPriceMissing) || errors.Is(err, inventory.ErrChildAgesInvalid) {
			return web.Invalid("rate_plan_id", err.Error())
		}
		return web.Fail(err)
	}
	return web.JSON(bd)
}
