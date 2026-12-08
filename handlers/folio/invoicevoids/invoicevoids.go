package invoicevoids

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions/ledger"
	"app/guards"
	"app/handlers/cityledger"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	id, err := r.PathInt("folio")
	if err != nil {
		return web.Fail(err)
	}
	prop := guards.CurrentProperty(r)
	folio, err := ledger.VoidInvoiceAndReopen(r, prop, models.CurrentUser(r), id)
	if err != nil {
		return cityledger.RespondError("folio", err)
	}
	inertia.Flash(r, "toast", "AR invoice voided and folio reopened.")
	if !guards.HasPermission(r, models.PermReservationsView) {
		return web.Back()
	}
	return web.Redirect(cityledger.FolioURL(prop.Code, folio))
}
