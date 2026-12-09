package reportdownloads

import (
	"io"
	"net/http"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/web"

	"app/actions/core"
	"app/actions/reports"
	"app/integrations/pdfdoc"
	"app/models"
)

type Download struct {
	Key       string
	FileKey   string
	Title     string
	From      date.Date
	To        date.Date
	Sections  []reports.Section
	Header    []string
	Format    string
	Landscape *bool
	Decrypted bool
	Audit     map[string]any
}

func Send(r *web.Request, property *models.Property, d Download) *web.Response {
	format := d.Format
	if format == "" {
		format = "csv"
	}
	fileKey := d.FileKey
	if fileKey == "" {
		fileKey = d.Key
	}
	name := fileKey + "-" + property.Code + "-" + d.From.String() + "-to-" + d.To.String()
	var response *web.Response
	switch format {
	case "csv":
		response = web.StreamDownload(name+".csv", func(w io.Writer) error {
			return reports.StreamReportCSV(w, d.Sections)
		}).WithHeader("Content-Type", "text/csv; charset=utf-8")
	case "pdf":
		subtitle := property.Name + " | " + d.From.String()
		if d.From != d.To {
			subtitle += " to " + d.To.String()
		}
		doc := pdfdoc.Document{Title: d.Title, Subtitle: subtitle}
		header, err := core.PropertyPrintHeader(r, property)
		if err != nil {
			return web.Fail(err)
		}
		doc.Header, doc.Footer = append(header.Lines, d.Header...), core.DerefString(header.Footer)
		for _, section := range d.Sections {
			doc.Landscape = doc.Landscape || len(section.Columns) > 6
			doc.Tables = append(doc.Tables, pdfTable(section))
		}
		if d.Landscape != nil {
			doc.Landscape = *d.Landscape
		}
		data, err := pdfdoc.Render(doc)
		if err != nil {
			return web.Fail(err)
		}
		response = PDF(name+".pdf", data)
	default:
		return web.Abort(http.StatusNotFound)
	}
	extra := map[string]any{"format": format}
	for k, v := range d.Audit {
		extra[k] = v
	}
	count := 0
	if len(d.Sections) > 0 {
		count = len(d.Sections[0].Rows)
	}
	if err := reports.LogReportExport(r, property, models.CurrentUser(r), d.Key, d.From, d.To, count, d.Decrypted, extra); err != nil {
		return web.Fail(err)
	}
	return response.WithHeader("Cache-Control", "private, no-store")
}

func PDF(filename string, data []byte) *web.Response {
	return web.StreamDownload(strings.ReplaceAll(filename, "/", "-"), func(w io.Writer) error {
		_, err := w.Write(data)
		return err
	}).WithHeader("Content-Type", "application/pdf").WithHeader("Cache-Control", "private, no-store")
}

func pdfTable(s reports.Section) pdfdoc.Table {
	out := pdfdoc.Table{Title: s.Title, Rows: s.Rows, Totals: s.Totals, Note: s.Note}
	for _, c := range s.Columns {
		out.Columns = append(out.Columns, pdfdoc.Column{Heading: c.Label, Numeric: c.Numeric})
	}
	return out
}

func Section(headers []string, rows [][]string) reports.Section {
	s := reports.Section{Rows: rows}
	for _, h := range headers {
		s.Columns = append(s.Columns, reports.Column{Label: h})
	}
	return s
}
