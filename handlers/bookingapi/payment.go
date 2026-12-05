package bookingapi

import (
	"errors"
	"net/http"

	"go.laravel.com/web"

	"app/actions/booking"
	"app/actions/ledger"
)

type QuoteAcceptance struct {
	Version string `json:"quote_version"`
}

func Payment(r *web.Request) *web.Response {
	hold, err := findHold(r)
	if err != nil {
		return bookingError(err)
	}
	form, err := r.Bind[QuoteAcceptance]()
	if err != nil {
		return web.Fail(err)
	}
	s := scope(r)
	order, err := booking.StartBookingPayment(r, &s.Property, hold, form.Version)
	if errors.Is(err, ledger.ErrCurlecNotConfigured) {
		return apiError(http.StatusServiceUnavailable, "payment_unavailable", "Online payment is unavailable. Contact the property to book.")
	}
	if errors.Is(err, booking.ErrBookingNoPaymentDue) {
		return apiError(http.StatusConflict, "no_payment_due", err.Error())
	}
	if err != nil {
		return bookingError(err)
	}
	return web.JSON(order).WithHeader("Cache-Control", "no-store")
}

func Confirm(r *web.Request) *web.Response {
	hold, err := findHold(r)
	if err != nil {
		return bookingError(err)
	}
	form, err := r.Bind[QuoteAcceptance]()
	if err != nil {
		return web.Fail(err)
	}
	s := scope(r)
	hold, err = booking.ConfirmFreeBooking(r, &s.Property, hold, form.Version)
	if errors.Is(err, booking.ErrBookingPaymentRequired) {
		return apiError(http.StatusConflict, "payment_required", err.Error())
	}
	if err != nil {
		return bookingError(err)
	}
	return holdResponse(r, hold)
}
