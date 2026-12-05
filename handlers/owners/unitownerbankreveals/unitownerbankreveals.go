package unitownerbankreveals

import (
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/web"

	"app/actions/owners"
	"app/guards"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	prop := guards.CurrentProperty(r)
	ownerID, err := r.PathInt("owner")
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	number, err := owners.RevealUnitOwnerBankAccount(r, prop, models.CurrentUser(r), ownerID)
	if err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}
	return web.JSON(map[string]string{"account_number": number}).WithHeader("Cache-Control", "no-store")
}
