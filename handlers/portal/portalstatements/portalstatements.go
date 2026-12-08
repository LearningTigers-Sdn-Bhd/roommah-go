package portalstatements

import (
	"fmt"
	"net/http"
	"slices"
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions/core"
	"app/actions/ledger"
	"app/actions/portal"
	"app/actions/reports"
	"app/guards"
	"app/handlers/reports/reportdownloads"
	"app/models"
)

type pageQuery struct {
	From string `json:"from"`
	To   string `json:"to"`
	Page int    `json:"page"`
}

func Show(r *web.Request) *web.Response {
	scope := guards.CurrentPortal(r)
	query, err := r.Query[pageQuery]()
	if err != nil || query.Page < 0 || query.Page > 100000 {
		return web.Abort(http.StatusBadRequest)
	}
	summary, err := portal.StatementSummary(r, scope.Property, scope.Company.ID)
	if err != nil {
		return web.Fail(err)
	}
	page := max(query.Page, 1)
	props := inertia.Props{"summary": summary, "page": page}
	switch {
	case strings.HasSuffix(r.URL.Path, "/invoices"):
		rows, err := ledger.PortalArInvoices(r, scope.Property.ID, scope.Company.ID, (page-1)*50)
		if err != nil {
			return web.Fail(err)
		}
		props["tab"], props["invoices"], props["next"] = "invoices", portal.InvoiceRows(rows[:min(50, len(rows))]), len(rows) > 50
	case strings.HasSuffix(r.URL.Path, "/payments"):
		rows, err := portal.PaymentRows(r, scope.Property.ID, scope.Company.ID, (page-1)*50)
		if err != nil {
			return web.Fail(err)
		}
		props["tab"], props["payments"], props["next"] = "payments", rows[:min(50, len(rows))], len(rows) > 50
	case strings.HasSuffix(r.URL.Path, "/slips"):
		if err := slips(r, scope, props); err != nil {
			return web.Fail(err)
		}
	default:
		return statement(r, scope, props, query)
	}
	return inertia.Render("Portal/Statements", props)
}

func slips(r *web.Request, scope guards.PortalScope, props inertia.Props) error {
	p := scope.Property
	c := scope.Company
	proofs, err := ledger.PaymentProofs(r, ledger.PaymentProofScope{PropertyID: p.ID, CompanyID: c.ID})
	if err != nil {
		return err
	}
	open, err := ledger.OpenArInvoices(r, p.ID, c.ID)
	if err != nil {
		return err
	}
	banks, err := core.AvailableBankAccounts(r, p.ID)
	if err != nil {
		return err
	}
	proofs = slices.DeleteFunc(proofs, func(proof models.PaymentProof) bool { return proof.Status == models.PaymentProofAccepted })
	props["tab"], props["proofs"], props["banks"] = "slips", proofs, banks
	props["canUpload"] = c.Status == models.CompanyActive && (c.DirectBillEnabled || len(open) > 0)
	return nil
}

func statement(r *web.Request, scope guards.PortalScope, props inertia.Props, query pageQuery) *web.Response {
	prop := &scope.Property
	company := scope.Company
	from, to, err := reports.CompanyStatementRange(prop, query.From, query.To)
	if err != nil {
		return web.Invalid("from", err.Error())
	}
	statement, err := reports.BuildCompanyStatement(r, prop, company, from, to)
	if err != nil {
		return web.Fail(err)
	}
	if strings.HasSuffix(r.URL.Path, "/pdf") {
		return reportdownloads.Send(r, prop, reportdownloads.Download{
			Key: "ar-statement", FileKey: fmt.Sprintf("ar-statement-%d", company.ID), Title: reports.CompanyStatementTitle,
			From: from, To: to, Format: "pdf", Sections: statement.Sections,
			Header: []string{company.Name, "Opening balance " + prop.Currency + " " + statement.OpeningBalance.String()},
		}).WithHeader("Cache-Control", "private, no-store")
	}
	page, pages := reports.PaginateSections(statement.Sections, query.Page, 50)
	props["tab"], props["statement"], props["page"], props["next"] = "statement", statement, page, page < pages
	return inertia.Render("Portal/Statements", props)
}
