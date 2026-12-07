package arrivalimporttemplates

import (
	"encoding/csv"
	"io"
	"net/http"

	"go.laravel.com/web"

	"app/integrations/arrivalfile"
	"app/integrations/staffsheet"
)

func Show(r *web.Request) *web.Response {
	switch r.PathValue("format") {
	case "csv":
		return web.StreamDownload("arrival-import.csv", func(w io.Writer) error {
			return csv.NewWriter(w).WriteAll([][]string{arrivalfile.Headers})
		}).WithHeader("Content-Type", "text/csv; charset=utf-8")
	case "xlsx":
		data, err := staffsheet.Write([][]string{arrivalfile.Headers})
		if err != nil {
			return web.Fail(err)
		}
		return web.StreamDownload("arrival-import.xlsx", func(w io.Writer) error {
			_, err := w.Write(data)
			return err
		}).WithHeader("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	default:
		return web.Abort(http.StatusNotFound)
	}
}
