package routes

import (
	"go.laravel.com/routing"

	"app/handlers/adminownerinvitations"
	appmiddleware "app/middleware"
)

func registerOnboardingAdminRoutes(route *routing.Router) {
	route.Prefix("/admin").Middleware(appmiddleware.EnsurePlatformAdmin{Forbidden: true}).Group(func(route *routing.Router) {
		route.Middleware(appmiddleware.RequireSupportTwoFactor{}).
			Get("/properties/{code}/owner-invitations", adminownerinvitations.Create).Name("admin.owner-invitations.create")
		route.Middleware(appmiddleware.RequireSupportTwoFactor{}).
			Post("/properties/{code}/owner-invitations", adminownerinvitations.Store).Name("admin.owner-invitations.store")
	})
}
