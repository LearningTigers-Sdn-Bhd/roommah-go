package propertypayouts

import (
	"io"
	"net/http"
	"strconv"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions/commissions"
	"app/guards"
	"app/models"
)

func Index(r *web.Request) *web.Response {
	p := guards.CurrentProperty(r)
	if denied := Visible(r, p.ID); denied != nil {
		return denied
	}
	f := filter(r, p.Code)
	if !f.Valid() {
		return web.Invalid("from", "Enter a valid date range.")
	}
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	page = max(1, min(100000, page))
	rows, err := commissions.BookingRows(r, f, 51, (page-1)*50)
	if err != nil {
		return web.Fail(err)
	}
	summary, err := commissions.Summary(r, p.ID)
	if err != nil {
		return web.Fail(err)
	}
	bank, err := commissions.PayoutAccount(r, p.ID)
	if err != nil && !db.IsNotFound(err) {
		return web.Fail(err)
	}
	return inertia.Render("Commissions/Index", inertia.Props{"rows": rows[:min(50, len(rows))],
		"filter": f, "page": page, "hasNext": len(rows) > 50, "summary": summary, "bank": bank,
		"base": "/p/" + p.Code + "/finance/payouts", "admin": false, "currency": p.Currency,
		"canChangeBank": guards.HasPermission(r, models.PermSettingsManage),
	})
}

func filter(r *web.Request, code string) commissions.BookingFilter {
	q := r.URL.Query()
	return commissions.BookingFilter{Property: code, From: q.Get("from"), To: q.Get("to"), Service: q.Get("service")}
}

func Visible(r *web.Request, propertyID int64) *web.Response {
	shown, err := commissions.PayoutsVisible(r, propertyID)
	if err != nil {
		return web.Fail(err)
	}
	if !shown {
		return web.Abort(http.StatusNotFound)
	}
	return nil
}

func Export(r *web.Request) *web.Response {
	p := guards.CurrentProperty(r)
	if denied := Visible(r, p.ID); denied != nil {
		return denied
	}
	f := filter(r, p.Code)
	if !f.Valid() {
		return web.Invalid("from", "Enter a valid date range.")
	}
	return web.StreamDownload("payouts.csv", func(w io.Writer) error {
		return commissions.ExportBookingRows(r, f, false, w)
	})
}
