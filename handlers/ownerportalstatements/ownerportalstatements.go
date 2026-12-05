package ownerportalstatements

import (
	"errors"
	"net/http"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	appmiddleware "app/middleware"
)

func Index(r *web.Request) *web.Response {
	prop := appmiddleware.CurrentOwnerProperty(r)
	owner := appmiddleware.CurrentUnitOwner(r)
	link := appmiddleware.CurrentOwnerLink(r)
	scope := actions.OwnerPortalScope{PropertyID: prop.ID, OwnerID: owner.ID, UserID: link.UserID, LinkID: link.ID}

	page, err := actions.LoadOwnerPortalStatements(r, prop, scope)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Owner/Statements", inertia.Props{
		"page":    page,
		"baseUrl": "/owner/" + prop.Code,
	})
}

func Show(r *web.Request) *web.Response {
	prop := appmiddleware.CurrentOwnerProperty(r)
	owner := appmiddleware.CurrentUnitOwner(r)
	link := appmiddleware.CurrentOwnerLink(r)
	scope := actions.OwnerPortalScope{PropertyID: prop.ID, OwnerID: owner.ID, UserID: link.UserID, LinkID: link.ID}
	statementID, err := r.PathInt("statement")
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}

	detail, err := actions.LoadOwnerPortalStatementDetail(r, prop, scope, statementID)
	if err != nil {
		if errors.Is(err, actions.ErrOwnerScopeNotFound) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}
	return inertia.Render("Owner/StatementShow", inertia.Props{
		"statement": detail,
		"baseUrl":   "/owner/" + prop.Code,
	})
}
