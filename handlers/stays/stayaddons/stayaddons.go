package stayaddons

import (
	"fmt"
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/web"

	"app/actions/ledger"
	"app/guards"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	stayID, err := r.PathInt("stay")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[ledger.StayAddOnInput]()
	if err != nil {
		return web.Fail(err)
	}
	prop := guards.CurrentProperty(r)
	err = ledger.AddStayAddOn(r, prop, models.CurrentUser(r), stayID, form)
	return response(prop, stayID, err)
}

func Destroy(r *web.Request) *web.Response {
	stayID, err := r.PathInt("stay")
	if err != nil {
		return web.Fail(err)
	}
	addOnID, err := r.PathInt("addOn")
	if err != nil {
		return web.Fail(err)
	}
	prop := guards.CurrentProperty(r)
	err = ledger.RemoveStayAddOn(r, prop, models.CurrentUser(r), stayID, addOnID)
	return response(prop, stayID, err)
}

func response(prop *models.Property, stayID int64, err error) *web.Response {
	switch {
	case db.IsNotFound(err):
		return web.Abort(http.StatusNotFound)
	case ledger.IsStayAddOnError(err):
		return web.Invalid("add_ons", err.Error())
	case err != nil:
		return web.Fail(err)
	default:
		return web.Redirect(fmt.Sprintf("/p/%s/stays/%d", prop.Code, stayID))
	}
}
