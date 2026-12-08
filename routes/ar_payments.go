package routes

import (
	"go.laravel.com/routing"

	"app/guards"
	"app/handlers/cityledger/arallocationreversals"
	"app/handlers/cityledger/arallocations"
	"app/handlers/cityledger/arautoallocations"
	"app/handlers/cityledger/arpaymentreferences"
	"app/handlers/cityledger/arpayments"
	"app/handlers/cityledger/arpaymentvoids"
	"app/handlers/cityledger/arreceipts"
	"app/models"
)

func registerArPaymentRoutes(route *routing.Router) {
	const payments = "/finance/city-ledger/companies/{company}/payments"
	const name = "finance.city-ledger.companies.payments"
	route.Middleware(can(models.PermCompanyView)).Group(func(route *routing.Router) {
		route.Get(payments, arpayments.Index).Name(name)
		route.Get(payments+"/{payment}/receipt", arreceipts.Show).Name(name + ".receipt")
	})
	route.Middleware(guards.EnsurePropertyIsLive{}, can(models.PermCityLedgerPayment)).Group(func(route *routing.Router) {
		route.Post(payments, arpayments.Store).Name(name + ".store")
		route.Post(payments+"/reference-check", arpaymentreferences.Store).Name(name + ".reference-check")
		route.Post(payments+"/{payment}/void", arpaymentvoids.Store).Name(name + ".void")
	})
	route.Middleware(guards.EnsurePropertyIsLive{}, can(models.PermCityLedgerAllocate)).Group(func(route *routing.Router) {
		route.Get(payments+"/{payment}/allocations/create", arallocations.Create).Name(name + ".allocations.create")
		route.Post(payments+"/{payment}/allocations", arallocations.Store).Name(name + ".allocations.store")
		route.Post(payments+"/{payment}/auto-allocations", arautoallocations.Store).Name(name + ".auto-allocations.store")
		route.Post(payments+"/{payment}/allocations/{allocation}/reverse", arallocationreversals.Store).Name(name + ".allocations.reverse")
	})
}
