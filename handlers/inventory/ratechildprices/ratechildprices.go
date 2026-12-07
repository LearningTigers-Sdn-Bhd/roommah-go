package ratechildprices

import (
	"errors"
	"fmt"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions/core"
	"app/actions/inventory"
	"app/guards"
	"app/models"
)

type childPricesForm struct {
	Prices []inventory.ChildPriceInput `json:"prices"`
}

func Edit(r *web.Request) *web.Response {
	prop := guards.CurrentProperty(r)
	id, err := r.PathInt("plan")
	if err != nil {
		return web.Fail(err)
	}
	plan, err := model.Query[models.RatePlan]().WhereEq("property_id", prop.ID).WhereEq("id", id).First(r)
	if err != nil {
		return web.Fail(err)
	}
	if plan.IsArchived() || plan.PricingBasis != models.PricingPerGuest || plan.ParentRatePlanID != nil {
		return web.Abort(404)
	}
	groups, err := core.PropertyAgeGroups(r, prop.ID)
	if err != nil {
		return web.Fail(err)
	}
	prices, err := inventory.PlanChildPrices(r, prop.ID, plan.ID)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Rates/ChildPrices", inertia.Props{"plan": plan, "groups": groups, "prices": prices,
		"pricingOptions": models.AgeBandPriceOptions(), "currency": prop.Currency,
		"url": fmt.Sprintf("/p/%s/rates/plans/%d/child-prices", prop.Code, id), "listUrl": "/p/" + prop.Code + "/rates/plans"})
}

func Update(r *web.Request) *web.Response {
	prop := guards.CurrentProperty(r)
	id, err := r.PathInt("plan")
	if err != nil {
		return web.Fail(err)
	}
	input, err := r.Bind[childPricesForm]()
	if err != nil {
		return web.Fail(err)
	}
	err = inventory.SaveChildPrices(r, prop.ID, id, models.CurrentUser(r), input.Prices)
	switch {
	case errors.Is(err, inventory.ErrChildPricePlan), errors.Is(err, inventory.ErrChildPriceGroups), errors.Is(err, inventory.ErrChildPriceValue):
		return web.Invalid("prices", err.Error())
	case err != nil:
		return web.Fail(err)
	}
	return web.Redirect(fmt.Sprintf("/p/%s/rates/plans/%d/child-prices", prop.Code, id)).With("status", "Child prices saved.")
}
