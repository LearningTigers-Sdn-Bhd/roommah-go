package dashboard

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	appmiddleware "app/middleware"
	"app/models"
)

func Show(r *web.Request) *web.Response {
	prop := appmiddleware.CurrentProperty(r)
	canViewCleaning := appmiddleware.HasPermission(r, models.PermCleaningView)

	data, err := actions.BuildDashboard(r, prop, canViewCleaning)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Dashboard/Show", inertia.Props{
		"dashboard":     data,
		"canManage":     appmiddleware.HasPermission(r, models.PermReservationsManage),
		"canRunAudit":   appmiddleware.HasPermission(r, models.PermNightAuditRun),
		"createUrl":     "/p/" + prop.Code + "/stays/create",
		"calendarUrl":   "/p/" + prop.Code + "/calendar",
		"staysUrl":      "/p/" + prop.Code + "/stays",
		"nightAuditUrl": "/p/" + prop.Code + "/night-audit",
	})
}
