package propertycoststops

import (
	"errors"
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/owners"
	"app/guards"
	"app/models"
)

type StopCostForm struct {
	Month string `json:"month"`
}

func (f *StopCostForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Month, rule.Required),
	)
}

func Store(r *web.Request) *web.Response {
	prop := guards.CurrentProperty(r)
	costID, err := r.PathInt("cost")
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	form, err := r.Validate[StopCostForm]()
	if err != nil {
		return web.Fail(err)
	}

	if _, err := owners.StopPropertyCost(r, prop, models.CurrentUser(r), costID, form.Month); err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		if errors.Is(err, owners.ErrCostDatesInvalid) ||
			errors.Is(err, owners.ErrCostStopNotMonthly) ||
			errors.Is(err, owners.ErrCostStopBeforeStart) ||
			errors.Is(err, owners.ErrCostAlreadyArchived) {
			return web.Invalid("month", err.Error())
		}
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Monthly cost end date updated.")
	return web.Redirect("/p/" + prop.Code + "/finance/property-costs")
}
