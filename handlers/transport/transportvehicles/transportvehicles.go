package transportvehicles

import (
	"go.laravel.com/web"

	"app/actions/transport"
	"app/guards"
	"app/handlers/transport/transporthttp"
	"app/models"
)

func Store(r *web.Request) *web.Response { return save(r, 0) }

func Update(r *web.Request) *web.Response {
	id, err := r.PathInt("vehicle")
	if err != nil {
		return web.Fail(err)
	}
	return save(r, id)
}

func save(r *web.Request, id int64) *web.Response {
	input, err := r.Bind[transport.VehicleInput]()
	if err != nil {
		return web.Fail(err)
	}
	prop, actor := guards.CurrentProperty(r), models.CurrentUser(r)
	_, err = transport.SaveVehicle(r, prop, actor, id, input)
	return transporthttp.Saved(r, transporthttp.SettingsURL(r, "vehicles"), err)
}

func Destroy(r *web.Request) *web.Response {
	id, err := r.PathInt("vehicle")
	if err != nil {
		return web.Fail(err)
	}
	err = transport.ArchiveVehicle(r, guards.CurrentProperty(r), models.CurrentUser(r), id)
	return transporthttp.Saved(r, transporthttp.SettingsURL(r, "vehicles"), err)
}
