package staffimporttemplates

import (
	"io"

	"go.laravel.com/web"

	"app/integrations/staffsheet"
)

func Show(r *web.Request) *web.Response {
	switch r.PathValue("format") {
	case "csv":
		return web.StreamDownload("staff-import.csv", func(w io.Writer) error {
			_, err := io.WriteString(w, "name,email,role\n")
			return err
		}).WithHeader("Content-Type", "text/csv; charset=utf-8")
	case "xlsx":
		data, err := staffsheet.Write([][]string{{"name", "email", "role"}})
		if err != nil {
			return web.Fail(err)
		}
		return web.StreamDownload("staff-import.xlsx", func(w io.Writer) error {
			_, err := w.Write(data)
			return err
		}).WithHeader("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	default:
		return web.Abort(404)
	}
}
