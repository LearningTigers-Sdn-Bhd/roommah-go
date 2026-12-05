package bookingcancellations

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/numeric"
	"go.laravel.com/urls"
	"go.laravel.com/web"

	"app/actions/booking"
	"app/handlers/booking/bookingmanage"
)

type ExpectedRefund struct {
	Amount string `json:"expected_refund"`
}

func Store(r *web.Request) *web.Response {
	prop, hold, _, err := bookingmanage.Load(r)
	if db.IsNotFound(err) {
		return web.Abort(http.StatusNotFound)
	}
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Bind[ExpectedRefund]()
	if err != nil {
		return web.Fail(err)
	}
	amount, err := numeric.Parse(form.Amount)
	if err != nil || amount.Sign() < 0 || !amount.Equal(amount.Round(2)) {
		return web.Invalid("expected_refund", "Enter the refund amount shown on your booking.")
	}
	_, err = booking.CancelDirectBooking(r, &prop, hold, amount)
	var changed *booking.BookingRefundChanged
	switch {
	case errors.As(err, &changed):
		inertia.Flash(r, "status", changed.Error())
	case errors.Is(err, booking.ErrBookingRefundAttention):
		inertia.Flash(r, "status", booking.ErrBookingRefundAttention.Error())
	case errors.Is(err, booking.ErrBookingAlreadyCancelled), errors.Is(err, booking.ErrBookingContactProperty):
		inertia.Flash(r, "status", err.Error())
	case err != nil:
		return web.Fail(err)
	default:
		inertia.Flash(r, "status", "Your booking is cancelled.")
	}
	expires, _ := strconv.ParseInt(r.URL.Query().Get("expires"), 10, 64)
	link, err := urls.TemporarySignedRouteUntil(r, "booking.manage", time.Unix(expires, 0), "code", prop.Code, "hold", hold.ID)
	if err != nil {
		return web.Fail(err)
	}
	return web.Redirect(link).WithHeader("Referrer-Policy", "no-referrer")
}
