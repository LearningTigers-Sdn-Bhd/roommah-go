package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/design"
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

		route.Prefix("/p/{code}").Middleware(appmiddleware.EnsurePropertyAccess{}).Group(func(route *routing.Router) {
			route.Get("", func(r *web.Request) *web.Response {
				prop := appmiddleware.CurrentProperty(r)
				return web.Redirect("/p/" + prop.Code + "/stays")
			}).Name("property.home")

			route.Get("/stays", stays.Index).Name("stays.index")
			route.Get("/stays/create", stays.Create).Name("stays.create")
			route.Post("/stays", stays.Store).Name("stays.store")
		})
	})

	if cfg.App.Env == config.Local {
		route.Get("/design", design.Show)
	}

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
