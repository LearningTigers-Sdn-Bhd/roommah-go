package ownerstatements

import (
	"errors"
	"fmt"
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions/owners"
	"app/guards"
	"app/handlers/documents"
	"app/models"
)

type StatementsQuery struct {
	Month string `json:"month"`
}

type IssueStatementForm struct {
	ExpectedRevision *int `json:"expected_revision"`
}

func Index(r *web.Request) *web.Response {
	prop := guards.CurrentProperty(r)
	q, _ := r.Query[StatementsQuery]()

	page, err := owners.ListStaffOwnerStatements(r, prop, q.Month)
	if err != nil {
		if errors.Is(err, owners.ErrStatementInvalidMonthParam) {
			return web.Invalid("month", err.Error())
		}
		return web.Fail(err)
	}

	return inertia.Render("Finance/OwnerStatements", inertia.Props{
		"page":      page,
		"canManage": guards.HasPermission(r, models.PermOwnerStatementsManage),
		"baseUrl":   "/p/" + prop.Code + "/finance/owner-statements",
	})
}

func Show(r *web.Request) *web.Response {
	prop := guards.CurrentProperty(r)
	ownerID, err := r.PathInt("owner")
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	month := r.PathValue("month")

	detail, err := owners.LoadStaffOwnerStatementDetail(r, prop, ownerID, month)
	if err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		if errors.Is(err, owners.ErrStatementInvalidMonthParam) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}

	if q, _ := r.Query[struct {
		Format string `json:"format"`
		Payout int64  `json:"payout"`
	}](); q.Format == "pdf" {
		return staffPDF(prop, detail, q.Payout)
	}

	return inertia.Render("Finance/OwnerStatementShow", inertia.Props{
		"detail":        detail,
		"methodOptions": models.OwnerPayoutMethodOptions(),
		"canManage":     guards.HasPermission(r, models.PermOwnerStatementsManage),
		"baseUrl":       "/p/" + prop.Code + "/finance/owner-statements",
		"statementBase": "/p/" + prop.Code + "/finance/statements",
	})
}

func Store(r *web.Request) *web.Response {
	prop := guards.CurrentProperty(r)
	ownerID, err := r.PathInt("owner")
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	monthStr := r.PathValue("month")
	month, err := owners.ParseStatementMonth(monthStr)
	if err != nil {
		return web.Invalid("month", err.Error())
	}

	form, _ := r.Bind[IssueStatementForm]()

	st, err := owners.IssueOwnerStatement(r, prop, models.CurrentUser(r), ownerID, month, form.ExpectedRevision)
	if err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		if errors.Is(err, owners.ErrStatementMonthNotCompleted) ||
			errors.Is(err, owners.ErrStatementOwnerNoUnitsInMonth) ||
			errors.Is(err, owners.ErrStatementRevisionConflict) {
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

func staffPDF(prop *models.Property, detail owners.StaffOwnerStatementDetail, payoutID int64) *web.Response {
	if payoutID != 0 {
		for _, p := range detail.Payouts {
			if p.ID == payoutID {
				return documents.Payout(prop.Name, prop.Currency, p)
			}
		}
		return web.Abort(http.StatusNotFound)
	}
	if detail.Current == nil || detail.CurrentSnapshot == nil {
		return web.Abort(http.StatusNotFound)
	}
	return documents.StaffStatement(prop.Name, detail)
}
