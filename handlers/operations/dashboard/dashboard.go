package dashboard

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions/operations"
	"app/guards"
	"app/models"
)

func Show(r *web.Request) *web.Response {
	prop := guards.CurrentProperty(r)
	canViewCleaning := guards.HasPermission(r, models.PermCleaningView)

	data, err := operations.BuildDashboard(r, prop, canViewCleaning)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Dashboard/Show", inertia.Props{
		"dashboard":     data,
		"canManage":     guards.HasPermission(r, models.PermReservationsManage),
		"canRunAudit":   guards.HasPermission(r, models.PermNightAuditRun),
		"createUrl":     "/p/" + prop.Code + "/stays/create",
		"calendarUrl":   "/p/" + prop.Code + "/calendar",
		"staysUrl":      "/p/" + prop.Code + "/stays",
		"nightAuditUrl": "/p/" + prop.Code + "/night-audit",
	})
}
