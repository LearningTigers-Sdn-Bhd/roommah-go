package tourismtaxreportexports

import (
	"errors"

	"go.laravel.com/date"
	"go.laravel.com/web"

	"app/actions/reports"
	"app/guards"
	"app/handlers/reports/reportdownloads"
	"app/models"
)

type ExportForm struct {
	Format string `json:"format"`
	From   string `json:"from"`
	To     string `json:"to"`
}

func Store(r *web.Request) *web.Response {
	prop := guards.CurrentProperty(r)
	form, _ := r.Bind[ExportForm]()

	monthFirst := date.Date{Year: prop.BusinessDate.Year, Month: prop.BusinessDate.Month, Day: 1}
	from, to, err := reports.ParseReportDateRange(form.From, form.To, monthFirst, prop.BusinessDate, 366)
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

	headers, rows := reports.TourismTaxCSVRows(report)
	return reportdownloads.Send(r, prop, reportdownloads.Download{
		Key: "tourism_tax", FileKey: "tourism-tax", Title: "Tourism tax", From: from, To: to,
		Format: form.Format, Sections: []reports.Section{reportdownloads.Section(headers, rows)},
		Decrypted: decrypt,
	})
}
