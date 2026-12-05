package tourismtaxreports

import (
	"errors"

	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions/reports"
	"app/guards"
	"app/models"
)

type TourismTaxQuery struct {
	From string `json:"from"`
	To   string `json:"to"`
}

func Index(r *web.Request) *web.Response {
	prop := guards.CurrentProperty(r)
	q, _ := r.Query[TourismTaxQuery]()

	monthFirst := date.Date{Year: prop.BusinessDate.Year, Month: prop.BusinessDate.Month, Day: 1}
	from, to, err := reports.ParseReportDateRange(q.From, q.To, monthFirst, prop.BusinessDate, 366)
	if err != nil {
		if errors.Is(err, reports.ErrReportDateInvalid) || errors.Is(err, reports.ErrReportDateOrder) || errors.Is(err, reports.ErrReportRangeTooBig) {
			return web.Invalid("from", err.Error())
		}
		return web.Fail(err)
	}

	decrypt := guards.HasPermission(r, models.PermReportsViewDocuments)
	report, err := reports.BuildTourismTaxReport(r, prop, from, to, decrypt)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Reports/TourismTax", inertia.Props{
		"report":  report,
		"baseUrl": "/p/" + prop.Code + "/reports",
	})
}
