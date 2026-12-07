package routes

import (
	"go.laravel.com/routing"

	"app/guards"
	"app/handlers/stays/arrivalimports"
	"app/handlers/stays/arrivalimporttemplates"
	"app/models"
)

func registerArrivalImportRoutes(route *routing.Router) {
	route.Middleware(can(models.PermReservationsManage), can(models.PermFolioManual), guards.EnsurePropertyIsLive{}).Group(func(route *routing.Router) {
		route.Get("/stays/import", arrivalimports.Create).Name("stays.import.create")
		route.Post("/stays/import/preview", arrivalimports.Preview).Name("stays.import.preview")
		route.Post("/stays/import", arrivalimports.Store).Name("stays.import.store")
		route.Get("/stays/import/template/{format}", arrivalimporttemplates.Show).Name("stays.import-template")
	})
}
