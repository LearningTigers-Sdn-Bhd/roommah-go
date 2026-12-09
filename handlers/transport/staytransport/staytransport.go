package staytransport

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions/transport"
	"app/guards"
	"app/handlers/transport/transporthttp"
	"app/models"
)

func Index(r *web.Request) *web.Response {
	id, err := r.PathInt("stay")
	if err != nil {
		return web.Fail(err)
	}
	prop := guards.CurrentProperty(r)
	stay, err := transport.FindStay(r, prop.ID, id)
	if err != nil {
		return transporthttp.Fail(err)
	}
	slots, err := transport.StayTransport(r, prop, stay, guards.HasPermission(r, models.PermReservationsManage))
	if err != nil {
		return web.Fail(err)
	}
	modes, err := transport.Modes(r, prop)
	if err != nil {
		return web.Fail(err)
	}
	routes, err := transport.Routes(r, prop.ID, modes)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Stays/Transport", inertia.Props{
		"reference": stay.Reference, "stayUrl": transporthttp.StayURL(r, id), "slots": slots, "routes": routes,
	})
}

func Update(r *web.Request) *web.Response {
	id, mode, direction, err := legPath(r)
	if err != nil {
		return transporthttp.Fail(err)
	}
	input, err := r.Bind[transport.LegInput]()
	if err != nil {
		return web.Fail(err)
	}
	result, err := transport.SetLeg(r, guards.CurrentProperty(r), models.CurrentUser(r), id, mode, direction, input)
	if err == nil {
		transporthttp.ChargeWarning(r, result.PostedKept)
	}
	return transporthttp.Saved(r, transporthttp.StayURL(r, id)+"/transport", err)
}

func Destroy(r *web.Request) *web.Response {
	id, mode, direction, err := legPath(r)
	if err != nil {
		return transporthttp.Fail(err)
	}
	err = transport.ClearLeg(r, guards.CurrentProperty(r), models.CurrentUser(r), id, mode, direction)
	return transporthttp.Saved(r, transporthttp.StayURL(r, id)+"/transport", err)
}

func legPath(r *web.Request) (int64, models.TransportMode, models.TransportDirection, error) {
	id, err := r.PathInt("stay")
	mode, direction := models.TransportMode(r.PathValue("mode")), models.TransportDirection(r.PathValue("direction"))
	if err != nil {
		return id, mode, direction, err
	}
	on, err := transport.ModeOn(r, guards.CurrentProperty(r), mode)
	if err == nil && (!on || !direction.Valid()) {
		err = transport.ErrNotFound
	}
	return id, mode, direction, err
}
