package routes

import (
	"go.laravel.com/routing"

	"app/handlers/inventory/availability"
	"app/handlers/inventory/dayuseprices"
	"app/handlers/inventory/derivedrateplans"
	"app/handlers/inventory/freeunits"
	"app/handlers/inventory/ratecalendar"
	"app/handlers/inventory/ratechildprices"
	"app/handlers/inventory/ratederivations"
	"app/handlers/inventory/ratediscountcopies"
	"app/handlers/inventory/ratediscounts"
	"app/handlers/inventory/rateextensions"
	"app/handlers/inventory/rateplanarchives"
	"app/handlers/inventory/rateplancompanies"
	"app/handlers/inventory/rateplans"
	"app/models"
)

func registerRateRoutes(route *routing.Router) {
	route.Middleware(can(models.PermRatesView)).Group(func(route *routing.Router) {
		route.Get("/rates/plans", rateplans.Index).Name("rates.plans.index")
		route.Get("/rates/calendar", ratecalendar.Index).Name("rates.calendar")
	})
	route.Middleware(can(models.PermRatesManage)).Group(func(route *routing.Router) {
		route.Post("/rates/plans", rateplans.Store).Name("rates.plans.store")
		route.Put("/rates/plans/{plan}/hour-prices", dayuseprices.Update).Name("rates.plans.hour-prices.update")
		route.Put("/rates/plans/{plan}", rateplans.Update).Name("rates.plans.update")
		route.Get("/rates/plans/{plan}/companies", rateplancompanies.Edit).Name("rates.plans.companies.edit")
		route.Put("/rates/plans/{plan}/companies", rateplancompanies.Update).Name("rates.plans.companies.update")
		route.Put("/rates/plans/{plan}/companies/{company}", rateplancompanies.UpdateLink).Name("rates.plans.companies.links.update")
		route.Post("/rates/plans/{plan}/companies", rateplancompanies.Store).Middleware(can(models.PermCompanyManage)).Name("rates.plans.companies.links.store")
		route.Delete("/rates/plans/{plan}/companies/{company}", rateplancompanies.Destroy).Middleware(can(models.PermCompanyManage)).Name("rates.plans.companies.links.destroy")
		route.Post("/rates/plans/{plan}/archives", rateplanarchives.Store).Name("rates.plans.archives.store")
		route.Delete("/rates/plans/{plan}/archives", rateplanarchives.Destroy).Name("rates.plans.archives.destroy")
		route.Get("/rates/plans/{plan}/derivation", ratederivations.Edit).Name("rates.plans.derivation.edit")
		route.Put("/rates/plans/{plan}/derivation", ratederivations.Update).Name("rates.plans.derivation.update")
		route.Post("/rates/plans/{plan}/derivation-previews", ratederivations.Preview).Name("rates.plans.derivation-previews.store")
		route.Post("/rates/plans/{plan}/followers", derivedrateplans.Store).Name("rates.plans.followers.store")
		route.Post("/rates/plans/{plan}/discount-copies", ratediscountcopies.Store).Name("rates.plans.discount-copies.store")
		route.Get("/rates/plans/{plan}/child-prices", ratechildprices.Edit).Name("rates.plans.child-prices.edit")
		route.Put("/rates/plans/{plan}/child-prices", ratechildprices.Update).Name("rates.plans.child-prices.update")
		route.Put("/rates/plans/{plan}/discounts", ratediscounts.Update).Name("rates.plans.discounts.update")
		route.Put("/rates/calendar", ratecalendar.Update).Name("rates.calendar.update")
		route.Post("/rates/plans/{plan}/extensions", rateextensions.Store).Name("rates.plans.extensions.store")
	})
	route.Middleware(can(models.PermReservationsView)).Get("/availability", availability.Index).Name("availability.index")
	route.Middleware(can(models.PermReservationsView)).Get("/availability/free-units", freeunits.Index).Name("availability.free-units")
}
