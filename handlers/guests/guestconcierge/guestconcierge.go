package guestconcierge

import (
	"go.laravel.com/inertia"
	"go.laravel.com/urls"
	"go.laravel.com/web"

	"app/actions/aiassistant"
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
	on, err := aiassistant.IsOn(r, &gs.Property, models.AIScopeConcierge)
	if err != nil {
		return web.Fail(err)
	}
	if on {
		props["chatUrl"], err = urls.TemporarySignedRouteUntil(r, "guest.concierge.messages.show", gs.ExpiresAt,
			"code", gs.Property.Code, "stay", gs.Stay.ID)
		if err != nil {
			return web.Fail(err)
		}
	}
	if gs.Stay.Status == models.StayCheckedIn || gs.Stay.Status == models.StayCheckedOut {
		props["requestTypes"] = models.GuestRequestTypeOptions(gs.Stay.Status == models.StayCheckedOut)
		requestURL, err := urls.TemporarySignedRouteUntil(r, "guest.concierge.store", gs.ExpiresAt, "code", gs.Property.Code, "stay", gs.Stay.ID)
		if err != nil {
			return web.Fail(err)
		}
		props["requestUrl"] = requestURL
	}
	if err := addStayActions(r, props, view); err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Guest/Concierge", props).WithHeader("Cache-Control", "no-store").WithHeader("Referrer-Policy", "no-referrer")
}
