package agentpayments

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions/reports"
	"app/guards"
	"app/handlers/reports/reportdownloads"
	"app/models"
)

type query struct {
	Page int `json:"page"`
}

func Show(r *web.Request) *web.Response {
	q, err := r.Query[query]()
	if err != nil || q.Page < 0 {
		return web.Invalid("page", "Enter a valid page number.")
	}
	prop := guards.CurrentProperty(r)
	rows, err := reports.AgentPayments(r, prop)
	if err != nil {
		return web.Fail(err)
	}
	const pageSize = 50
	pages := max(1, (len(rows)+pageSize-1)/pageSize)
	page := min(max(1, q.Page), pages)
	start := (page - 1) * pageSize
	canRelease := guards.HasPermission(r, models.PermReservationsManage) && prop.Status == models.PropertyLive
	return inertia.Render("Reports/AgentPayments", inertia.Props{
		"rows": rows[start:min(start+pageSize, len(rows))], "total": reports.AgentPaymentTotals(rows),
		"baseUrl": "/p/" + prop.Code, "currency": prop.Currency, "page": page, "pages": pages,
		"canRelease": canRelease, "canViewBooking": guards.HasPermission(r, models.PermReservationsView),
	})
}

func CSV(r *web.Request) *web.Response { return download(r, "csv") }

func PDF(r *web.Request) *web.Response { return download(r, "pdf") }

func download(r *web.Request, format string) *web.Response {
	prop := guards.CurrentProperty(r)
	rows, err := reports.AgentPayments(r, prop)
	if err != nil {
		return web.Fail(err)
	}
	return reportdownloads.Send(r, prop, reportdownloads.Download{
		Key: reports.AgentPaymentsKey, Title: reports.AgentPaymentsTitle, Format: format,
		From: prop.BusinessDate, To: prop.BusinessDate, Sections: []reports.Section{reports.AgentPaymentsSection(prop, rows)},
	})
}
