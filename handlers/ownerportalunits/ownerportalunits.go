package ownerportalunits

import (
	"errors"
	"net/http"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	appmiddleware "app/middleware"
)

func Show(r *web.Request) *web.Response {
	unitID, err := r.PathInt("unit")
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	prop := appmiddleware.CurrentOwnerProperty(r)
	owner := appmiddleware.CurrentUnitOwner(r)
	link := appmiddleware.CurrentOwnerLink(r)
	scope := actions.OwnerPortalScope{
		PropertyID: prop.ID, OwnerID: owner.ID, UserID: link.UserID, LinkID: link.ID,
	}
	detail, err := actions.LoadOwnerUnitDetail(r, prop, scope, unitID)
	if err != nil {
		if errors.Is(err, actions.ErrOwnerScopeNotFound) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}
	return inertia.Render("Owner/UnitShow", inertia.Props{
		"unit":         detail,
		"propertyCode": prop.Code,
	})
}
