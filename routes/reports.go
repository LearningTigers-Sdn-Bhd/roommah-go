package routes

import (
	"go.laravel.com/routing"

	"app/guards"
	"app/handlers/reports/agentpaymentreleases"
	"app/handlers/reports/agentpayments"
	"app/handlers/reports/nonnationalreportexports"
	"app/handlers/reports/nonnationalreports"
	"app/handlers/reports/policereportexports"
	"app/handlers/reports/policereports"
	"app/handlers/reports/propertyreports"
	"app/handlers/reports/tourismtaxreportexports"
	"app/handlers/reports/tourismtaxreports"
	"app/models"
)

func registerReportRoutes(route *routing.Router) {
	route.Middleware(can(models.PermReportsView)).Group(func(route *routing.Router) {
		route.Get("/reports/agent-payments", agentpayments.Show).Name("reports.agent-payments.show")
		route.Get("/reports/agent-payments.csv", agentpayments.CSV).Name("reports.agent-payments.csv")
		route.Get("/reports/agent-payments.pdf", agentpayments.PDF).Name("reports.agent-payments.pdf")
		route.Middleware(can(models.PermReservationsManage), guards.EnsurePropertyIsLive{}).
			Post("/reports/agent-payments/{group}/releases", agentpaymentreleases.Store).Name("reports.agent-payments.releases.store")
		route.Get("/reports", propertyreports.Index).Name("reports.index")
		route.Get("/reports/police", policereports.Index).Name("reports.police.index")
		route.Post("/reports/police/export", policereportexports.Store).Name("reports.police.export")
		route.Get("/reports/non-national-guests", nonnationalreports.Index).Name("reports.non-national-guests.index")
		route.Post("/reports/non-national-guests/export", nonnationalreportexports.Store).Name("reports.non-national-guests.export")
		route.Get("/reports/tourism-tax", tourismtaxreports.Index).Name("reports.tourism-tax.index")
		route.Post("/reports/tourism-tax/export", tourismtaxreportexports.Store).Name("reports.tourism-tax.export")
		route.Get("/reports/{report}", propertyreports.Show).Name("reports.show")
		route.Post("/reports/{report}/export", propertyreports.Store).Name("reports.export")
	})
}
