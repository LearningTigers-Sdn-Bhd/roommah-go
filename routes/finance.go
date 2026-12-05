package routes

import (
	"go.laravel.com/routing"

	"app/handlers/propertycosts"
	"app/handlers/propertycoststops"
	"app/models"
)

func registerFinanceRoutes(route *routing.Router) {
	route.Middleware(can(models.PermOwnerStatementsView)).Group(func(route *routing.Router) {
		route.Get("/finance/property-costs", propertycosts.Index).Name("finance.property-costs.index")
	})
	route.Middleware(can(models.PermOwnerStatementsManage)).Group(func(route *routing.Router) {
		route.Post("/finance/property-costs", propertycosts.Store).Name("finance.property-costs.store")
		route.Put("/finance/property-costs/{cost}", propertycosts.Update).Name("finance.property-costs.update")
		route.Post("/finance/property-costs/{cost}/stop", propertycoststops.Store).Name("finance.property-costs.stop")
		route.Delete("/finance/property-costs/{cost}", propertycosts.Destroy).Name("finance.property-costs.destroy")
	})
}
