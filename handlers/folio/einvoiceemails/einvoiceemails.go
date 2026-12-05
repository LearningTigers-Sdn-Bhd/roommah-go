package einvoiceemails

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions/einvoice"
	"app/guards"
	"app/handlers/folio/folioeinvoices"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	p := guards.CurrentProperty(r)
	id, err := r.PathInt("einvoice")
	if err != nil {
		return web.Fail(err)
	}
	if err := einvoice.Email(r, p, models.CurrentUser(r), id); err != nil {
		return folioeinvoices.Failure(err)
	}
	inertia.Flash(r, "toast", "E-invoice email queued.")
	return web.Redirect(folioeinvoices.Path(p, id))
}
