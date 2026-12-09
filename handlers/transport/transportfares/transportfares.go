package transportfares

import (
	"go.laravel.com/web"

	"app/actions/transport"
	"app/guards"
	"app/handlers/transport/transporthttp"
	"app/models"
)

func Store(r *web.Request) *web.Response { return save(r, 0) }

func Update(r *web.Request) *web.Response {
	id, err := r.PathInt("fare")
	if err != nil {
		return web.Fail(err)
	}
	return save(r, id)
}

func save(r *web.Request, id int64) *web.Response {
	input, err := r.Bind[transport.FareInput]()
	if err != nil {
		return web.Fail(err)
	}
	prop, actor := guards.CurrentProperty(r), models.CurrentUser(r)
	if id == 0 {
		_, err = transport.CreateFare(r, prop, actor, input)
	} else {
		_, err = transport.UpdateFare(r, prop, actor, id, input)
	}
	return transporthttp.Saved(r, transporthttp.SettingsURL(r, "fares"), err)
}
