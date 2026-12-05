package ownerportal

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions/owners"
	"app/guards"
	"app/models"
)

func Index(r *web.Request) *web.Response {
	landing, err := owners.ListOwnerPortalLanding(r, models.CurrentUser(r))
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
	prop := guards.CurrentOwnerProperty(r)
	owner := guards.CurrentUnitOwner(r)
	link := guards.CurrentOwnerLink(r)
	scope := owners.OwnerPortalScope{
		PropertyID: prop.ID, OwnerID: owner.ID, UserID: link.UserID, LinkID: link.ID,
	}
	dash, err := owners.LoadOwnerDashboard(r, prop, owner, scope)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Owner/Dashboard", inertia.Props{
		"dashboard": dash,
	})
}
