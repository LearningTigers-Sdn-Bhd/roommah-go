package routes

import (
	"go.laravel.com/routing"

	"app/handlers/cleaning/cleaningexports"
	"app/handlers/cleaning/cleaninglayouts"
	"app/models"
)

func registerCleaningPrintRoutes(route *routing.Router) {
	route.Middleware(can(models.PermCleaningView)).Group(func(route *routing.Router) {
		route.Post("/cleaning/exports/{format}", cleaningexports.Store).Name("cleaning.exports.store")
		route.Middleware(can(models.PermSettingsManage)).
			Put("/cleaning/layout", cleaninglayouts.Update).Name("cleaning.layout.update")
	})
}
