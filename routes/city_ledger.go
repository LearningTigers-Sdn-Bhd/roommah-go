package routes

import (
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/cityledger/citycompanies"
	"app/handlers/cityledger/companybilling"
	"app/handlers/cityledger/companybulk"
	"app/handlers/cityledger/companycredit"
	"app/handlers/cityledger/companydetails"
	"app/handlers/cityledger/companyimports"
	"app/handlers/cityledger/companyimporttemplates"
	"app/handlers/cityledger/companyrates"
	"app/handlers/cityledger/companyreactivations"
	"app/handlers/cityledger/companysuspensions"
	"app/models"
)

func registerCityLedgerRoutes(route *routing.Router) {
	route.Middleware(can(models.PermCompanyView)).Group(func(route *routing.Router) {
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
