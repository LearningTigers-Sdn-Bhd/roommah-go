package vanassignments

import (
	"go.laravel.com/web"

	"app/actions/transport"
	"app/guards"
	"app/handlers/transport/transporthttp"
	"app/models"
)

func Update(r *web.Request) *web.Response {
	day, err := transporthttp.BoardDate(r)
	if err != nil {
		return transporthttp.Fail(err)
	}
	input, err := r.Bind[transport.VanInput]()
	if err != nil {
		return web.Fail(err)
	}
	err = transport.PutOnVan(r, guards.CurrentProperty(r), models.CurrentUser(r), input)
	return transporthttp.BoardRedirect(r, models.TransportRoad, day, err)
}
