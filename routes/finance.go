package routes

import (
	"go.laravel.com/routing"

	"app/handlers/owners/ownerpayouts"
	"app/handlers/owners/ownerstatementarchives"
	"app/handlers/owners/ownerstatementbatches"
	"app/handlers/owners/ownerstatements"
	"app/handlers/owners/propertycosts"
	"app/handlers/owners/propertycoststops"
	"app/models"
)

func registerFinanceRoutes(route *routing.Router) {
	route.Middleware(can(models.PermOwnerStatementsView)).Group(func(route *routing.Router) {
		route.Get("/finance/property-costs", propertycosts.Index).Name("finance.property-costs.index")
		route.Get("/finance/owner-statements", ownerstatements.Index).Name("finance.owner-statements.index")
		route.Get("/finance/owner-statements/{owner}/{month}", ownerstatements.Show).Name("finance.owner-statements.show")
	})

	route.Middleware(can(models.PermOwnerStatementsManage)).Group(func(route *routing.Router) {
		route.Post("/finance/property-costs", propertycosts.Store).Name("finance.property-costs.store")
		route.Put("/finance/property-costs/{cost}", propertycosts.Update).Name("finance.property-costs.update")
		route.Post("/finance/property-costs/{cost}/stop", propertycoststops.Store).Name("finance.property-costs.stop")
		route.Delete("/finance/property-costs/{cost}", propertycosts.Destroy).Name("finance.property-costs.destroy")

		route.Post("/finance/owner-statements/issue-all", ownerstatementbatches.Store).Name("finance.owner-statements.issue-all")
		route.Post("/finance/owner-statements/{owner}/{month}", ownerstatements.Store).Name("finance.owner-statements.store")
		route.Post("/finance/statements/{statement}/archive", ownerstatementarchives.Store).Name("finance.statements.archive")
		route.Post("/finance/statements/{statement}/payouts", ownerpayouts.Store).Name("finance.statements.payouts.store")
	})
}
