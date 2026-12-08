package araging

import (
	"net/http"
	"path"
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions/reports"
	"app/guards"
	"app/handlers/reports/reportdownloads"
)

type filters struct {
	AsAt string `json:"as_at"`
	Page int    `json:"page"`
}

func Index(r *web.Request) *web.Response {
	format := strings.TrimPrefix(path.Ext(r.URL.Path), ".")

	prop := guards.CurrentProperty(r)
	query, err := r.Query[filters]()
	if err != nil || query.Page < 0 {
		return web.Abort(http.StatusBadRequest)
	}
	day, err := reports.CityLedgerReportDate(query.AsAt, prop.BusinessDate, prop.BusinessDate)
	if err != nil {
		return web.Invalid("as_at", err.Error())
	}
	report, _ := reports.Find(reports.ArAgingKey)
	result, err := reports.Build(r, prop, report, reports.Filters{From: day, To: day})
	if err != nil {
		return web.Fail(err)
	}
	if format != "" {
		if format == "csv" {
			result.Sections[0].Note = ""
		}
		return reportdownloads.Send(r, prop, reportdownloads.Download{
			Key: report.Key, Title: report.Title, Format: format, From: day, To: day, Sections: result.Sections,
		})
	}
	page, pages := reports.PaginateSections(result.Sections, query.Page, 50)
	return inertia.Render("Finance/CityLedger/Aging", inertia.Props{
		"section": result.Sections[0], "asAt": day, "businessDate": prop.BusinessDate,
		"url": "/p/" + prop.Code + "/finance/city-ledger/aging", "page": page, "pages": pages,
	})
}
