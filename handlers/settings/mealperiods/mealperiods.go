package mealperiods

import (
	"errors"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions/core"
	"app/guards"
	"app/models"
)

type updateForm struct {
	MealPeriods []core.MealPeriodInput `json:"meal_periods"`
}

func Edit(r *web.Request) *web.Response {
	prop := guards.CurrentProperty(r)
	rows, err := core.MealPeriods(r, prop.ID)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Settings/MealPeriods", inertia.Props{
		"code":        prop.Code,
		"mealPeriods": rows,
		"maxPeriods":  core.MaxMealPeriods,
	})
}

func Update(r *web.Request) *web.Response {
	form, err := r.Bind[updateForm]()
	if err != nil {
		return web.Fail(err)
	}
	prop := guards.CurrentProperty(r)
	path := "/p/" + prop.Code + "/settings/meal-periods"
	err = core.SaveMealPeriods(r, prop.ID, models.CurrentUser(r), form.MealPeriods)
	if invalid, ok := errors.AsType[*core.InvalidMealPeriods](err); ok {
		return web.InvalidErrors(invalid.Fields)
	}
	if errors.Is(err, core.ErrMealPeriodsStale) {
		inertia.Flash(r, "toast", "The meal periods changed. Reload the page and try again.")
		return web.Redirect(path)
	}
	if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Meal periods saved.")
	return web.Redirect(path)
}
