// Package eventeinvoices issues the e-invoice for an event's closed folio.
package eventeinvoices

import (
	"go.laravel.com/web"

	"app/actions/einvoice"
	"app/guards"
	"app/handlers/folio/folioeinvoices"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	event, err := r.PathInt("event")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[folioeinvoices.SubmitForm]()
	if err != nil {
		return web.Fail(err)
	}
	prop := guards.CurrentProperty(r)
	row, err := einvoice.PrepareEventFolio(r, prop, models.CurrentUser(r), event, form.Key)
	if err != nil {
		return folioeinvoices.Failure(err)
	}
	return folioeinvoices.Queue(r, prop, row)
}
