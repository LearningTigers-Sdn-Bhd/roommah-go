package guestconcierge

import (
	"errors"

	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/guestrequests"
	"app/guards"
	"app/models"
)

type requestForm struct {
	Type    models.GuestRequestType `json:"type"`
	Details string                  `json:"details"`
}

func (f *requestForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Details, rule.Required, rule.Max(1000)))
}

func Store(r *web.Request) *web.Response {
	f, err := r.Validate[requestForm]()
	if err != nil {
		return web.Fail(err)
	}
	if f.Type == models.GuestRequestCheckOut || f.Type == models.GuestRequestRefund {
		return web.Invalid("details", guestrequests.ErrType.Error())
	}
	gs := guards.CurrentGuestStay(r)
	_, err = guestrequests.Open(r, &gs.Property, nil, guestrequests.Intake{
		StayID: new(gs.Stay.ID), Type: f.Type, Details: f.Details,
	})
	if err != nil {
		if errors.Is(err, guestrequests.ErrDetails) || errors.Is(err, guestrequests.ErrType) || errors.Is(err, guestrequests.ErrStayStatus) {
			return web.Invalid("details", err.Error())
		}
		return web.Fail(err)
	}
	inertia.Flash(r, "guestRequestSent", "Request sent to your host.")
	return web.Redirect(r.URL.RequestURI())
}
