package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/accountpasswords"
	"app/handlers/accountsecurity"
	"app/handlers/adminfeatures"
	"app/handlers/adminproperties"
	"app/handlers/adminpropertygroups"
	"app/handlers/adminpropertysuspensions"
	"app/handlers/adminsettings"
	"app/handlers/availability"
	"app/handlers/businessdates"
	"app/handlers/catalogues"
	"app/handlers/chargeitems"
	"app/handlers/design"
	"app/handlers/deviceverificationresends"
	"app/handlers/deviceverifications"
	"app/handlers/folioclosures"
	"app/handlers/folios"
	"app/handlers/guestanonymizations"
	"app/handlers/guestblacklists"
	"app/handlers/guestdocumentreveals"
	"app/handlers/guestdocuments"
	"app/handlers/guestdocumentscans"
	"app/handlers/guestnotes"
	"app/handlers/guests"
	"app/handlers/guestvip"
	"app/handlers/invitations"
	"app/handlers/linereversals"
	"app/handlers/nightcharges"
	"app/handlers/passwordresetlinks"
	"app/handlers/passwordresets"
	"app/handlers/paymentmethods"
	"app/handlers/payments"
	"app/handlers/propertysettings"
	"app/handlers/ratecalendar"
	"app/handlers/ratediscounts"
	"app/handlers/rateextensions"
	"app/handlers/rateplanarchives"
	"app/handlers/rateplans"
	"app/handlers/recoverycodes"
	"app/handlers/roles"
	"app/handlers/sessions"
	"app/handlers/staff"
	"app/handlers/staffaccess"
	"app/handlers/staffdeactivations"
	"app/handlers/staffinvitations"
	"app/handlers/stays"
	"app/handlers/taxes"
	"app/handlers/twofactorchallenges"
	"app/handlers/twofactorconfirmations"
	"app/handlers/twofactorsetup"
	"app/handlers/unitarchives"
	"app/handlers/unitblockcompletions"
	"app/handlers/unitblocks"
	"app/handlers/unitgroups"
	"app/handlers/units"
	"app/handlers/unittypearchives"
	"app/handlers/unittypes"
	"app/handlers/welcome"
	appmiddleware "app/middleware"
	"app/models"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", welcome.Show).Name("home")

	registerGuestRoutes(route)

	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Post("/logout", sessions.Destroy).Name("logout")
		registerAccountRoutes(route)
		registerAdminRoutes(route)
		registerPropertyRoutes(route)
	})

	if cfg.App.Env == config.Local {
		route.Get("/design", design.Show)
	}

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}

func registerGuestRoutes(route *routing.Router) {
	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/login", sessions.Create).Name("login")
		route.Post("/login", sessions.Store).Name("login.store")
		route.Get("/two-factor-challenge", twofactorchallenges.Create).Name("two-factor.login")
		route.Post("/two-factor-challenge", twofactorchallenges.Store).Name("two-factor.login.store")
		route.Get("/login/verify-device", deviceverifications.Create).Name("login.otp.show")
		route.Middleware(middleware.ThrottlePerMinute(10).WithBucket("login-otp")).
			Post("/login/verify-device", deviceverifications.Store).Name("login.otp.store")
		route.Post("/login/verify-device/resend", deviceverificationresends.Store).Name("login.otp.resend")
		route.Get("/forgot-password", passwordresetlinks.Create).Name("password.request")
		route.Post("/forgot-password", passwordresetlinks.Store).Name("password.email")
		route.Get("/reset-password/{token}", passwordresets.Create).Name("password.reset")
		route.Post("/reset-password", passwordresets.Store).Name("password.update")
		route.Get("/invitations/{token}", invitations.Show).Name("invitations.show")
		route.Post("/invitations/{token}", invitations.Store).Name("invitations.accept")
	})
}

