package rateplanactivities

import (
	"errors"
	"fmt"
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions/inventory"
	"app/guards"
	"app/models"
)

type updateForm struct {
	Activities []inventory.PackageActivityInput `json:"activities"`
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
	activities, err := inventory.RatePlanActivities(r, prop.ID, plan.ID)
	if err != nil {
		return web.Fail(err)
	}
	usedItems := make(map[int64]bool, len(activities))
	for _, a := range activities {
		usedItems[a.ChargeItemID] = true
	}
	allItems, err := model.Query[models.ChargeItem]().WhereEq("property_id", prop.ID).OrderBy("position").OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	items := make([]models.ChargeItem, 0, len(allItems))
	for _, c := range allItems {
		if c.Active || usedItems[c.ID] {
			items = append(items, c)
		}
	}
	return inertia.Render("Rates/Activities", inertia.Props{
		"plan":        plan,
		"activities":  activities,
		"chargeItems": items,
		"url":         fmt.Sprintf("/p/%s/rates/plans/%d/activities", prop.Code, plan.ID),
		"listUrl":     "/p/" + prop.Code + "/rates/plans",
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
	for i, a := range form.Activities {
		if ok, _ := db.SelectOne[bool](r, "select exists(select 1 from charge_items where id = ? and property_id = ?)", a.ChargeItemID, prop.ID); !ok {
			return web.Invalid(fmt.Sprintf("activities.%d.charge_item_id", i), "Select a charge item for this property.")
		}
	}
	redirectURL := fmt.Sprintf("/p/%s/rates/plans/%d/activities", prop.Code, plan.ID)
	_, err = inventory.SaveRatePlanActivities(r, prop, models.CurrentUser(r), plan.ID, form.Activities)
	switch {
	case errors.Is(err, inventory.ErrPackageActivityInvalid):
		return web.Invalid("activities", err.Error())
	case errors.Is(err, inventory.ErrPackageActivityNotPackage), errors.Is(err, inventory.ErrPackageActivityStale):
		inertia.Flash(r, "toast", map[string]string{"type": "error", "message": err.Error()})
		return web.Redirect(redirectURL)
	case err != nil:
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", map[string]string{"type": "success", "message": "Activities saved."})
	return web.Redirect(redirectURL)
}
