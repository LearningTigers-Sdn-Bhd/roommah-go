package bookingreturns

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/urls"
	"go.laravel.com/web"

	"app/actions/booking"
	"app/actions/ledger"
	"app/models"
	"app/services"
)

type Return struct {
	OrderID   string `json:"razorpay_order_id"`
	PaymentID string `json:"razorpay_payment_id"`
	Signature string `json:"razorpay_signature"`
}

func Store(r *web.Request) *web.Response {
	prop, hold, err := load(r)
	if db.IsNotFound(err) {
		return web.Abort(http.StatusNotFound)
	}
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Bind[Return]()
	if err != nil {
		return web.Fail(err)
	}
	gp, err := model.Query[models.GatewayPayment]().WhereEq("property_id", prop.ID).
		WhereEq("booking_hold_id", hold.ID).WhereEq("order_id", form.OrderID).First(r)
	if db.IsNotFound(err) {
		return web.Abort(http.StatusNotFound)
	}
	if err != nil {
		return web.Fail(err)
	}
	svc := services.From(r)
	secret := svc.CurlecTestKeySecret
	if gp.Mode == string(models.GatewayLive) {
		secret = svc.CurlecLiveKeySecret
	}
	if form.PaymentID == "" || !ledger.VerifyCurlecSignature([]byte(gp.OrderID+"|"+form.PaymentID), form.Signature, secret) {
		return web.Abort(http.StatusBadRequest)
	}
	link, err := urls.TemporarySignedRoute(r, "booking.payment.return", 24*time.Hour, "code", prop.Code, "hold", hold.ID)
	if err != nil {
		return web.Fail(err)
	}
	return web.Redirect(link).WithStatus(http.StatusSeeOther).WithHeader("Referrer-Policy", "no-referrer")
}

func Show(r *web.Request) *web.Response {
	prop, hold, err := load(r)
	if db.IsNotFound(err) {
		return web.Abort(http.StatusNotFound)
	}
	if err != nil {
		return web.Fail(err)
	}
	props := inertia.Props{"property": prop.Name, "expired": booking.ReadBookingHold(r, hold).Status == models.BookingExpired}
	if hold.Status == models.BookingConfirmed && hold.ConciergeQuoteID != nil {
		props["message"] = booking.ErrConciergeQuoteBooked.Error()
	} else if hold.Status == models.BookingConfirmed {
		link, err := booking.BookingManageURL(r, &prop, hold.ID)
		if err != nil {
			return web.Fail(err)
		}
		return web.Redirect(link).WithHeader("Referrer-Policy", "no-referrer")
	}
	return inertia.Render("Booking/PaymentReturn", props).
		WithHeader("Cache-Control", "no-store").WithHeader("Referrer-Policy", "no-referrer").WithHeader("X-Robots-Tag", "noindex")
}

func load(r *web.Request) (models.Property, models.BookingHold, error) {
	id, _ := strconv.ParseInt(r.PathValue("hold"), 10, 64)
	prop, err := model.Query[models.Property]().WhereEq("code", strings.ToUpper(r.PathValue("code"))).First(r)
	if err != nil {
		return prop, models.BookingHold{}, err
	}
	hold, err := model.Query[models.BookingHold]().WhereEq("property_id", prop.ID).WhereEq("id", id).First(r)
	return prop, hold, err
}