func registerAccountRoutes(route *routing.Router) {
	route.Get("/account/password", accountpasswords.Edit).Name("account.password.edit")
	route.Put("/account/password", accountpasswords.Update).Name("account.password.update")
	route.Get("/account/security", accountsecurity.Edit).Name("account.security.edit")
	route.Post("/account/two-factor", twofactorsetup.Store).Name("account.two-factor.store")
	route.Delete("/account/two-factor", twofactorsetup.Destroy).Name("account.two-factor.destroy")
	route.Post("/account/two-factor/confirm", twofactorconfirmations.Store).Name("account.two-factor.confirm")
	route.Post("/account/two-factor/recovery-codes", recoverycodes.Store).Name("account.two-factor.recovery-codes.store")
}

func registerAdminRoutes(route *routing.Router) {
	route.Prefix("/admin").Middleware(appmiddleware.EnsurePlatformAdmin{}).Group(func(route *routing.Router) {
		route.Get("/settings", adminsettings.Edit).Name("admin.settings.edit")
		route.Get("/properties", adminproperties.Index).Name("admin.properties.index")

		route.Middleware(appmiddleware.RequireSupportTwoFactor{}).Group(func(route *routing.Router) {
			route.Put("/settings", adminsettings.Update).Name("admin.settings.update")
			route.Post("/properties", adminproperties.Store).Name("admin.properties.store")
			route.Post("/properties/{code}/suspensions", adminpropertysuspensions.Store).Name("admin.properties.suspensions.store")
			route.Delete("/properties/{code}/suspensions", adminpropertysuspensions.Destroy).Name("admin.properties.suspensions.destroy")
			route.Put("/properties/{code}/features/{feature}", adminfeatures.Update).Name("admin.properties.features.update")
			route.Post("/property-groups", adminpropertygroups.Store).Name("admin.property-groups.store")
		})
	})
}

func registerPropertyRoutes(route *routing.Router) {
	route.Prefix("/p/{code}").Middleware(appmiddleware.EnsurePropertyAccess{}).Group(func(route *routing.Router) {
		route.Get("", func(r *web.Request) *web.Response {
			prop := appmiddleware.CurrentProperty(r)
			return web.Redirect(actions.PropertyLandingPath(r, prop, models.CurrentUser(r)))
		}).Name("property.home")

		registerPropertySettingsRoutes(route)
		registerUnitRoutes(route)
		registerRateRoutes(route)
		registerGuestCRMRoutes(route)
		registerOperationsRoutes(route)
	})
}

func registerGuestCRMRoutes(route *routing.Router) {
	can := func(p models.Permission) appmiddleware.RequirePermission {
		return appmiddleware.RequirePermission{Permission: p}
	}

	route.Middleware(can(models.PermGuestsView)).Group(func(route *routing.Router) {
		route.Get("/guests", guests.Index).Name("guests.index")
		route.Get("/guests/{guest}", guests.Show).Name("guests.show")
	})
	route.Middleware(can(models.PermGuestsManage)).Group(func(route *routing.Router) {
		route.Post("/guests", guests.Store).Name("guests.store")
		route.Put("/guests/{guest}", guests.Update).Name("guests.update")
		route.Post("/guests/{guest}/vip", guestvip.Store).Name("guests.vip.store")
		route.Delete("/guests/{guest}/vip", guestvip.Destroy).Name("guests.vip.destroy")
		route.Post("/guests/{guest}/notes", guestnotes.Store).Name("guests.notes.store")
	})
	route.Middleware(can(models.PermGuestsBlacklist)).Group(func(route *routing.Router) {
		route.Post("/guests/{guest}/blacklist", guestblacklists.Store).Name("guests.blacklist.store")
		route.Delete("/guests/{guest}/blacklist", guestblacklists.Destroy).Name("guests.blacklist.destroy")
	})
	route.Middleware(can(models.PermGuestsAnonymize)).
		Post("/guests/{guest}/anonymizations", guestanonymizations.Store).Name("guests.anonymize.store")

	route.Middleware(can(models.PermGuestsViewDocuments)).Group(func(route *routing.Router) {
		route.Get("/guests/{guest}/documents", guestdocuments.Index).Name("guests.documents.index")
		route.Post("/guests/{guest}/documents/{doc}/reveals", guestdocumentreveals.Store).Name("guests.documents.reveal")
		route.Get("/guests/{guest}/documents/{doc}/scans/{side}", guestdocumentscans.Show).Name("guests.documents.scan")
		route.Middleware(can(models.PermGuestsManage)).Group(func(route *routing.Router) {
			route.Post("/guests/{guest}/documents", guestdocuments.Store).Name("guests.documents.store")
			route.Delete("/guests/{guest}/documents/{doc}", guestdocuments.Destroy).Name("guests.documents.destroy")
		})
	})
}

