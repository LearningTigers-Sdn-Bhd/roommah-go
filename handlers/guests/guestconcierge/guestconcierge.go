package guestconcierge

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions/guestapp"
	"app/guards"
)

func Show(r *web.Request) *web.Response {
	gs := guards.CurrentGuestStay(r)
	view, err := guestapp.BuildGuestConciergeView(r, &gs.Property, gs.Stay, gs.ExpiresAt)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Guest/Concierge", inertia.Props{
		"concierge": view,
	})
}
