package channelconnections

import (
	"errors"
	"fmt"

	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	appmiddleware "app/middleware"
	"app/models"
	"app/services"
)

type StoreConnection struct {
	OTACode         string  `json:"ota_code"`
	ExternalHotelID *string `json:"external_hotel_id"`
	AirbnbListingID *string `json:"airbnb_listing_id"`
}

func (f *StoreConnection) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.OTACode, rule.Required, rule.Max(32)),
		rule.Field(&f.ExternalHotelID, rule.Max(120)),
		rule.Field(&f.AirbnbListingID, rule.Max(120)),
	)
}

func Store(r *web.Request) *web.Response {
	prop := appmiddleware.CurrentProperty(r)
	form, err := r.Validate[StoreConnection]()
	if err != nil {
		return web.Fail(err)
	}
	conn, err := actions.ConnectChannel(r, prop, models.CurrentUser(r), actions.ConnectChannelInput{
		OTACode:         form.OTACode,
		ExternalHotelID: form.ExternalHotelID,
		AirbnbListingID: form.AirbnbListingID,
	})
	if err != nil {
		if errors.Is(err, services.ErrChannexNotConfigured) || errors.Is(err, actions.ErrChannelNotSynced) || errors.Is(err, actions.ErrChannelOTAInvalid) {
			return web.Invalid("ota_code", err.Error())
		}
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", fmt.Sprintf("%s connected. Map unit types and rates before activating.", conn.OTAName))
	return web.Redirect(fmt.Sprintf("/p/%s/settings/channels", prop.Code))
}
