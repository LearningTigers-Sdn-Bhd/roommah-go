package routes

import (
	"go.laravel.com/routing"

	"app/features"
	"app/guards"
	"app/handlers/settings/accountingbillingsyncs"
	"app/handlers/settings/accountingconnections"
	"app/handlers/settings/accountingconnectiontests"
	"app/handlers/settings/accountingmappings"
	"app/handlers/settings/accountingsyncretries"
	"app/handlers/settings/accountingsyncs"
	"app/models"
)

func registerAccountingRoutes(r *routing.Router) {
	r.Prefix("/settings/accounting").
		Middleware(guards.RequireFeature{Flag: features.AccountingIntegration}, can(models.PermAccountingManage)).
		Group(func(r *routing.Router) {
			r.Get("", accountingconnections.Edit).Name("settings.accounting.edit")
			r.Put("", accountingconnections.Update).Name("settings.accounting.update")
			r.Get("/accounts", accountingmappings.Index).Name("settings.accounting.accounts")
			r.Put("/mappings", accountingmappings.Update).Name("settings.accounting.mappings.update")
			r.Post("/connection-tests", accountingconnectiontests.Store).Name("settings.accounting.tests.store")
			r.Get("/history", accountingsyncs.Index).Name("settings.accounting.history")
			r.Post("/billing-sync", accountingbillingsyncs.Store).Name("settings.accounting.billing-sync.store")
			r.Post("/syncs/{sync}/retries", accountingsyncretries.Store).Name("settings.accounting.syncs.retries.store")
		})
}
