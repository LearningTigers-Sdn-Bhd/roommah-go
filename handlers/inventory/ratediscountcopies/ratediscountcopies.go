package ratediscountcopies

import (
	"errors"
	"fmt"

	"go.laravel.com/web"

	"app/actions/inventory"
	"app/guards"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	prop := guards.CurrentProperty(r)
	id, err := r.PathInt("plan")
	if err != nil {
		return web.Fail(err)
	}
	err = inventory.CopyParentStayDiscounts(r, prop, models.CurrentUser(r), id)
	if errors.Is(err, inventory.ErrParentDiscountsUnavailable) {
		return web.Invalid("discounts", err.Error())
	}
	if err != nil {
		return web.Fail(err)
	}
	return web.Redirect(fmt.Sprintf("/p/%s/rates/plans/%d/derivation", prop.Code, id)).With("status", "Discounts copied.")
}
