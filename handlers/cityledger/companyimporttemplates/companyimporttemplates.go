package companyimporttemplates

import (
	"io"
	"net/http"
	"strings"

	"go.laravel.com/web"

	"app/integrations/staffsheet"
)

type templateQuery struct {
	Mode string `json:"mode"`
}

var simpleHeaders = []string{
	"name", "type", "market", "email", "phone", "credit_limit", "terms_days", "direct_billing", "portal_email", "portal_cancel_cutoff_days",
}

var detailedHeaders = []string{
	"name", "type", "market", "email", "phone", "credit_limit", "terms_days", "direct_billing", "portal_email", "portal_cancel_cutoff_days",
	"brn", "tin", "sst", "address_line1", "address_line2", "city", "postcode", "state", "country",
}

func Show(r *web.Request) *web.Response {
	q, _ := r.Query[templateQuery]()
	mode := "simple"
	headers := simpleHeaders
	if strings.ToLower(strings.TrimSpace(q.Mode)) == "detailed" {
		mode = "detailed"
		headers = detailedHeaders
	}
	switch strings.ToLower(r.PathValue("format")) {
	case "csv":
		return web.StreamDownload("companies-"+mode+".csv", func(w io.Writer) error {
			_, err := io.WriteString(w, strings.Join(headers, ",")+"\n")
			return err
		}).WithHeader("Content-Type", "text/csv; charset=utf-8")
	case "xlsx":
		data, err := staffsheet.Write([][]string{headers})
		if err != nil {
			return web.Fail(err)
		}
		return web.StreamDownload("companies-"+mode+".xlsx", func(w io.Writer) error {
			_, err := w.Write(data)
			return err
		}).WithHeader("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	default:
		return web.Abort(http.StatusNotFound)
	}
}
