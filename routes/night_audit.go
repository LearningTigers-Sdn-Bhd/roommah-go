package routes

import (
	"go.laravel.com/routing"

	"app/guards"
	"app/handlers/operations/auditexceptiondismissals"
	"app/handlers/operations/auditexceptionretries"
	"app/handlers/operations/auditstayfixes"
	"app/handlers/operations/nightaudits"
	"app/models"
)

func registerNightAuditRoutes(route *routing.Router) {
	route.Middleware(can(models.PermNightAuditRun), guards.EnsurePropertyIsLive{}).Group(func(route *routing.Router) {
		route.Get("/night-audit", nightaudits.Index).Name("night-audit.index")
		route.Post("/night-audit", nightaudits.Store).Name("night-audit.store")
		route.Post("/night-audit/exceptions/{exception}/dismiss", auditexceptiondismissals.Store).Name("night-audit.exceptions.dismiss")
		route.Middleware(can(models.PermReservationsManage)).Group(func(route *routing.Router) {
			route.Post("/night-audit/stays/{stay}/fixes", auditstayfixes.Store).Name("night-audit.stays.fixes.store")
			route.Post("/night-audit/exceptions/{exception}/retry", auditexceptionretries.Store).Name("night-audit.exceptions.retry")
		})
	})
}
