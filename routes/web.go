package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/accountpasswords"
	"app/handlers/accountsecurity"
	"app/handlers/adminbookingmode"
	"app/handlers/adminbookingregistry"
	"app/handlers/adminfeatures"
	"app/handlers/adminproperties"
	"app/handlers/adminpropertygroups"
	"app/handlers/adminpropertysuspensions"
	"app/handlers/adminsettings"
	"app/handlers/design"
	"app/handlers/deviceverificationresends"
	"app/handlers/deviceverifications"
	"app/handlers/guestconcierge"
	"app/handlers/guestprecheckin"
	"app/handlers/guestprecheckindocs"
	"app/handlers/guestregistrationcards"
	"app/handlers/invitations"
	"app/handlers/passwordresetlinks"
	"app/handlers/passwordresets"
	"app/handlers/recoverycodes"
	"app/handlers/sessions"
	"app/handlers/twofactorchallenges"
	"app/handlers/twofactorconfirmations"
	"app/handlers/twofactorsetup"
	"app/handlers/welcome"
	appmiddleware "app/middleware"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", welcome.Show).Name("home")

	registerGuestRoutes(route)
	registerGuestPortalRoutes(route)
	registerBookingWeb(route)

	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Post("/logout", sessions.Destroy).Name("logout")
		registerAccountRoutes(route)
		registerVerificationRoutes(route)
		registerAdminRoutes(route)
		registerOnboardingAdminRoutes(route)
		registerPropertyRoutes(route)
		registerOwnerPortalRoutes(route)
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
		appmiddleware.VerifyGuestStayLink{AllowCheckedOut: true},
	).Get("/guest/{code}/stays/{stay}", guestconcierge.Show).Name("guest.concierge.show")

	route.Prefix("/guest/{code}/stays/{stay}").
		Middleware(
			middleware.ThrottlePerMinute(30).WithBucket("guest-portal"),
			appmiddleware.VerifyGuestStayLink{},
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
	route.Post("/account/two-factor", twofactorsetup.Store).Name("account.two-factor.store")
	route.Delete("/account/two-factor", twofactorsetup.Destroy).Name("account.two-factor.destroy")
	route.Post("/account/two-factor/confirm", twofactorconfirmations.Store).Name("account.two-factor.confirm")
	route.Post("/account/two-factor/recovery-codes", recoverycodes.Store).Name("account.two-factor.recovery-codes.store")
}

func registerAdminRoutes(route *routing.Router) {
	route.Prefix("/admin").Middleware(appmiddleware.EnsurePlatformAdmin{}).Group(func(route *routing.Router) {
		route.Get("/settings", adminsettings.Edit).Name("admin.settings.edit")
		route.Get("/properties", adminproperties.Index).Name("admin.properties.index")
		route.Get("/booking-registry", adminbookingregistry.Index).Name("admin.booking-registry.index")

		route.Middleware(appmiddleware.RequireSupportTwoFactor{}).Group(func(route *routing.Router) {
			registerBookingRegistryAdminWrites(route)
			route.Put("/settings", adminsettings.Update).Name("admin.settings.update")
			route.Post("/properties", adminproperties.Store).Name("admin.properties.store")
			route.Post("/properties/{code}/suspensions", adminpropertysuspensions.Store).Name("admin.properties.suspensions.store")
			route.Delete("/properties/{code}/suspensions", adminpropertysuspensions.Destroy).Name("admin.properties.suspensions.destroy")
			route.Put("/properties/{code}/booking-engine-mode", adminbookingmode.Update).Name("admin.properties.booking-engine-mode.update")
			route.Put("/properties/{code}/features/{feature}", adminfeatures.Update).Name("admin.properties.features.update")
			route.Post("/property-groups", adminpropertygroups.Store).Name("admin.property-groups.store")
		})
	})
}
