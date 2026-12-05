package ownerstatementarchives

import (
	"errors"
	"fmt"
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	appmiddleware "app/middleware"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	prop := appmiddleware.CurrentProperty(r)
	statementID, err := r.PathInt("statement")
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}

	st, err := actions.ArchiveOwnerStatement(r, prop, models.CurrentUser(r), statementID)
	if err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		if errors.Is(err, actions.ErrStatementAlreadyArchived) || errors.Is(err, actions.ErrStatementHasPayoutsNoArchive) {
			return web.Invalid("statement", err.Error())
		}
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", fmt.Sprintf("Statement %s archived.", st.Number))
	return web.Redirect(fmt.Sprintf("/p/%s/finance/owner-statements/%d/%s", prop.Code, st.UnitOwnerID, st.Month.Format("2006-01")))
}
