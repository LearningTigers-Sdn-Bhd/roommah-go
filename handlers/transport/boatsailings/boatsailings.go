package boatsailings

import (
	"go.laravel.com/web"

	"app/actions/transport"
	"app/guards"
	"app/handlers/transport/transporthttp"
	"app/models"
)

func Store(r *web.Request) *web.Response  { return save(r, true) }
func Update(r *web.Request) *web.Response { return save(r, false) }

func save(r *web.Request, extra bool) *web.Response {
	input, err := r.Bind[transport.SailingInput]()
	if err != nil {
		return web.Fail(err)
	}
	prop, actor := guards.CurrentProperty(r), models.CurrentUser(r)
	var run models.TransportRun
	if extra {
		run, err = transport.AddSailing(r, prop, actor, input)
	} else {
		run, err = transport.SaveSailing(r, prop, actor, input)
	}
	return transporthttp.BoardRedirect(r, models.TransportBoat, run.Date, err)
}

func Destroy(r *web.Request) *web.Response {
	id, err := r.PathInt("run")
	if err != nil {
		return web.Fail(err)
	}
	day, err := transporthttp.BoardDate(r)
	if err != nil {
		return transporthttp.Fail(err)
	}
	err = transport.RemoveSailing(r, guards.CurrentProperty(r), models.CurrentUser(r), id)
	return transporthttp.BoardRedirect(r, models.TransportBoat, day, err)
}
