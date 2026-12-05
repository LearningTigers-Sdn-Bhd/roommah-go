package policereports

import (
	"errors"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions/reports"
	"app/guards"
)

type PoliceQuery struct {
	From    string `json:"from"`
	To      string `json:"to"`
	Foreign string `json:"foreign"`
}

func Index(r *web.Request) *web.Response {
	prop := guards.CurrentProperty(r)
	q, _ := r.Query[PoliceQuery]()

	from, to, err := reports.ParseReportDateRange(q.From, q.To, prop.BusinessDate, prop.BusinessDate, 31)
	if err != nil {
		if errors.Is(err, reports.ErrReportDateInvalid) || errors.Is(err, reports.ErrReportDateOrder) || errors.Is(err, reports.ErrReportRangeTooBig) {
			return web.Invalid("from", err.Error())
		}
		return web.Fail(err)
	}

	foreignOnly := q.Foreign == "1" || q.Foreign == "true"
	// On-screen views always mask document numbers; full numbers only come in the logged export.
	decrypt := false
	report, err := reports.BuildPoliceReport(r, prop, from, to, foreignOnly, decrypt)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Reports/Police", inertia.Props{
		"report":  report,
		"baseUrl": "/p/" + prop.Code + "/reports",
	})
}
