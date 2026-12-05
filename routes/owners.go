package routes

import (
	"go.laravel.com/middleware"
	"go.laravel.com/routing"

	"app/guards"
	"app/handlers/owners/ownerportal"
	"app/handlers/owners/ownerportalbanks"
	"app/handlers/owners/ownerportalcalendar"
	"app/handlers/owners/ownerportallinks"
	"app/handlers/owners/ownerportalpayouts"
	"app/handlers/owners/ownerportalstatements"
	"app/handlers/owners/ownerportalstays"
	"app/handlers/owners/ownerportalunits"
	"app/handlers/owners/unitownerbankreveals"
	"app/handlers/owners/unitownerbanks"
	"app/handlers/owners/unitownerconfigs"
	"app/handlers/owners/unitownerloginresends"
	"app/handlers/owners/unitownerotacommissions"
	"app/handlers/owners/unitownerpasswordresets"
	"app/handlers/owners/unitowners"
	"app/handlers/owners/unitownershipends"
	"app/handlers/owners/unitownershipperiods"
	"app/models"
)

func registerUnitOwnerRoutes(route *routing.Router) {
	route.Middleware(can(models.PermUnitOwnersView)).Group(func(route *routing.Router) {
		route.Get("/settings/unit-owners", unitowners.Index).Name("settings.unit-owners.index")
		route.Get("/settings/unit-owners/configuration", unitownerconfigs.Edit).Name("settings.unit-owners.configuration.edit")
	})

	route.Middleware(can(models.PermUnitOwnersManage)).Group(func(route *routing.Router) {
		route.Post("/settings/unit-owners", unitowners.Store).Name("settings.unit-owners.store")
		route.Put("/settings/unit-owners/configuration", unitownerconfigs.Update).Name("settings.unit-owners.configuration.update")
		route.Put("/settings/unit-owners/configuration/ota-commissions/{source}", unitownerotacommissions.Update).Name("settings.unit-owners.ota-commissions.update")
		route.Put("/settings/unit-owners/{owner}", unitowners.Update).Name("settings.unit-owners.update")
		route.Delete("/settings/unit-owners/{owner}", unitowners.Destroy).Name("settings.unit-owners.destroy")
		// Changing where payouts go needs the finance permission too, not just owner management.
		route.Middleware(can(models.PermOwnerStatementsManage)).
			Put("/settings/unit-owners/{owner}/bank", unitownerbanks.Update).Name("settings.unit-owners.bank.update")
		route.Post("/settings/unit-ownerships", unitownershipperiods.Store).Name("settings.unit-ownerships.store")
		route.Put("/settings/unit-ownerships/{period}", unitownershipperiods.Update).Name("settings.unit-ownerships.update")
		route.Post("/settings/unit-ownerships/{period}/end", unitownershipends.Store).Name("settings.unit-ownerships.end")

		route.Middleware(middleware.ThrottlePerMinute(20).WithBucket("unit-owner-login")).Group(func(route *routing.Router) {
			route.Post("/settings/unit-owners/{owner}/login/resend", unitownerloginresends.Store).Name("settings.unit-owners.login.resend")
			route.Post("/settings/unit-owners/{owner}/login/reset", unitownerpasswordresets.Store).Name("settings.unit-owners.login.reset")
		})
	})

	route.Middleware(can(models.PermOwnerStatementsManage)).
		Post("/settings/unit-owners/{owner}/bank/reveal", unitownerbankreveals.Store).Name("settings.unit-owners.bank.reveal")
}

func registerOwnerPortalRoutes(route *routing.Router) {
	route.Prefix("/owner").Middleware(guards.EnsureUnitOwnerPortal{}).Group(func(route *routing.Router) {
		route.Get("", ownerportal.Index).Name("owner.index")
		route.Middleware(middleware.ThrottlePerMinute(20).WithBucket("owner-links")).Group(func(route *routing.Router) {
			route.Post("/links/{link}/accept", ownerportallinks.Store).Name("owner.links.accept")
			route.Post("/links/{link}/decline", ownerportallinks.Destroy).Name("owner.links.decline")
		})

		route.Prefix("/{code}").Middleware(guards.EnsureUnitOwnerProperty{}).Group(func(route *routing.Router) {
			route.Get("", ownerportal.Show).Name("owner.show")
			route.Get("/units/{unit}", ownerportalunits.Show).Name("owner.units.show")
			route.Get("/calendar", ownerportalcalendar.Show).Name("owner.calendar")
			route.Get("/stays", ownerportalstays.Index).Name("owner.stays.index")
			route.Get("/stays/{stay}", ownerportalstays.Show).Name("owner.stays.show")
			route.Get("/statements", ownerportalstatements.Index).Name("owner.statements.index")
			route.Get("/statements/{statement}", ownerportalstatements.Show).Name("owner.statements.show")
			route.Get("/payouts", ownerportalpayouts.Index).Name("owner.payouts.index")
			route.Get("/payouts/{payout}", ownerportalpayouts.Show).Name("owner.payouts.show")
			route.Get("/bank", ownerportalbanks.Edit).Name("owner.bank.edit")
			route.Put("/bank", ownerportalbanks.Update).Name("owner.bank.update")
		})
	})
}
