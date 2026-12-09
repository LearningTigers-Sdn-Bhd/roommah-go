package chargeitemaddons

import (
	"errors"
	"fmt"
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions/access"
	"app/guards"
	"app/models"
)

type addOnForm struct {
	AutoAdd         bool                          `json:"auto_add"`
	AutoAddChannels bool                          `json:"auto_add_channels"`
	Prices          []access.ChargeItemChildPrice `json:"prices"`
}

func Edit(r *web.Request) *web.Response {
	id, err := r.PathInt("item")
	if err != nil {
		return web.Fail(err)
	}
	prop := guards.CurrentProperty(r)
	item, err := model.Query[models.ChargeItem]().WhereEq("property_id", prop.ID).WhereEq("id", id).First(r)
	if db.IsNotFound(err) {
		return web.Abort(http.StatusNotFound)
	}
	if err != nil {
		return web.Fail(err)
	}
	groups, err := model.Query[models.PropertyAgeGroup]().WhereEq("property_id", prop.ID).WhereEq("active", true).OrderBy("min_age").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	prices, err := access.ChargeItemAddOnPrices(r, prop.ID, item)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Settings/ChargeItemAddOns", inertia.Props{
		"item": item, "ageGroups": groups, "prices": prices,
		"editUrl": editURL(prop, id), "cataloguesUrl": "/p/" + prop.Code + "/settings/catalogues",
	})
}

func Update(r *web.Request) *web.Response {
	id, err := r.PathInt("item")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[addOnForm]()
	if err != nil {
		return web.Fail(err)
	}
	prop := guards.CurrentProperty(r)
	if err := access.SaveChargeItemAddOnSettings(r, prop, models.CurrentUser(r), id, form.AutoAdd, form.AutoAddChannels, form.Prices); err != nil {
		switch {
		case db.IsNotFound(err):
			return web.Abort(http.StatusNotFound)
		case errors.Is(err, access.ErrChargeChildPrice):
			return web.Invalid("prices", err.Error())
		case errors.Is(err, access.ErrAutoAddNeedsPrice), errors.Is(err, access.ErrTransportFareAutoAdd):
			return web.Invalid("auto_add", err.Error())
		default:
			return web.Fail(err)
		}
	}
	return web.Redirect(editURL(prop, id))
}

func editURL(prop *models.Property, itemID int64) string {
	return fmt.Sprintf("/p/%s/settings/charge-items/%d/add-ons", prop.Code, itemID)
}
