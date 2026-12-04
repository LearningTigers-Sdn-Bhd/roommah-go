package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/adminfeatures"
	"app/handlers/adminproperties"
	"app/handlers/adminpropertysuspensions"
	"app/handlers/adminsettings"
	"app/handlers/businessdates"
	"app/handlers/design"
	"app/handlers/folioclosures"
	"app/handlers/folios"
	"app/handlers/linereversals"
	"app/handlers/nightcharges"
	"app/handlers/payments"
	"app/handlers/propertysettings"
	"app/handlers/sessions"
	"app/handlers/stays"
	"app/handlers/welcome"
	appmiddleware "app/middleware"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", welcome.Show).Name("home")

	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/login", sessions.Create).Name("login")
		route.Post("/login", sessions.Store).Name("login.store")
	})

	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Post("/logout", sessions.Destroy).Name("logout")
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

func registerAdminRoutes(route *routing.Router) {
	route.Prefix("/admin").Middleware(appmiddleware.EnsurePlatformAdmin{}).Group(func(route *routing.Router) {
		route.Get("/settings", adminsettings.Edit).Name("admin.settings.edit")
		route.Put("/settings", adminsettings.Update).Name("admin.settings.update")
		route.Get("/properties", adminproperties.Index).Name("admin.properties.index")
		route.Post("/properties", adminproperties.Store).Name("admin.properties.store")
		route.Post("/properties/{code}/suspensions", adminpropertysuspensions.Store).Name("admin.properties.suspensions.store")
		route.Delete("/properties/{code}/suspensions", adminpropertysuspensions.Destroy).Name("admin.properties.suspensions.destroy")
		route.Put("/properties/{code}/features/{feature}", adminfeatures.Update).Name("admin.properties.features.update")
	})
}

func registerPropertyRoutes(route *routing.Router) {
	route.Prefix("/p/{code}").Middleware(appmiddleware.EnsurePropertyAccess{}).Group(func(route *routing.Router) {
		route.Get("", func(r *web.Request) *web.Response {
			prop := appmiddleware.CurrentProperty(r)
			return web.Redirect("/p/" + prop.Code + "/stays")
		}).Name("property.home")

		route.Post("/business-date", businessdates.Store).Name("business-date.store")
		route.Get("/settings/property", propertysettings.Edit).Name("settings.property.edit")
		route.Put("/settings/property", propertysettings.Update).Name("settings.property.update")
		route.Get("/stays", stays.Index).Name("stays.index")
		route.Get("/stays/create", stays.Create).Name("stays.create")
		route.Post("/stays", stays.Store).Name("stays.store")
		route.Get("/stays/{stay}/folio", folios.Show).Name("stays.folio")
		route.Post("/stays/{stay}/night-charges", nightcharges.Store).Name("stays.night-charges.store")
		route.Post("/stays/{stay}/payments", payments.Store).Name("stays.payments.store")
		route.Post("/stays/{stay}/folio-lines/{line}/reversals", linereversals.Store).Name("stays.folio-lines.reversals.store")
		route.Post("/stays/{stay}/folio-closures", folioclosures.Store).Name("stays.folio-closures.store")
		route.Delete("/stays/{stay}/folio-closures", folioclosures.Destroy).Name("stays.folio-closures.destroy")
	})
}
