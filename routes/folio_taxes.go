package routes

import (
	"go.laravel.com/routing"

	"app/handlers/folio/lineedits"
	"app/handlers/folio/linetaxes"
	"app/handlers/folio/linetaxrecalcs"
	"app/handlers/folio/manualbatches"
	"app/handlers/folio/oldfolios"
	"app/handlers/folio/openingbalances"
	"app/handlers/stays/grouptaxwaivers"
	"app/handlers/stays/paststays"
	"app/handlers/stays/staytaxwaivers"
	"app/models"
)

func registerFolioTaxRoutes(route *routing.Router) {
	route.Middleware(can(models.PermFolioWaiveTax)).Group(func(route *routing.Router) {
		route.Post("/stays/{stay}/tax-waivers", staytaxwaivers.Store).Name("stays.tax-waivers.store")
		route.Delete("/stays/{stay}/tax-waivers/{tax}", staytaxwaivers.Destroy).Name("stays.tax-waivers.destroy")
		route.Post("/stay-groups/{group}/tax-waivers", grouptaxwaivers.Store).Name("stay-groups.tax-waivers.store")
	})
	route.Middleware(can(models.PermFolioManual)).Group(func(route *routing.Router) {
		route.Post("/stays/{stay}/folio-lines/{line}/taxes", linetaxes.Store).Name("stays.folio-lines.taxes.store")
		route.Delete("/stays/{stay}/folio-lines/{line}/taxes/{tax}", linetaxes.Destroy).Name("stays.folio-lines.taxes.destroy")
		route.Put("/stays/{stay}/opening-balance", openingbalances.Update).Name("stays.opening-balance.update")
		route.Get("/stays/{stay}/old-folio", oldfolios.Show).Name("stays.old-folio.show")
		route.Put("/stays/{stay}/old-folio", oldfolios.Update).Name("stays.old-folio.update")
		route.Get("/stays/{stay}/manual-folio", manualbatches.Show).Name("stays.manual-folio.show")
		route.Post("/stays/{stay}/manual-folio", manualbatches.Store).Name("stays.manual-folio.store")
		route.Post("/stays/{stay}/folio-lines/{line}/edit/preview", lineedits.Preview).Name("stays.folio-lines.edit.preview")
		route.Post("/stays/{stay}/folio-lines/{line}/edit", lineedits.Store).Name("stays.folio-lines.edit.store")
		route.Post("/stays/{stay}/folio-lines/{line}/recalculate-tax", linetaxrecalcs.Store).Name("stays.folio-lines.recalculate-tax.store")
	})
	route.Middleware(can(models.PermReservationsManage), can(models.PermFolioManual)).Group(func(route *routing.Router) {
		route.Get("/stays/past", paststays.CreatePast).Name("stays.past.create")
		route.Get("/stays/migrated", paststays.CreateMigrated).Name("stays.migrated.create")
		route.Get("/stays/old", paststays.CreateOld).Name("stays.old.create")
		route.Post("/stays/past", paststays.Store).Name("stays.past.store")
	})
}
