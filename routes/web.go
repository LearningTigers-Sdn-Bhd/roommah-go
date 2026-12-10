package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/guards"
	"app/handlers/access/accountpasswords"
	"app/handlers/access/accountsecurity"
	"app/handlers/access/deviceverificationresends"
	"app/handlers/access/deviceverifications"
	"app/handlers/access/invitations"
	"app/handlers/access/othersessions"
	"app/handlers/access/passwordresetlinks"
	"app/handlers/access/passwordresets"
	"app/handlers/access/recoverycodes"
	"app/handlers/access/sessions"
	"app/handlers/access/trusteddevices"
	"app/handlers/access/twofactorchallenges"
	"app/handlers/access/twofactorconfirmations"
	"app/handlers/access/twofactorsetup"
	"app/handlers/admin/adminbookingmode"
	"app/handlers/admin/adminbookingregistry"
	"app/handlers/admin/admindashboard"
	"app/handlers/admin/admindoorlockproviders"
	"app/handlers/admin/adminfeatures"
	"app/handlers/admin/adminproperties"
	"app/handlers/admin/adminpropertygroups"
	"app/handlers/admin/adminpropertystaff"
	"app/handlers/admin/adminpropertysuspensions"
	"app/handlers/admin/adminsettings"
	"app/handlers/admin/adminsignins"
	"app/handlers/admin/adminsupport"
	"app/handlers/guests/guestconcierge"
	"app/handlers/guests/guestprecheckin"
	"app/handlers/guests/guestprecheckindocs"
	"app/handlers/guests/guestregistrationcards"
	"app/handlers/guests/mykadreaderdownloads"
	"app/handlers/pages/design"
	"app/handlers/pages/marketing"
	"app/handlers/pages/welcome"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", welcome.Show).Name("home")
	route.Get("/features", marketing.Features).Name("marketing.features")
	route.Get("/pricing", marketing.Pricing).Name("marketing.pricing")
	route.Get("/downloads/mykad-reader/{platform}", mykadreaderdownloads.Show).Name("mykad-reader.download")
	registerPublicContactRoutes(route)

	registerGuestRoutes(route)
	registerGuestPortalRoutes(route)
	registerPublicAIRoutes(route)
	registerBookingWeb(route)

	route.Middleware(auth.Authenticate{}, guards.TouchSignInSession{}).Group(func(route *routing.Router) {
		route.Post("/logout", sessions.Destroy).Name("logout")
		route.Middleware(guards.EnsurePlatformAdmin{}).Delete("/support/session", adminsupport.Destroy).Name("support.sessions.destroy")
		registerAccountRoutes(route)
		registerPartnerRoutes(route)
		registerVerificationRoutes(route)
		registerAdminRoutes(route)
		registerOnboardingAdminRoutes(route)
		registerPropertyRoutes(route)
		registerGroupRoutes(route)
		registerOwnerPortalRoutes(route)
		registerCompanyPortalRoutes(route)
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
		registerRegistrationRoutes(route)
		registerPublicPartnerRoutes(route)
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

func registerGuestPortalRoutes(route *routing.Router) {
	route.Middleware(
		middleware.ThrottlePerMinute(30).WithBucket("guest-portal"),
		guards.VerifyGuestStayLink{AllowCheckedOut: true},
	).Group(func(route *routing.Router) {
		route.Get("/guest/{code}/stays/{stay}", guestconcierge.Show).Name("guest.concierge.show")
		route.Post("/guest/{code}/stays/{stay}", guestconcierge.Store).Name("guest.concierge.store")
		registerConciergeStayActions(route)
	})

	route.Prefix("/guest/{code}/stays/{stay}").
		Middleware(
			middleware.ThrottlePerMinute(30).WithBucket("guest-portal"),
			guards.VerifyGuestStayLink{},
		).
		Group(func(route *routing.Router) {
			route.Get("/pre-check-in", guestprecheckin.Show).Name("guest.pre-check-in.show")
			route.Post("/pre-check-in", guestprecheckin.Store).Name("guest.pre-check-in.store")
			route.Middleware(middleware.ThrottlePerMinute(10).WithBucket("guest-upload")).
				Post("/pre-check-in/documents", guestprecheckindocs.Store).Name("guest.pre-check-in.documents.store")
			route.Get("/registration-card", guestregistrationcards.Show).Name("guest.registration-card.show")
			route.Post("/registration-card/sign", guestregistrationcards.Store).Name("guest.registration-card.sign")
		})
}

func registerAccountRoutes(route *routing.Router) {
	route.Get("/account/password", accountpasswords.Edit).Name("account.password.edit")
	route.Put("/account/password", accountpasswords.Update).Name("account.password.update")
	route.Get("/account/security", accountsecurity.Edit).Name("account.security.edit")
	route.Delete("/account/other-sessions", othersessions.Destroy).Name("account.other-sessions.destroy")
	route.Delete("/account/trusted-devices/{device}", trusteddevices.Destroy).Name("account.trusted-devices.destroy")
	route.Post("/account/two-factor", twofactorsetup.Store).Name("account.two-factor.store")
	route.Delete("/account/two-factor", twofactorsetup.Destroy).Name("account.two-factor.destroy")
	route.Post("/account/two-factor/confirm", twofactorconfirmations.Store).Name("account.two-factor.confirm")
	route.Post("/account/two-factor/recovery-codes", recoverycodes.Store).Name("account.two-factor.recovery-codes.store")
}

func registerAdminRoutes(route *routing.Router) {
	route.Prefix("/admin").Middleware(guards.EnsurePlatformAdmin{}).Group(func(route *routing.Router) {
		registerAdminCommissionRoutes(route)
		registerAdminPartnerReads(route)
		registerAdminEnquiryReads(route)
		registerAdminAIAssistantReads(route)
		registerAdminChannelRoutes(route)
		route.Get("", admindashboard.Show).Name("admin.dashboard")
		route.Get("/settings", adminsettings.Edit).Name("admin.settings.edit")
		route.Get("/sign-in-log", adminsignins.Index).Name("admin.sign-ins.index")
		route.Get("/properties", adminproperties.Index).Name("admin.properties.index")
		route.Get("/properties/{code}", adminproperties.Show).Name("admin.properties.show")
		route.Get("/properties/{code}/staff", adminpropertystaff.Index).Name("admin.properties.staff.index")
		route.Get("/properties/{code}/features", adminfeatures.Edit).Name("admin.properties.features.edit")
		route.Get("/booking-registry", adminbookingregistry.Index).Name("admin.booking-registry.index")

		route.Middleware(guards.RequireSupportTwoFactor{}).Group(func(route *routing.Router) {
			registerBookingRegistryAdminWrites(route)
			registerAdminPartnerWrites(route)
			registerAdminEnquiryWrites(route)
			registerAdminAIAssistantWrites(route)
			route.Post("/properties/{code}/support-access", adminsupport.Store).Name("admin.support.store")
			route.Put("/settings", adminsettings.Update).Name("admin.settings.update")
			route.Post("/properties", adminproperties.Store).Name("admin.properties.store")
			route.Post("/properties/{code}/suspensions", adminpropertysuspensions.Store).Name("admin.properties.suspensions.store")
			route.Delete("/properties/{code}/suspensions", adminpropertysuspensions.Destroy).Name("admin.properties.suspensions.destroy")
			route.Put("/properties/{code}/booking-engine-mode", adminbookingmode.Update).Name("admin.properties.booking-engine-mode.update")
			route.Put("/properties/{code}/features/{feature}", adminfeatures.Update).Name("admin.properties.features.update")
			route.Put("/properties/{code}/door-lock-providers", admindoorlockproviders.Update).Name("admin.properties.door-lock-providers.update")
			route.Post("/property-groups", adminpropertygroups.Store).Name("admin.property-groups.store")
		})
	})
}
