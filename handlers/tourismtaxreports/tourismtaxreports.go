package tourismtaxreports

import (
	"errors"

	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	appmiddleware "app/middleware"
	"app/models"
)

type TourismTaxQuery struct {
	From string `json:"from"`
	To   string `json:"to"`
}

func Index(r *web.Request) *web.Response {
	prop := appmiddleware.CurrentProperty(r)
	q, _ := r.Query[TourismTaxQuery]()

	monthFirst := date.Date{Year: prop.BusinessDate.Year, Month: prop.BusinessDate.Month, Day: 1}
	from, to, err := actions.ParseReportDateRange(q.From, q.To, monthFirst, prop.BusinessDate, 366)
	if err != nil {
		if errors.Is(err, actions.ErrReportDateInvalid) || errors.Is(err, actions.ErrReportDateOrder) || errors.Is(err, actions.ErrReportRangeTooBig) {
			return web.Invalid("from", err.Error())
		}
		return web.Fail(err)
	}

	decrypt := appmiddleware.HasPermission(r, models.PermReportsViewDocuments)
	report, err := actions.BuildTourismTaxReport(r, prop, from, to, decrypt)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Reports/TourismTax", inertia.Props{
		"report":  report,
		"baseUrl": "/p/" + prop.Code + "/reports",
	})
}
