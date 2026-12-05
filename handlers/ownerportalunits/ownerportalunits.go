package ownerportalunits

import (
	"errors"
	"net/http"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions/owners"
	"app/guards"
)

func Show(r *web.Request) *web.Response {
	unitID, err := r.PathInt("unit")
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	prop := guards.CurrentOwnerProperty(r)
	owner := guards.CurrentUnitOwner(r)
	link := guards.CurrentOwnerLink(r)
	scope := owners.OwnerPortalScope{
		PropertyID: prop.ID, OwnerID: owner.ID, UserID: link.UserID, LinkID: link.ID,
	}
	detail, err := owners.LoadOwnerUnitDetail(r, prop, scope, unitID)
	if err != nil {
		if errors.Is(err, owners.ErrOwnerScopeNotFound) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}
	return inertia.Render("Owner/UnitShow", inertia.Props{
		"unit":         detail,
		"propertyCode": prop.Code,
	})
}
