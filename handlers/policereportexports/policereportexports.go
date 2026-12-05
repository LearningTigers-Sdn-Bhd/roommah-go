package policereportexports

import (
	"errors"
	"fmt"
	"io"

	"go.laravel.com/web"

	"app/actions"
	appmiddleware "app/middleware"
	"app/models"
)

type ExportForm struct {
	From    string `json:"from"`
	To      string `json:"to"`
	Foreign string `json:"foreign"`
}

func Store(r *web.Request) *web.Response {
	prop := appmiddleware.CurrentProperty(r)
	form, _ := r.Bind[ExportForm]()

	from, to, err := actions.ParseReportDateRange(form.From, form.To, prop.BusinessDate, prop.BusinessDate, 31)
	if err != nil {
		if errors.Is(err, actions.ErrReportDateInvalid) || errors.Is(err, actions.ErrReportDateOrder) || errors.Is(err, actions.ErrReportRangeTooBig) {
			return web.Invalid("from", err.Error())
		}
		return web.Fail(err)
	}

	foreignOnly := form.Foreign == "1" || form.Foreign == "true"
	decrypt := appmiddleware.HasPermission(r, models.PermReportsViewDocuments)
	report, err := actions.BuildPoliceReport(r, prop, from, to, foreignOnly, decrypt)
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.LogReportExport(r, prop, models.CurrentUser(r), "police", from, to, len(report.Rows), decrypt, map[string]any{
		"foreign_only": foreignOnly,
	}); err != nil {
		return web.Fail(err)
	}

	headers, rows := actions.PoliceReportCSVRows(report)
	filename := fmt.Sprintf("police-register-%s-%s-to-%s.csv", prop.Code, from.String(), to.String())
	return web.StreamDownload(filename, func(w io.Writer) error {
		return actions.StreamSanitizedCSV(w, headers, rows)
	}).WithHeader("Content-Type", "text/csv; charset=utf-8")
}
