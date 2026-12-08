package routes

import (
	"go.laravel.com/routing"

	"app/guards"
	"app/handlers/inventory/packageitineraries"
	"app/handlers/inventory/packageprices"
	"app/handlers/inventory/rateplanactivities"
	"app/handlers/inventory/rateplaninclusions"
	"app/handlers/operations/packagepricefixes"
	"app/handlers/stays/daypackagequotes"
	"app/handlers/stays/packagebookings"
	"app/handlers/stays/packagelinkedcancellations"
	"app/handlers/stays/packagequotes"
	"app/handlers/stays/stayparties"
	"app/models"
)

func registerPackageRoutes(route *routing.Router) {
	route.Middleware(can(models.PermRatesManage)).Group(func(route *routing.Router) {
		route.Get("/rates/plans/{plan}/inclusions", rateplaninclusions.Edit).Name("rates.plans.inclusions.edit")
		route.Put("/rates/plans/{plan}/inclusions", rateplaninclusions.Update).Name("rates.plans.inclusions.update")
		route.Get("/rates/plans/{plan}/package-pricing", packageprices.Edit).Name("rates.plans.package-pricing.edit")
		route.Put("/rates/plans/{plan}/package-pricing", packageprices.Update).Name("rates.plans.package-pricing.update")
		route.Get("/rates/plans/{plan}/activities", rateplanactivities.Edit).Name("rates.plans.activities.edit")
		route.Put("/rates/plans/{plan}/activities", rateplanactivities.Update).Name("rates.plans.activities.update")
		route.Get("/rates/plans/{plan}/itinerary", packageitineraries.Edit).Name("rates.plans.itinerary.edit")
		route.Put("/rates/plans/{plan}/itinerary", packageitineraries.Update).Name("rates.plans.itinerary.update")
	})

	route.Middleware(can(models.PermReservationsManage), guards.EnsurePropertyIsLive{}).Group(func(route *routing.Router) {
		route.Get("/stays/package", packagebookings.Create).Name("stays.package.create")
		route.Post("/stays/package/quote", packagequotes.Store).Name("stays.package.quote")
		route.Post("/stays/package", packagebookings.Store).Name("stays.package.store")
		route.Post("/stays/day-package-quote", daypackagequotes.Store).Name("stays.day-package.quote")
		route.Post("/stays/{stay}/package/cancel-linked", packagelinkedcancellations.Store).Name("stays.package.cancel-linked")
		route.Put("/stays/{stay}/party", stayparties.Update).Name("stays.party.update")
	})

	route.Middleware(can(models.PermNightAuditRun), can(models.PermReservationsManage), guards.EnsurePropertyIsLive{}).Group(func(route *routing.Router) {
		route.Post("/night-audit/exceptions/{exception}/fix-price/preview", packagepricefixes.Preview).Name("night-audit.exceptions.fix-price.preview")
		route.Post("/night-audit/exceptions/{exception}/fix-price", packagepricefixes.Store).Name("night-audit.exceptions.fix-price.store")
	})
}
