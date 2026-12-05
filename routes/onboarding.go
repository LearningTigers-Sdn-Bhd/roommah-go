package routes

import (
	"net/http"

	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/guards"
	"app/handlers/onboarding/goliverequests"
	"app/handlers/onboarding/onboarding"
	"app/handlers/onboarding/testdrive"
	"app/models"
)

type requirePropertyOwner struct{}

func (requirePropertyOwner) Handle(r *web.Request, next web.Next) *web.Response {
	if role := guards.CurrentRole(r); role == nil || !role.IsOwner() {
		return web.Abort(http.StatusForbidden)
	}
	return next(r)
}

func registerOnboardingRoutes(route *routing.Router) {
	route.Prefix("/onboarding").Middleware(can(models.PermOnboardingManage), requirePropertyOwner{}).Group(func(route *routing.Router) {
		route.Get("", onboarding.Index).Name("onboarding.index")
		route.Get("/test-drive", testdrive.Show).Name("onboarding.test-drive.show")
		route.Get("/{step}", onboarding.Show).Name("onboarding.step.show")
		route.Post("/{step}", onboarding.Store).Name("onboarding.step.store")
		route.Post("/go-live", goliverequests.Store).Name("onboarding.go-live.store")
		route.Delete("/go-live", goliverequests.Destroy).Name("onboarding.go-live.destroy")
	})
}
