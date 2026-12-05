package bookingmanage

import (
	"errors"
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
	"app/models"
)

func Show(r *web.Request) *web.Response {
	prop, hold, stay, err := Load(r)
	if db.IsNotFound(err) {
		return web.Abort(http.StatusNotFound)
	}
	if err != nil {
		return web.Fail(err)
	}
	cancellation, err := booking.PreviewBookingCancellation(r, &prop, hold, stay)
	var reason, cancelURL string
	if errors.Is(err, booking.ErrBookingContactProperty) || errors.Is(err, booking.ErrBookingAlreadyCancelled) {
		reason = err.Error()
	} else if err != nil {
		return web.Fail(err)
	} else {
		expires, _ := strconv.ParseInt(r.URL.Query().Get("expires"), 10, 64)
		cancelURL, err = urls.TemporarySignedRouteUntil(r, "booking.cancellation", time.Unix(expires, 0), "code", prop.Code, "hold", hold.ID)
		if err != nil {
			return web.Fail(err)
		}
	}
	units, err := booking.SummarizeDirectBookingUnits(r, hold)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Booking/Manage", inertia.Props{
		"units":    units,
		"property": prop.Name, "currency": prop.Currency, "reference": stay.Reference, "arrive": stay.ArrivalDate,
		"depart": stay.DepartureDate, "status": stay.Status.Label(), "cancellation": cancellation,
		"cancelURL": cancelURL, "reason": reason,
	}).WithHeader("Cache-Control", "no-store").WithHeader("Referrer-Policy", "no-referrer").WithHeader("X-Robots-Tag", "noindex")
}

func Load(r *web.Request) (models.Property, models.BookingHold, models.Stay, error) {
	id, _ := strconv.ParseInt(r.PathValue("hold"), 10, 64)
	prop, err := model.Query[models.Property]().WhereEq("code", strings.ToUpper(r.PathValue("code"))).First(r)
	if err != nil {
		return prop, models.BookingHold{}, models.Stay{}, err
	}
	hold, err := model.Query[models.BookingHold]().WhereEq("property_id", prop.ID).
		WhereEq("id", id).WhereEq("status", models.BookingConfirmed).WhereNotNull("stay_id").First(r)
	if err != nil {
		return prop, hold, models.Stay{}, err
	}
	stay, err := model.Query[models.Stay]().WhereEq("property_id", prop.ID).WhereEq("id", *hold.StayID).First(r)
	return prop, hold, stay, err
}
