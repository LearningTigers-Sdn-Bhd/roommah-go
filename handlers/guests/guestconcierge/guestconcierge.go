package guestconcierge

import (
	"go.laravel.com/inertia"
	"go.laravel.com/urls"
	"go.laravel.com/web"

	"app/actions/guestapp"
	"app/guards"
	"app/models"
)

func Show(r *web.Request) *web.Response {
	gs := guards.CurrentGuestStay(r)
	view, err := guestapp.BuildGuestConciergeView(r, &gs.Property, gs.Stay, gs.ExpiresAt)
	if err != nil {
		return web.Fail(err)
	}
	props := inertia.Props{"concierge": view}
	if gs.Stay.Status == models.StayCheckedIn || gs.Stay.Status == models.StayCheckedOut {
		props["requestTypes"] = models.GuestRequestTypeOptions(gs.Stay.Status == models.StayCheckedOut)
		requestURL, err := urls.TemporarySignedRouteUntil(r, "guest.concierge.store", gs.ExpiresAt, "code", gs.Property.Code, "stay", gs.Stay.ID)
		if err != nil {
			return web.Fail(err)
		}
		props["requestUrl"] = requestURL
	}
	return inertia.Render("Guest/Concierge", props)
}
