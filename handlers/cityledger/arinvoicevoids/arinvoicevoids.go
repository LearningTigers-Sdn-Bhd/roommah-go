package arinvoicevoids

import (
	"net/http"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions/ledger"
	"app/guards"
	"app/handlers/cityledger"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	id, err := r.PathInt("invoice")
	if err != nil {
		return web.Fail(err)
	}
	prop := guards.CurrentProperty(r)
	invoice, err := ledger.FindArInvoice(r, prop, id)
	if err != nil {
		return cityledger.RespondError("invoice", err)
	}
	if !guards.HasPermission(r, invoice.Type.VoidPermission()) {
		return web.Abort(http.StatusForbidden)
	}
	if err := ledger.VoidArInvoice(r, prop, models.CurrentUser(r), id); err != nil {
		return cityledger.RespondError("invoice", err)
	}
	inertia.Flash(r, "toast", invoice.Type.Label()+" voided.")
	if !guards.HasPermission(r, models.PermCompanyView) {
		return web.Back()
	}
	return web.Redirect(cityledger.InvoiceURL(prop.Code, id))
}
