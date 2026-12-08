package companyportalresets

import (
	"net/http"

	"go.laravel.com/web"

	"app/actions/access"
	"app/guards"
	"app/handlers/cityledger/companyportal"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	id, err := r.PathInt("company")
	if err != nil || id <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	credential, err := access.ResetCompanyPortalPassword(r, guards.CurrentProperty(r), models.CurrentUser(r), id)
	if err != nil {
		return companyportal.RespondError(err)
	}
	return companyportal.Updated(r, id, credential)
}
