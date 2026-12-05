package einvoiceconnectiontests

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
	if err := einvoice.Connect(r, p, models.CurrentUser(r)); err != nil {
		return folioeinvoices.Failure(err)
	}
	inertia.Flash(r, "toast", "Connected to MyInvois.")
	return web.Redirect("/p/" + p.Code + "/settings/e-invoicing")
}
