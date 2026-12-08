package routes

import (
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/guards"
	"app/handlers/cityledger/araging"
	"app/handlers/cityledger/arcreditnotes"
	"app/handlers/cityledger/arinvoicepdfs"
	"app/handlers/cityledger/arinvoices"
	"app/handlers/cityledger/arinvoicevoids"
	"app/handlers/cityledger/citycompanies"
	"app/handlers/cityledger/companybilling"
	"app/handlers/cityledger/companybulk"
	"app/handlers/cityledger/companycredit"
	"app/handlers/cityledger/companydetails"
	"app/handlers/cityledger/companyimports"
	"app/handlers/cityledger/companyimporttemplates"
	"app/handlers/cityledger/companyrates"
	"app/handlers/cityledger/companyreactivations"
	"app/handlers/cityledger/companystatements"
	"app/handlers/cityledger/companysuspensions"
	"app/handlers/cityledger/oldsystemcredits"
	"app/handlers/cityledger/oldsysteminvoices"
	"app/handlers/folio/cityledgersettlements"
	"app/handlers/folio/groupfolioclosures"
	"app/handlers/folio/groupfolioreversals"
	"app/handlers/folio/invoicevoids"
	"app/models"
)

func registerCityLedgerRoutes(route *routing.Router) {
	registerArInvoiceRoutes(route)
	registerArPaymentRoutes(route)
	registerCompanyPortalStaffRoutes(route)
	route.Middleware(guards.EnsurePropertyIsLive{}).Group(func(route *routing.Router) {
		const oldSystem = "/finance/city-ledger/companies/{company}/old-system"
		route.Post(oldSystem+"/invoices", oldsysteminvoices.Store).Name("finance.city-ledger.old-system.invoices.store")
		route.Post(oldSystem+"/credits", oldsystemcredits.Store).Name("finance.city-ledger.old-system.credits.store")
	})
	route.Middleware(can(models.PermCompanyView)).Group(func(route *routing.Router) {
		route.Get("/finance/city-ledger/aging", araging.Index).Name("finance.city-ledger.aging")
		route.Get("/finance/city-ledger/aging.csv", araging.Index).Name("finance.city-ledger.aging.csv")
		route.Get("/finance/city-ledger/aging.pdf", araging.Index).Name("finance.city-ledger.aging.pdf")
		route.Get("/finance/city-ledger/companies/{company}/statement", companystatements.Show).Name("finance.city-ledger.companies.statement")
		route.Get("/finance/city-ledger/companies/{company}/statement.pdf", companystatements.Show).Name("finance.city-ledger.companies.statement.pdf")
		route.Get("/finance/city-ledger/companies", citycompanies.Index).Name("finance.city-ledger.companies.index")
		route.Get("/finance/city-ledger/companies/{company}", citycompanies.Show).Name("finance.city-ledger.companies.show")
		route.Get("/finance/city-ledger/companies/{company}/credit", companycredit.Show).Name("finance.city-ledger.companies.credit")
		route.Get("/finance/city-ledger/companies/{company}/rates", companyrates.Show).Name("finance.city-ledger.companies.rates")
	})

	route.Middleware(can(models.PermCompanyManage)).Group(func(route *routing.Router) {
		route.Get("/finance/city-ledger/companies/bulk", companybulk.Create).Name("finance.city-ledger.companies.bulk.create")
		route.Post("/finance/city-ledger/companies/bulk", companybulk.Store).Limits(web.Limits{Fields: 5000}).Name("finance.city-ledger.companies.bulk.store")
		route.Post("/finance/city-ledger/companies/import", companyimports.Store).Name("finance.city-ledger.companies.import")
		route.Get("/finance/city-ledger/companies/bulk/template/{format}", companyimporttemplates.Show).Name("finance.city-ledger.companies.import-template")
		route.Post("/finance/city-ledger/companies", citycompanies.Store).Name("finance.city-ledger.companies.store")
		route.Put("/finance/city-ledger/companies/{company}/details", companydetails.Update).Name("finance.city-ledger.companies.details.update")
		route.Put("/finance/city-ledger/companies/{company}/billing", companybilling.Update).Name("finance.city-ledger.companies.billing.update")
		route.Put("/finance/city-ledger/companies/{company}/credit", companycredit.Update).Name("finance.city-ledger.companies.credit.update")
		route.Post("/finance/city-ledger/companies/{company}/suspend", companysuspensions.Store).Name("finance.city-ledger.companies.suspend")
		route.Post("/finance/city-ledger/companies/{company}/reactivate", companyreactivations.Store).Name("finance.city-ledger.companies.reactivate")
	})
}

func registerArInvoiceRoutes(route *routing.Router) {
	const invoices = "/finance/city-ledger/invoices"
	route.Middleware(can(models.PermCompanyView)).Group(func(route *routing.Router) {
		route.Get(invoices, arinvoices.Index).Name("finance.city-ledger.invoices.index")
		route.Get(invoices+"/{invoice}", arinvoices.Show).Name("finance.city-ledger.invoices.show")
		route.Get(invoices+"/{invoice}/pdf", arinvoicepdfs.Show).Name("finance.city-ledger.invoices.pdf")
	})
	route.Middleware(guards.EnsurePropertyIsLive{}).Group(func(route *routing.Router) {
		route.Middleware(can(models.PermCityLedgerCreditNote)).Post(invoices+"/{invoice}/credit-notes", arcreditnotes.Store).Name("finance.city-ledger.credit-notes.store")
		route.Post(invoices+"/{invoice}/void", arinvoicevoids.Store).Name("finance.city-ledger.invoice-voids.store")
		route.Middleware(can(models.PermCityLedgerInvoice)).Post("/folios/{folio}/city-ledger", cityledgersettlements.Store).Name("folios.city-ledger.store")
		route.Middleware(can(models.PermCityLedgerInvoice)).Post("/folios/{folio}/void-invoice", invoicevoids.Store).Name("folios.invoice-voids.store")
		route.Middleware(can(models.PermFolioClose)).Post("/folios/{folio}/closure", groupfolioclosures.Store).Name("folios.closure.store")
		route.Middleware(can(models.PermFolioReopen)).Delete("/folios/{folio}/closure", groupfolioclosures.Destroy).Name("folios.closure.destroy")
		route.Middleware(can(models.PermFolioReverse)).Post("/folios/{folio}/lines/{line}/reversal", groupfolioreversals.Store).Name("folios.line-reversals.store")
	})
}
