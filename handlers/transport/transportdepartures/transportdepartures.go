package transportdepartures

import (
	"fmt"

	"go.laravel.com/web"

	"app/actions/transport"
	"app/guards"
	"app/handlers/transport/transporthttp"
	"app/models"
)

func Store(r *web.Request) *web.Response { return save(r, 0) }

func Update(r *web.Request) *web.Response {
	id, err := r.PathInt("departure")
	if err != nil {
		return web.Fail(err)
	}
	return save(r, id)
}

func save(r *web.Request, id int64) *web.Response {
	route, err := r.PathInt("route")
	if err != nil {
		return web.Fail(err)
	}
	input, err := r.Bind[transport.DepartureInput]()
	if err != nil {
		return web.Fail(err)
	}
	_, err = transport.SaveDeparture(r, guards.CurrentProperty(r), models.CurrentUser(r), route, id, input)
	return reply(r, route, err)
}

func Destroy(r *web.Request) *web.Response {
	route, err := r.PathInt("route")
	if err != nil {
		return web.Fail(err)
	}
	id, err := r.PathInt("departure")
	if err != nil {
		return web.Fail(err)
	}
	return reply(r, route, transport.DeleteDeparture(r, guards.CurrentProperty(r), models.CurrentUser(r), route, id))
}

func reply(r *web.Request, route int64, err error) *web.Response {
	return transporthttp.Saved(r, fmt.Sprintf("%s/%d", transporthttp.SettingsURL(r, "routes"), route), err)
}
