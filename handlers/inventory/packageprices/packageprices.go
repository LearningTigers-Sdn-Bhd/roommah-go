package packageprices

import (
	"errors"
	"fmt"
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions/core"
	"app/actions/inventory"
	"app/guards"
	"app/models"
)

type updateForm struct {
	Prices   []inventory.PackagePriceInput `json:"prices"`
	Weekdays []models.Weekday              `json:"weekdays"`
}

func Edit(r *web.Request) *web.Response {
	prop := guards.CurrentProperty(r)
	planID, err := r.PathInt("plan")
	if err != nil {
		return web.Fail(err)
	}
	plan, err := model.Query[models.RatePlan]().WhereEq("property_id", prop.ID).WhereEq("id", planID).First(r)
	if db.IsNotFound(err) || (err == nil && !plan.IsPackage()) {
		return web.Abort(http.StatusNotFound)
	}
	if err != nil {
		return web.Fail(err)
	}
	prices, err := inventory.PackagePricesForPlan(r, prop.ID, plan.ID)
	if err != nil {
		return web.Fail(err)
	}
	weekdays, err := inventory.PlanArrivalWeekdays(r, plan.ID)
	if err != nil {
		return web.Fail(err)
	}
	unitIDs, err := inventory.RatePlanUnitTypeIDs(r, plan)
	if err != nil {
		return web.Fail(err)
	}
	var unitTypes []models.UnitType
	if len(unitIDs) > 0 {
		unitTypes, err = model.Query[models.UnitType]().WhereEq("property_id", prop.ID).WhereIn("id", unitIDs).OrderBy("position").OrderBy("name").Get(r)
		if err != nil {
			return web.Fail(err)
		}
	}
	ageGroups, err := core.PropertyAgeGroups(r, prop.ID)
	if err != nil {
		return web.Fail(err)
	}
	derivation, err := inventory.RateDerivationOptions(r, prop.ID, plan.ID)
	if err != nil {
		return web.Fail(err)
	}
	lockedReason, err := inventory.PackageNightsLockedReason(r, prop.ID, plan)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Rates/PackagePricing", inertia.Props{
		"plan":               plan,
		"prices":             prices,
		"weekdays":           weekdays,
		"weekdayOptions":     models.WeekdayOptions(),
		"unitTypes":          unitTypes,
		"ageGroups":          ageGroups,
		"derivation":         derivation,
		"nightsLockedReason": lockedReason,
		"currency":           prop.Currency,
		"url":                fmt.Sprintf("/p/%s/rates/plans/%d/package-pricing", prop.Code, plan.ID),
		"derivationUrl":      fmt.Sprintf("/p/%s/rates/plans/%d/derivation", prop.Code, plan.ID),
		"listUrl":            "/p/" + prop.Code + "/rates/plans",
	})
}

func Update(r *web.Request) *web.Response {
	prop := guards.CurrentProperty(r)
	planID, err := r.PathInt("plan")
	if err != nil {
		return web.Fail(err)
	}
	plan, err := model.Query[models.RatePlan]().WhereEq("property_id", prop.ID).WhereEq("id", planID).First(r)
	if db.IsNotFound(err) || (err == nil && !plan.IsPackage()) {
		return web.Abort(http.StatusNotFound)
	}
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Bind[updateForm]()
	if err != nil {
		return web.Fail(err)
	}
	if len(form.Weekdays) == 0 {
		return web.Invalid("weekdays", "Select at least one arrival weekday.")
	}
	redirectURL := fmt.Sprintf("/p/%s/rates/plans/%d/package-pricing", prop.Code, plan.ID)
	err = inventory.SavePackagePricing(r, prop, models.CurrentUser(r), plan.ID, form.Prices, form.Weekdays)
	switch {
	case errors.Is(err, inventory.ErrPackagePricingOverlap), errors.Is(err, inventory.ErrPackagePricingInvalid):
		return web.Invalid("prices", err.Error())
	case errors.Is(err, inventory.ErrPackagePricingNotPackage), errors.Is(err, inventory.ErrPackagePricingStale):
		inertia.Flash(r, "toast", map[string]string{"type": "error", "message": err.Error()})
		return web.Redirect(redirectURL)
	case err != nil:
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", map[string]string{"type": "success", "message": "Package pricing saved."})
	return web.Redirect(redirectURL)
}
