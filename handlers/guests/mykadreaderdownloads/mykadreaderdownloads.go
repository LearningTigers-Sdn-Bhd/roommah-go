package mykadreaderdownloads

import (
	"fmt"
	"net/http"

	"go.laravel.com/web"

	"app/services"
)

func Show(r *web.Request) *web.Response {
	svc := services.From(r)
	ver := svc.MyKadReaderVersion
	var filename string
	switch r.PathValue("platform") {
	case "windows":
		filename = fmt.Sprintf("roommah-mykad-reader-setup-v%s.exe", ver)
	case "mac":
		filename = fmt.Sprintf("roommah-mykad-reader-v%s.pkg", ver)
	default:
		return web.Abort(http.StatusNotFound)
	}
	return web.Redirect(fmt.Sprintf("%s/v%s/%s", svc.MyKadReaderReleaseBaseURL, ver, filename))
}
