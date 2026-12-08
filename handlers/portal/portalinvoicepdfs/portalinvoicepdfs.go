package portalinvoicepdfs

import (
	"net/http"

	"go.laravel.com/web"

	"app/actions/ledger"
	"app/guards"
	"app/handlers/cityledger/arinvoicepdfs"
)

func Show(r *web.Request) *web.Response {
	id, err := r.PathInt("invoice")
	if err != nil || id <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	scope := guards.CurrentPortal(r)
	row, err := ledger.FindPortalArInvoice(r, &scope.Property, scope.Company.ID, id)
	if err != nil {
		return web.Fail(err)
	}
	return arinvoicepdfs.Download(r, &scope.Property, row)
}
