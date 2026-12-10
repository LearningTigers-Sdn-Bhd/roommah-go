package routes

import (
	"go.laravel.com/routing"

	"app/features"
	"app/guards"
	"app/handlers/folio/einvoicecancellations"
	"app/handlers/folio/einvoicecreditnotes"
	"app/handlers/folio/einvoiceemails"
	"app/handlers/folio/einvoicemonths"
	"app/handlers/folio/einvoicerefreshes"
	"app/handlers/folio/einvoices"
	"app/handlers/folio/eventeinvoices"
	"app/handlers/folio/folioeinvoices"
	"app/handlers/guests/guesttaxdetails"
	"app/handlers/settings/einvoiceconnectiontests"
	"app/handlers/settings/einvoicesettings"
	"app/models"
)

func registerEInvoiceRoutes(route *routing.Router) {
	route.Middleware(guards.RequireFeature{Flag: features.EInvoicing}).Group(func(r *routing.Router) {
		r.Middleware(can(models.PermEInvoiceView)).Group(func(r *routing.Router) {
			r.Get("/finance/e-invoices", einvoices.Index).Name("einvoices.index")
			r.Get("/finance/e-invoices/{einvoice}", einvoices.Show).Name("einvoices.show")
			r.Get("/settings/e-invoicing", einvoicesettings.Edit).Name("settings.einvoices.edit")
		})
		r.Middleware(can(models.PermEInvoiceManage)).Group(registerEInvoiceWrites)
	})
}

func registerEInvoiceWrites(r *routing.Router) {
	r.Put("/settings/e-invoicing", einvoicesettings.Update).Name("settings.einvoices.update")
	r.Post("/settings/e-invoicing/connection-tests", einvoiceconnectiontests.Store).Name("settings.einvoices.tests.store")
	r.Put("/guests/{guest}/tax-details", guesttaxdetails.Update).Name("guests.tax-details.update")
	r.Post("/stays/{stay}/folio/e-invoices", folioeinvoices.Store).Name("folios.einvoices.store")
	r.Middleware(guards.RequireFeature{Flag: features.Facilities}, can(models.PermEventsView)).
		Post("/events/{event}/e-invoices", eventeinvoices.Store).Name("events.einvoices.store")
	r.Post("/finance/e-invoices/months", einvoicemonths.Store).Name("einvoices.months.store")
	r.Post("/finance/e-invoices/{einvoice}/cancellations", einvoicecancellations.Store).Name("einvoices.cancellations.store")
	r.Post("/finance/e-invoices/{einvoice}/credit-notes", einvoicecreditnotes.Store).Name("einvoices.notes.store")
	r.Post("/finance/e-invoices/{einvoice}/refreshes", einvoicerefreshes.Store).Name("einvoices.refreshes.store")
	r.Post("/finance/e-invoices/{einvoice}/emails", einvoiceemails.Store).Name("einvoices.emails.store")
}
