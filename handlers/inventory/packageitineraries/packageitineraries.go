package packageitineraries

import (
	"errors"
	"fmt"
	"net/http"
	"strings"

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
	Legs []inventory.PackageLegInput `json:"legs"`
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
	legs, err := inventory.RatePlanPackageLegs(r, prop.ID, plan.ID)
	if err != nil {
		return web.Fail(err)
	}
	lodges, err := inventory.PackageLodgeOptions(r, prop, models.CurrentUser(r))
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Rates/Itinerary", inertia.Props{
		"plan":    plan,
		"legs":    legs,
		"lodges":  lodges,
		"url":     fmt.Sprintf("/p/%s/rates/plans/%d/itinerary", prop.Code, plan.ID),
		"listUrl": "/p/" + prop.Code + "/rates/plans",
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
	for i, leg := range form.Legs {
		if leg.PropertyID == nil && strings.TrimSpace(core.DerefString(leg.ThirdPartyName)) == "" {
			return web.Invalid(fmt.Sprintf("legs.%d.third_party_name", i), "Enter a hotel name.")
		}
	}
	redirectURL := fmt.Sprintf("/p/%s/rates/plans/%d/itinerary", prop.Code, plan.ID)
	_, err = inventory.SaveRatePlanPackageLegs(r, prop, models.CurrentUser(r), plan.ID, form.Legs)
	switch {
	case errors.Is(err, inventory.ErrPackageLegsNotPackage), errors.Is(err, inventory.ErrPackageLegsInvalid):
		inertia.Flash(r, "toast", map[string]string{"type": "error", "message": err.Error()})
		return web.Redirect(redirectURL)
	case err != nil:
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", map[string]string{"type": "success", "message": "Itinerary saved."})
	return web.Redirect(redirectURL)
}
