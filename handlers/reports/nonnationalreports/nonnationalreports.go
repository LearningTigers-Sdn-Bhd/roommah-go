package nonnationalreports

import (
	"errors"

	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions/reports"
	"app/guards"
)

type NonNationalQuery struct {
	From string `json:"from"`
	To   string `json:"to"`
}

func Index(r *web.Request) *web.Response {
	prop := guards.CurrentProperty(r)
	q, _ := r.Query[NonNationalQuery]()

	monthFirst := date.Date{Year: prop.BusinessDate.Year, Month: prop.BusinessDate.Month, Day: 1}
	from, to, err := reports.ParseReportDateRange(q.From, q.To, monthFirst, prop.BusinessDate, 31)
	if err != nil {
		if errors.Is(err, reports.ErrReportDateInvalid) || errors.Is(err, reports.ErrReportDateOrder) || errors.Is(err, reports.ErrReportRangeTooBig) {
			return web.Invalid("from", err.Error())
		}
		return web.Fail(err)
	}

	// On-screen views always mask document numbers; full numbers only come in the logged export.
	decrypt := false
	report, err := reports.BuildNonNationalGuestsReport(r, prop, from, to, decrypt)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Reports/NonNationalGuests", inertia.Props{
		"report":  report,
		"baseUrl": "/p/" + prop.Code + "/reports",
	})
}