func registerRateRoutes(route *routing.Router) {
	can := func(p models.Permission) appmiddleware.RequirePermission {
		return appmiddleware.RequirePermission{Permission: p}
	}

	route.Middleware(can(models.PermRatesView)).Group(func(route *routing.Router) {
		route.Get("/rates/plans", rateplans.Index).Name("rates.plans.index")
		route.Get("/rates/calendar", ratecalendar.Index).Name("rates.calendar")
	})

	route.Middleware(can(models.PermRatesManage)).Group(func(route *routing.Router) {
		route.Post("/rates/plans", rateplans.Store).Name("rates.plans.store")
		route.Put("/rates/plans/{plan}", rateplans.Update).Name("rates.plans.update")
		route.Post("/rates/plans/{plan}/archives", rateplanarchives.Store).Name("rates.plans.archives.store")
		route.Put("/rates/plans/{plan}/discounts", ratediscounts.Update).Name("rates.plans.discounts.update")
		route.Put("/rates/calendar", ratecalendar.Update).Name("rates.calendar.update")
		route.Post("/rates/plans/{plan}/extensions", rateextensions.Store).Name("rates.plans.extensions.store")
	})

	route.Middleware(can(models.PermReservationsView)).Get("/availability", availability.Index).Name("availability.index")
}

func registerUnitRoutes(route *routing.Router) {
	can := func(p models.Permission) appmiddleware.RequirePermission {
		return appmiddleware.RequirePermission{Permission: p}
	}

	route.Middleware(can(models.PermUnitsView)).Group(func(route *routing.Router) {
		route.Get("/units", units.Index).Name("units.index")
		route.Get("/unit-types", unittypes.Index).Name("unit-types.index")
	})

	route.Middleware(can(models.PermUnitsManage)).Group(func(route *routing.Router) {
		route.Post("/units", units.Store).Name("units.store")
		route.Put("/units/{unit}", units.Update).Name("units.update")
		route.Post("/units/{unit}/archives", unitarchives.Store).Name("units.archives.store")
		route.Delete("/units/{unit}/archives", unitarchives.Destroy).Name("units.archives.destroy")
		route.Post("/unit-types", unittypes.Store).Name("unit-types.store")
		route.Put("/unit-types/{unitType}", unittypes.Update).Name("unit-types.update")
		route.Post("/unit-types/{unitType}/archives", unittypearchives.Store).Name("unit-types.archives.store")
		route.Delete("/unit-types/{unitType}/archives", unittypearchives.Destroy).Name("unit-types.archives.destroy")
		route.Post("/unit-groups", unitgroups.Store).Name("unit-groups.store")
		route.Put("/unit-groups/{group}", unitgroups.Update).Name("unit-groups.update")
		route.Delete("/unit-groups/{group}", unitgroups.Destroy).Name("unit-groups.destroy")
	})

	route.Middleware(can(models.PermUnitsBlock)).Group(func(route *routing.Router) {
		route.Get("/unit-blocks", unitblocks.Index).Name("unit-blocks.index")
		route.Post("/unit-blocks", unitblocks.Store).Name("unit-blocks.store")
		route.Put("/unit-blocks/{block}", unitblocks.Update).Name("unit-blocks.update")
		route.Delete("/unit-blocks/{block}", unitblocks.Destroy).Name("unit-blocks.destroy")
		route.Post("/unit-blocks/{block}/completions", unitblockcompletions.Store).Name("unit-blocks.completions.store")
	})
}

