package bankaccountorders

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
	property := guards.CurrentProperty(r)
	form, err := r.Bind[orderForm]()
	if err != nil {
		return web.Fail(err)
	}
	err = access.ReorderBankAccounts(r, property.ID, models.CurrentUser(r), form.Order)
	if errors.Is(err, access.ErrBankAccountOrder) {
		return web.Invalid("order", err.Error())
	}
	if err != nil {
		return web.Fail(err)
	}
	return web.Redirect("/p/" + property.Code + "/settings/bank-accounts")
}
