package routes

import (
	"app/handlers/folio/foliomoves"
	"app/handlers/folio/linesplits"
	"app/handlers/folio/taxmoveundos"
	"go.laravel.com/routing"

	"app/guards"
	"app/handlers/folio/groupfoliopayments"
	"app/handlers/folio/groupfoliorefunds"
	"app/handlers/folio/groupfolios"
	"app/handlers/folio/routingrules"
	"app/handlers/stays/groupcheckouts"
	"app/models"
)

func registerGroupFolioRoutes(route *routing.Router) {
	route.Prefix("/stay-groups/{group}").Group(func(route *routing.Router) {
		route.Middleware(can(models.PermReservationsView)).Get("/folios", groupfolios.Show).Name("stay-groups.folios.show")
		route.Middleware(can(models.PermReservationsManage)).Get("/check-out", groupcheckouts.Show).Name("stay-groups.check-out.show")
		route.Middleware(can(models.PermReservationsManage), guards.EnsurePropertyIsLive{}).Post("/check-out", groupcheckouts.Store).Name("stay-groups.check-out.store")
		route.Middleware(can(models.PermFolioTransfer), guards.EnsurePropertyIsLive{}).Group(func(route *routing.Router) {
			route.Post("/folios", groupfolios.Store).Name("stay-groups.folios.store")
			route.Post("/routing-rules", routingrules.Store).Name("stay-groups.routing-rules.store")
			route.Delete("/routing-rules/{rule}", routingrules.Destroy).Name("stay-groups.routing-rules.destroy")
			route.Post("/folio-moves", foliomoves.Store).Name("stay-groups.folio-moves.store")
			route.Post("/folio-lines/{line}/splits", linesplits.Store).Name("stay-groups.folio-lines.splits.store")
			route.Post("/folios/{folio}/lines/{line}/tax-move/undo", taxmoveundos.Store).Name("stay-groups.folios.lines.tax-move.undo")
		})
		route.Middleware(can(models.PermPaymentRecord), guards.EnsurePropertyIsLive{}).
			Post("/folios/{folio}/payments", groupfoliopayments.Store).Name("stay-groups.folios.payments.store")
		route.Middleware(can(models.PermPaymentRefund), guards.EnsurePropertyIsLive{}).
			Post("/folios/{folio}/payments/{payment}/refunds", groupfoliorefunds.Store).Name("stay-groups.folios.payments.refunds.store")
	})
}
