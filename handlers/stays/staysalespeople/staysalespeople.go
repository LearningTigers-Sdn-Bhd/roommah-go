package staysalespeople

import (
	"errors"
	"fmt"

	"go.laravel.com/web"

	"app/actions/ledger"
	"app/guards"
	"app/models"
)

type salesPersonForm struct {
	ID *int64 `json:"sales_person_id"`
}

func Update(r *web.Request) *web.Response {
	property := guards.CurrentProperty(r)
	stayID, err := r.PathInt("stay")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Bind[salesPersonForm]()
	if err != nil {
		return web.Fail(err)
	}
	err = ledger.SetStaySalesPerson(r, property.ID, stayID, models.CurrentUser(r), form.ID)
	if errors.Is(err, ledger.ErrSalesPersonUnavailable) {
		return web.Invalid("sales_person_id", err.Error())
	}
	if err != nil {
		return web.Fail(err)
	}
	return web.Redirect(fmt.Sprintf("/p/%s/stays/%d", property.Code, stayID))
}
