package boatcancellations

import (
	"go.laravel.com/date"
	"go.laravel.com/web"

	"app/actions/transport"
	"app/guards"
	"app/handlers/transport/transporthttp"
	"app/models"
)

func Update(r *web.Request) *web.Response {
	id, err := r.PathInt("departure")
	if err != nil {
		return web.Fail(err)
	}
	input, err := r.Bind[struct {
		Date      date.Date `json:"date"`
		Cancelled *bool     `json:"cancelled"`
	}]()
	if err != nil {
		return web.Fail(err)
	}
	if input.Cancelled == nil {
		return web.Invalid("cancelled", "Choose whether to cancel this departure.")
	}
	err = transport.CancelDepartureDate(r, guards.CurrentProperty(r), models.CurrentUser(r), id, input.Date, *input.Cancelled)
	return transporthttp.BoardRedirect(r, models.TransportBoat, input.Date, err)
}