func registerOperationsRoutes(route *routing.Router) {
	can := func(p models.Permission) appmiddleware.RequirePermission {
		return appmiddleware.RequirePermission{Permission: p}
	}

	route.Middleware(can(models.PermNightAuditRun)).Post("/business-date", businessdates.Store).Name("business-date.store")
	route.Middleware(can(models.PermReservationsView)).Get("/stays", stays.Index).Name("stays.index")
	route.Middleware(can(models.PermReservationsManage)).Get("/stays/create", stays.Create).Name("stays.create")
	route.Middleware(can(models.PermReservationsManage)).Post("/stays", stays.Store).Name("stays.store")
	route.Middleware(can(models.PermReservationsView)).Get("/stays/{stay}/folio", folios.Show).Name("stays.folio")
	route.Middleware(can(models.PermFolioPostCharge)).Post("/stays/{stay}/night-charges", nightcharges.Store).Name("stays.night-charges.store")
	route.Middleware(can(models.PermPaymentRecord)).Post("/stays/{stay}/payments", payments.Store).Name("stays.payments.store")
	route.Middleware(can(models.PermFolioReverse)).Post("/stays/{stay}/folio-lines/{line}/reversals", linereversals.Store).Name("stays.folio-lines.reversals.store")
	route.Middleware(can(models.PermFolioClose)).Post("/stays/{stay}/folio-closures", folioclosures.Store).Name("stays.folio-closures.store")
	route.Middleware(can(models.PermFolioReopen)).Delete("/stays/{stay}/folio-closures", folioclosures.Destroy).Name("stays.folio-closures.destroy")
}

func registerPropertySettingsRoutes(route *routing.Router) {
	route.Middleware(appmiddleware.RequirePermission{Permission: models.PermSettingsManage}).Group(func(route *routing.Router) {
		route.Get("/settings/property", propertysettings.Edit).Name("settings.property.edit")
		route.Put("/settings/property", propertysettings.Update).Name("settings.property.update")
		route.Get("/settings/catalogues", catalogues.Index).Name("settings.catalogues.index")
		route.Post("/settings/charge-items", chargeitems.Store).Name("settings.charge-items.store")
		route.Put("/settings/charge-items/{item}", chargeitems.Update).Name("settings.charge-items.update")
		route.Post("/settings/taxes", taxes.Store).Name("settings.taxes.store")
		route.Put("/settings/taxes/{tax}", taxes.Update).Name("settings.taxes.update")
		route.Post("/settings/payment-methods", paymentmethods.Store).Name("settings.payment-methods.store")
		route.Put("/settings/payment-methods/{method}", paymentmethods.Update).Name("settings.payment-methods.update")
	})

	route.Middleware(appmiddleware.RequirePermission{Permission: models.PermStaffView}).Group(func(route *routing.Router) {
		route.Get("/settings/staff", staff.Index).Name("settings.staff.index")
	})

	route.Middleware(appmiddleware.RequirePermission{Permission: models.PermStaffManage}).Group(func(route *routing.Router) {
		route.Post("/settings/invitations", staffinvitations.Store).Name("settings.staff.invitations.store")
		route.Delete("/settings/invitations/{invitation}", staffinvitations.Destroy).Name("settings.staff.invitations.destroy")
		route.Post("/settings/staff/{user}/deactivations", staffdeactivations.Store).Name("settings.staff.deactivations.store")
		route.Delete("/settings/staff/{user}/deactivations", staffdeactivations.Destroy).Name("settings.staff.deactivations.destroy")
		route.Post("/settings/staff/access", staffaccess.Store).Name("settings.staff.access.store")
	})

	route.Middleware(appmiddleware.RequirePermission{Permission: models.PermRolesManage}).Group(func(route *routing.Router) {
		route.Post("/settings/roles", roles.Store).Name("settings.roles.store")
		route.Put("/settings/roles/{role}", roles.Update).Name("settings.roles.update")
	})
}
