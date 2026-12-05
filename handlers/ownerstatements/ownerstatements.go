package ownerstatements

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

type StatementsQuery struct {
	Month string `json:"month"`
}

type IssueStatementForm struct {
	ExpectedRevision *int `json:"expected_revision"`
}

func Index(r *web.Request) *web.Response {
	prop := appmiddleware.CurrentProperty(r)
	q, _ := r.Query[StatementsQuery]()

	page, err := actions.ListStaffOwnerStatements(r, prop, q.Month)
	if err != nil {
		if errors.Is(err, actions.ErrStatementInvalidMonthParam) {
			return web.Invalid("month", err.Error())
		}
		return web.Fail(err)
	}

	return inertia.Render("Finance/OwnerStatements", inertia.Props{
		"page":      page,
		"canManage": appmiddleware.HasPermission(r, models.PermOwnerStatementsManage),
		"baseUrl":   "/p/" + prop.Code + "/finance/owner-statements",
	})
}

func Show(r *web.Request) *web.Response {
	prop := appmiddleware.CurrentProperty(r)
	ownerID, err := r.PathInt("owner")
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	month := r.PathValue("month")

	detail, err := actions.LoadStaffOwnerStatementDetail(r, prop, ownerID, month)
	if err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		if errors.Is(err, actions.ErrStatementInvalidMonthParam) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}

	return inertia.Render("Finance/OwnerStatementShow", inertia.Props{
		"detail":        detail,
		"methodOptions": models.OwnerPayoutMethodOptions(),
		"canManage":     appmiddleware.HasPermission(r, models.PermOwnerStatementsManage),
		"baseUrl":       "/p/" + prop.Code + "/finance/owner-statements",
		"statementBase": "/p/" + prop.Code + "/finance/statements",
	})
}

func Store(r *web.Request) *web.Response {
	prop := appmiddleware.CurrentProperty(r)
	ownerID, err := r.PathInt("owner")
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	monthStr := r.PathValue("month")
	month, err := actions.ParseStatementMonth(monthStr)
	if err != nil {
		return web.Invalid("month", err.Error())
	}

	form, _ := r.Bind[IssueStatementForm]()

	st, err := actions.IssueOwnerStatement(r, prop, models.CurrentUser(r), ownerID, month, form.ExpectedRevision)
	if err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		if errors.Is(err, actions.ErrStatementMonthNotCompleted) ||
			errors.Is(err, actions.ErrStatementOwnerNoUnitsInMonth) ||
			errors.Is(err, actions.ErrStatementRevisionConflict) {
			return web.Invalid("statement", err.Error())
		}
		return web.Fail(err)
	}

	verb := "issued"
	if st.Revision > 1 {
		verb = "reissued"
	}
	inertia.Flash(r, "toast", fmt.Sprintf("Statement %s (%s) %s.", st.Number, st.RevisionLabel(), verb))
	return web.Redirect(fmt.Sprintf("/p/%s/finance/owner-statements/%d/%s", prop.Code, ownerID, month.Format("2006-01")))
}
