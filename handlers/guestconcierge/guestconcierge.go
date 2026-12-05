package guestconcierge

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	appmiddleware "app/middleware"
)

func Show(r *web.Request) *web.Response {
	gs := appmiddleware.CurrentGuestStay(r)
	view, err := actions.BuildGuestConciergeView(r, &gs.Property, gs.Stay, gs.ExpiresAt)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Guest/Concierge", inertia.Props{
		"concierge": view,
	})
}
