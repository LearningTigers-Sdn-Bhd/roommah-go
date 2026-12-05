package nonnationalreportexports

import (
	"errors"
	"fmt"
	"io"

	"go.laravel.com/date"
	"go.laravel.com/web"

	"app/actions/reports"
	"app/guards"
	"app/models"
)

type ExportForm struct {
	From string `json:"from"`
	To   string `json:"to"`
}

func Store(r *web.Request) *web.Response {
	prop := guards.CurrentProperty(r)
	form, _ := r.Bind[ExportForm]()

	monthFirst := date.Date{Year: prop.BusinessDate.Year, Month: prop.BusinessDate.Month, Day: 1}
	from, to, err := reports.ParseReportDateRange(form.From, form.To, monthFirst, prop.BusinessDate, 31)
	if err != nil {
		if errors.Is(err, reports.ErrReportDateInvalid) || errors.Is(err, reports.ErrReportDateOrder) || errors.Is(err, reports.ErrReportRangeTooBig) {
			return web.Invalid("from", err.Error())
		}
		return web.Fail(err)
	}

	decrypt := guards.HasPermission(r, models.PermReportsViewDocuments)
	report, err := reports.BuildNonNationalGuestsReport(r, prop, from, to, decrypt)
	if err != nil {
		return web.Fail(err)
	}

	if err := reports.LogReportExport(r, prop, models.CurrentUser(r), "non_national_guests", from, to, len(report.Rows), decrypt, nil); err != nil {
		return web.Fail(err)
	}

	headers, rows := reports.NonNationalCSVRows(report)
	filename := fmt.Sprintf("non-national-guests-%s-%s-to-%s.csv", prop.Code, from.String(), to.String())
	return web.StreamDownload(filename, func(w io.Writer) error {
		return reports.StreamSanitizedCSV(w, headers, rows)
	}).WithHeader("Content-Type", "text/csv; charset=utf-8")
}
