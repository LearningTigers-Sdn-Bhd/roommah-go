package groupviews

import (
	"fmt"
	"io"
	"net/http"
	"strconv"

	"go.laravel.com/web"

	"app/actions/group"
	"app/actions/reports"
	"app/handlers/reports/reportdownloads"
	"app/integrations/pdfdoc"
	"app/models"
)

type exportForm struct {
	Format string `json:"format"`
}

func Store(r *web.Request) *web.Response {
	form, err := r.Bind[exportForm]()
	if err != nil {
		return web.Invalid("format", "Choose CSV or PDF.")
	}
	page, err := loadPage(r, true)
	if err != nil {
		return pageError(err)
	}
	if page.Surface == "dashboard" || page.Surface == "timeline" {
		return web.Abort(http.StatusNotFound)
	}
	name := fmt.Sprintf("group-%d-%s", page.Scope.ID, page.Surface)
	res, err := download(page, name, form.Format)
	if err != nil {
		return web.Fail(err)
	}
	if res == nil {
		return web.Abort(http.StatusNotFound)
	}
	if err := logExport(r, page, form.Format); err != nil {
		return web.Fail(err)
	}
	return res.WithHeader("Cache-Control", "private, no-store")
}

func download(p pageData, name, format string) (*web.Response, error) {
	switch format {
	case "csv":
		return web.StreamDownload(name+".csv", func(w io.Writer) error { return reports.StreamReportCSV(w, p.Sections) }).
			WithHeader("Content-Type", "text/csv; charset=utf-8"), nil
	case "pdf":
		doc := pdfdoc.Document{Title: p.Title, Subtitle: p.Scope.Name + " | " + p.Query.From + " to " + p.Query.To, Landscape: true}
		for _, s := range p.Sections {
			table := pdfdoc.Table{Title: s.Title, Rows: s.Rows, Totals: s.Totals, Note: s.Note}
			for _, c := range s.Columns {
				table.Columns = append(table.Columns, pdfdoc.Column{Heading: c.Label, Numeric: c.Numeric})
			}
			doc.Tables = append(doc.Tables, table)
		}
		data, err := pdfdoc.Render(doc)
		if err != nil {
			return nil, err
		}
		return reportdownloads.PDF(name+".pdf", data), nil
	default:
		return nil, nil
	}
}

func logExport(r *web.Request, p pageData, format string) error {
	count := 0
	for _, s := range p.Sections {
		count += len(s.Rows)
	}
	for _, access := range p.Properties {
		prop := access.Property()
		extra := map[string]any{"group_id": p.Scope.ID, "format": format, "filter_from": p.Query.From, "filter_to": p.Query.To}
		if err := reports.LogReportExport(r, &prop, models.CurrentUser(r), "group."+p.Surface, prop.BusinessDate, prop.BusinessDate, count, false, extra); err != nil {
			return err
		}
	}
	return nil
}

func reservationTables(rows []group.Reservation) []reports.Section {
	out := []reports.Section{}
	for _, r := range rows {
		if len(out) == 0 || out[len(out)-1].Title != r.PropertyName {
			headers := []string{"Reservation", "Guest", "Arrival", "Departure", "Unit", "Guests", "Status", "Source", "Room total (" + r.Currency + ")", "Balance (" + r.Currency + ")"}
			out = append(out, reportdownloads.Section(headers, nil))
			out[len(out)-1].Title = r.PropertyName
		}
		s := &out[len(out)-1]
		s.Rows = append(s.Rows, []string{r.Reference, r.Guest, r.Arrival.String(), r.Departure.String(), r.Unit,
			strconv.Itoa(r.Guests), r.Status.Label(), r.Source, r.RoomTotal.Round(2).String(), r.Balance.Round(2).String()})
	}
	return out
}
