package companystatements

import (
	"fmt"
	"net/http"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions/access"
	"app/actions/reports"
	"app/guards"
	"app/handlers/cityledger/citycompanies"
	"app/handlers/reports/reportdownloads"
	"app/models"
)

type filters struct {
	From string `json:"from"`
	To   string `json:"to"`
	Page int    `json:"page"`
}

func Show(r *web.Request) *web.Response {
	prop := guards.CurrentProperty(r)
	id, err := r.PathInt("company")
	if err != nil || id <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	company, err := access.FindCompany(r, prop.ID, id)
	if db.IsNotFound(err) {
		return web.Abort(http.StatusNotFound)
	}
	if err != nil {
		return web.Fail(err)
	}
	query, err := r.Query[filters]()
	if err != nil || query.Page < 0 {
		return web.Abort(http.StatusBadRequest)
	}
	from, to, err := reports.CompanyStatementRange(prop, query.From, query.To)
	if err != nil {
		return web.Invalid("from", err.Error())
	}
	statement, err := reports.BuildCompanyStatement(r, prop, company, from, to)
	if err != nil {
		return web.Fail(err)
	}
	detail := citycompanies.BuildDetail(prop.Code, company)
	if strings.HasSuffix(r.URL.Path, ".pdf") {
		return reportdownloads.Send(r, prop, reportdownloads.Download{
			Key: "ar-statement", FileKey: fmt.Sprintf("ar-statement-%d", id), Title: reports.CompanyStatementTitle,
			From: from, To: to, Format: "pdf", Sections: statement.Sections, Audit: map[string]any{"company_id": id},
			Header: []string{company.Name, detail.BillingAddress, "Opening balance " + prop.Currency + " " + statement.OpeningBalance.String()},
		})
	}
	if err := detail.LoadCredit(r, prop.ID); err != nil {
		return web.Fail(err)
	}
	page, pages := reports.PaginateSections(statement.Sections, query.Page, 50)
	return inertia.Render("Finance/CityLedger/Companies/Statement", inertia.Props{
		"company": detail, "statement": statement, "page": page, "pages": pages, "businessDate": prop.BusinessDate, "currency": prop.Currency,
		"canManage": guards.HasPermission(r, models.PermCompanyManage), "urls": citycompanies.CompanyURLs(prop.Code, id),
	})
}
