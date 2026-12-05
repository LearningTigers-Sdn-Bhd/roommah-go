package bookingclients

import (
	"errors"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/booking"
	"app/guards"
	"app/models"
)

type ClientForm struct {
	Origins string `json:"origins"`
}

func (f *ClientForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Origins, rule.Max(2048)))
}

func Edit(r *web.Request) *web.Response {
	prop := guards.CurrentProperty(r)
	settings, err := booking.LoadBookingWebsite(r, prop.ID)
	if err != nil {
		return web.Fail(err)
	}
	var client *models.BookingClient
	var origins []string
	if settings.Mode == models.BookingAPIOnly {
		row, err := booking.LoadBookingClient(r, prop.ID)
		if err == nil {
			client = &row
			origins, err = booking.BookingClientOrigins(r, row.ID)
			if err != nil {
				return web.Fail(err)
			}
		} else if !db.IsNotFound(err) {
			return web.Fail(err)
		}
	}
	return inertia.Render("Settings/BookingClient", inertia.Props{
		"base":    "/p/" + prop.Code + "/settings/booking-website",
		"enabled": settings.Mode == models.BookingAPIOnly, "client": client, "origins": origins,
	}).WithHeader("Cache-Control", "no-store")
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[ClientForm]()
	if err != nil {
		return web.Fail(err)
	}
	prop := guards.CurrentProperty(r)
	token, err := booking.CreateBookingClient(r, prop, models.CurrentUser(r), form.Origins)
	if errors.Is(err, booking.ErrBookingClientMode) || errors.Is(err, booking.ErrBookingClientOrigin) {
		return web.Invalid("origins", err.Error())
	}
	if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "bookingToken", token)
	return web.Redirect("/p/"+prop.Code+"/settings/booking-website").WithHeader("Cache-Control", "no-store")
}

func Destroy(r *web.Request) *web.Response {
	prop := guards.CurrentProperty(r)
	if err := booking.RevokeBookingClient(r, prop, models.CurrentUser(r)); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Booking API token revoked.")
	return web.Back()
}
