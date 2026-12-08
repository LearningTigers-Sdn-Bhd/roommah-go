package portalreceipts

import (
	"net/http"

	"go.laravel.com/web"

	"app/actions/ledger"
	"app/guards"
	"app/handlers/cityledger/arreceipts"
)

func Show(r *web.Request) *web.Response {
	id, err := r.PathInt("payment")
	if err != nil || id <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	scope := guards.CurrentPortal(r)
	row, err := ledger.FindArReceipt(r, scope.Property.ID, scope.Company.ID, id)
	if err != nil {
		return web.Fail(err)
	}
	if row.VoidedAt != nil {
		return web.Abort(http.StatusNotFound)
	}
	return arreceipts.Download(r, &scope.Property, row)
}
