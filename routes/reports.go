package routes

import (
	"go.laravel.com/routing"

	"app/handlers/nonnationalreportexports"
	"app/handlers/nonnationalreports"
	"app/handlers/policereportexports"
	"app/handlers/policereports"
	"app/handlers/tourismtaxreportexports"
	"app/handlers/tourismtaxreports"
	"app/models"
)

func registerReportRoutes(route *routing.Router) {
	route.Middleware(can(models.PermReportsView)).Group(func(route *routing.Router) {
		route.Get("/reports/police", policereports.Index).Name("reports.police.index")
		route.Post("/reports/police/export", policereportexports.Store).Name("reports.police.export")
		route.Get("/reports/non-national-guests", nonnationalreports.Index).Name("reports.non-national-guests.index")
		route.Post("/reports/non-national-guests/export", nonnationalreportexports.Store).Name("reports.non-national-guests.export")
		route.Get("/reports/tourism-tax", tourismtaxreports.Index).Name("reports.tourism-tax.index")
		route.Post("/reports/tourism-tax/export", tourismtaxreportexports.Store).Name("reports.tourism-tax.export")
	})
}
