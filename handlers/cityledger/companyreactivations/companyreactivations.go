package companyreactivations

import (
	"fmt"
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions/access"
	"app/guards"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	id, err := r.PathInt("company")
	if err != nil || id <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	prop := guards.CurrentProperty(r)
	company, changed, err := access.ReactivateCompany(r, prop, models.CurrentUser(r), id)
	if db.IsNotFound(err) {
		return web.Abort(http.StatusNotFound)
	}
	if err != nil {
		return web.Fail(err)
	}
	if !changed {
		inertia.Flash(r, "toast", "This company is already active.")
	} else {
		inertia.Flash(r, "toast", fmt.Sprintf("%s reactivated.", company.Name))
	}
	return web.Redirect(fmt.Sprintf("/p/%s/finance/city-ledger/companies/%d", prop.Code, company.ID))
}
