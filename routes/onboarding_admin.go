package routes

import (
	"go.laravel.com/routing"

	"app/handlers/admingolivedecisions"
	"app/handlers/admingolivereviews"
	"app/handlers/adminonboarding"
	"app/handlers/adminownerinvitations"
	appmiddleware "app/middleware"
)

func registerOnboardingAdminRoutes(route *routing.Router) {
	route.Prefix("/admin").Middleware(appmiddleware.EnsurePlatformAdmin{Forbidden: true}).Group(func(route *routing.Router) {
		route.Get("/onboarding", adminonboarding.Index).Name("admin.onboarding.index")
		route.Get("/properties/{code}/go-live", admingolivereviews.Show).Name("admin.go-live.show")
		route.Middleware(appmiddleware.RequireSupportTwoFactor{}).
			Post("/properties/{code}/go-live-decisions", admingolivedecisions.Store).Name("admin.go-live-decisions.store")
		route.Middleware(appmiddleware.RequireSupportTwoFactor{}).
			Get("/properties/{code}/owner-invitations", adminownerinvitations.Create).Name("admin.owner-invitations.create")
		route.Middleware(appmiddleware.RequireSupportTwoFactor{}).
			Post("/properties/{code}/owner-invitations", adminownerinvitations.Store).Name("admin.owner-invitations.store")
	})
}
