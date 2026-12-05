package ownerportal

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	appmiddleware "app/middleware"
	"app/models"
)

func Index(r *web.Request) *web.Response {
	landing, err := actions.ListOwnerPortalLanding(r, models.CurrentUser(r))
	if err != nil {
		return web.Fail(err)
	}
	if len(landing.Invitations) == 0 && len(landing.Properties) == 1 {
		return web.Redirect("/owner/" + landing.Properties[0].Code)
	}
	return inertia.Render("Owner/Index", inertia.Props{
		"properties":  landing.Properties,
		"invitations": landing.Invitations,
	})
}

func Show(r *web.Request) *web.Response {
	prop := appmiddleware.CurrentOwnerProperty(r)
	owner := appmiddleware.CurrentUnitOwner(r)
	link := appmiddleware.CurrentOwnerLink(r)
	scope := actions.OwnerPortalScope{
		PropertyID: prop.ID, OwnerID: owner.ID, UserID: link.UserID, LinkID: link.ID,
	}
	dash, err := actions.LoadOwnerDashboard(r, prop, owner, scope)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Owner/Dashboard", inertia.Props{
		"dashboard": dash,
	})
}
