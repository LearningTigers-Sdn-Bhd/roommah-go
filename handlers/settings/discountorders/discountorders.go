package discountorders

import (
	"errors"

	"go.laravel.com/web"

	"app/actions/access"
	"app/guards"
	"app/models"
)

type orderForm struct {
	Order []int64 `json:"order"`
}

func Update(r *web.Request) *web.Response {
	prop := guards.CurrentProperty(r)
	form, err := r.Bind[orderForm]()
	if err != nil {
		return web.Fail(err)
	}
	err = access.ReorderDiscounts(r, prop.ID, models.CurrentUser(r), form.Order)
	if errors.Is(err, access.ErrDiscountOrder) {
		return web.Invalid("order", err.Error())
	}
	if err != nil {
		return web.Fail(err)
	}
	return web.Redirect("/p/" + prop.Code + "/settings/discounts")
}
