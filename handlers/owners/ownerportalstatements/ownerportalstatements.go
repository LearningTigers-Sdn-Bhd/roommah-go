package ownerportalstatements

import (
	"errors"
	"net/http"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions/owners"
	"app/guards"
	"app/handlers/documents"
)

func Index(r *web.Request) *web.Response {
	prop := guards.CurrentOwnerProperty(r)
	owner := guards.CurrentUnitOwner(r)
	link := guards.CurrentOwnerLink(r)
	scope := owners.OwnerPortalScope{PropertyID: prop.ID, OwnerID: owner.ID, UserID: link.UserID, LinkID: link.ID}

	page, err := owners.LoadOwnerPortalStatements(r, prop, scope)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Owner/Statements", inertia.Props{
		"page":    page,
		"baseUrl": "/owner/" + prop.Code,
	})
}

func Show(r *web.Request) *web.Response {
	prop := guards.CurrentOwnerProperty(r)
	owner := guards.CurrentUnitOwner(r)
	link := guards.CurrentOwnerLink(r)
	scope := owners.OwnerPortalScope{PropertyID: prop.ID, OwnerID: owner.ID, UserID: link.UserID, LinkID: link.ID}
	statementID, err := r.PathInt("statement")
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}

	detail, err := owners.LoadOwnerPortalStatementDetail(r, prop, scope, statementID)
	if err != nil {
		if errors.Is(err, owners.ErrOwnerScopeNotFound) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}
	if q, _ := r.Query[struct {
		Format string `json:"format"`
	}](); q.Format == "pdf" {
		return documents.OwnerStatement(detail)
	}

	return inertia.Render("Owner/StatementShow", inertia.Props{
		"statement": detail,
		"baseUrl":   "/owner/" + prop.Code,
	})
}
