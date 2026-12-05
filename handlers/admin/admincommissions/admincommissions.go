package admincommissions

import (
	"io"
	"strconv"
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions/commissions"
)

func Index(r *web.Request) *web.Response {
	f := filter(r)
	if !f.Valid() {
		return web.Invalid("from", "Enter a valid date range.")
	}
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	page = max(1, min(100000, page))
	rows, err := commissions.BookingRows(r, f, 51, (page-1)*50)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Commissions/Index", inertia.Props{
		"rows": rows[:min(50, len(rows))], "filter": f, "page": page, "hasNext": len(rows) > 50,
		"base": "/admin/commissions", "admin": true,
	})
}

func filter(r *web.Request) commissions.BookingFilter {
	q := r.URL.Query()
	return commissions.BookingFilter{Property: strings.ToUpper(q.Get("property")), From: q.Get("from"), To: q.Get("to"), Service: q.Get("service")}
}

func Export(r *web.Request) *web.Response {
	f := filter(r)
	if !f.Valid() {
		return web.Invalid("from", "Enter a valid date range.")
	}
	return web.StreamDownload("commissions.csv", func(w io.Writer) error {
		return commissions.ExportBookingRows(r, f, true, w)
	})
}
