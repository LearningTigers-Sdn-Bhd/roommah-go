package boatmoves

import (
	"go.laravel.com/web"

	"app/actions/transport"
	"app/guards"
	"app/handlers/transport/transporthttp"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	input, err := r.Bind[transport.MoveInput]()
	if err != nil {
		return web.Fail(err)
	}
	kept, err := transport.MoveBoatTrips(r, guards.CurrentProperty(r), models.CurrentUser(r), input)
	if err == nil {
		transporthttp.ChargeWarning(r, kept)
	}
	return transporthttp.BoardRedirect(r, models.TransportBoat, input.Date, err)
}
