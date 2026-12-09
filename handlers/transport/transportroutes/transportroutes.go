package transportroutes

import (
	"fmt"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions/transport"
	"app/guards"
	"app/handlers/transport/transporthttp"
	"app/models"
)

func Store(r *web.Request) *web.Response { return save(r, 0) }

func Update(r *web.Request) *web.Response {
	id, err := r.PathInt("route")
	if err != nil {
		return web.Fail(err)
	}
	return save(r, id)
}

func save(r *web.Request, id int64) *web.Response {
	input, err := r.Bind[transport.RouteInput]()
	if err != nil {
		return web.Fail(err)
	}
	route, err := transport.SaveRoute(r, guards.CurrentProperty(r), models.CurrentUser(r), id, input)
	return transporthttp.Saved(r, fmt.Sprintf("%s/%d", transporthttp.SettingsURL(r, "routes"), route.ID), err)
}

func Show(r *web.Request) *web.Response {
	id, err := r.PathInt("route")
	if err != nil {
		return web.Fail(err)
	}
	prop := guards.CurrentProperty(r)
	route, err := transport.FindRoute(r, prop, id)
	if err != nil {
		return transporthttp.Fail(err)
	}
	fares, err := transport.Fares(r, prop.ID)
	if err != nil {
		return web.Fail(err)
	}
	vehicles, err := transport.Vehicles(r, prop.ID, []models.TransportMode{route.Mode})
	if err != nil {
		return web.Fail(err)
	}
	props := inertia.Props{"route": route, "fares": fares, "vehicles": vehicles,
		"base": transporthttp.SettingsURL(r, "routes"), "directions": transporthttp.Directions(route.Mode),
		"modes": transporthttp.ModeOptions([]models.TransportMode{route.Mode})}
	if route.Mode == models.TransportBoat {
		departures, err := transport.Departures(r, prop.ID, id)
		if err != nil {
			return web.Fail(err)
		}
		crew, err := transport.Crew(r, prop.ID)
		if err != nil {
			return web.Fail(err)
		}
		props["departures"], props["crew"] = departures, crew
	}
	return inertia.Render("Settings/TransportRoute", props)
}

func Destroy(r *web.Request) *web.Response {
	id, err := r.PathInt("route")
	if err != nil {
		return web.Fail(err)
	}
	err = transport.ArchiveRoute(r, guards.CurrentProperty(r), models.CurrentUser(r), id)
	return transporthttp.Saved(r, transporthttp.SettingsURL(r, "routes"), err)
}
