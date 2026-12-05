package routes

import (
	"go.laravel.com/routing"

	"app/guards"
	"app/handlers/admin/admingolivedecisions"
	"app/handlers/admin/admingolivereviews"
	"app/handlers/admin/adminonboarding"
	"app/handlers/admin/adminownerinvitations"
)

func registerOnboardingAdminRoutes(route *routing.Router) {
	route.Prefix("/admin").Middleware(guards.EnsurePlatformAdmin{Forbidden: true}).Group(func(route *routing.Router) {
		route.Get("/onboarding", adminonboarding.Index).Name("admin.onboarding.index")
		route.Get("/properties/{code}/go-live", admingolivereviews.Show).Name("admin.go-live.show")
		route.Middleware(guards.RequireSupportTwoFactor{}).
			Post("/properties/{code}/go-live-decisions", admingolivedecisions.Store).Name("admin.go-live-decisions.store")
		route.Middleware(guards.RequireSupportTwoFactor{}).
			Get("/properties/{code}/owner-invitations", adminownerinvitations.Create).Name("admin.owner-invitations.create")
		route.Middleware(guards.RequireSupportTwoFactor{}).
			Post("/properties/{code}/owner-invitations", adminownerinvitations.Store).Name("admin.owner-invitations.store")
	})
}
