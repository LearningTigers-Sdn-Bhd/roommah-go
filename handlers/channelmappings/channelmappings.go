package channelmappings

import (
	"errors"
	"fmt"
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	appmiddleware "app/middleware"
	"app/models"
	"app/services"
)

type MappingItem struct {
	RatePlanMappingID int64  `json:"rate_plan_mapping_id"`
	Occupancy         int    `json:"occupancy"`
	OTARoomCode       string `json:"ota_room_code"`
	OTARateCode       string `json:"ota_rate_code"`
	IsPrimary         bool   `json:"is_primary"`
}

type UpdateMappings struct {
	Mappings []MappingItem `json:"mappings"`
}

func Update(r *web.Request) *web.Response {
	prop := appmiddleware.CurrentProperty(r)
	connID, err := r.PathInt("connection")
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	form, err := r.Bind[UpdateMappings]()
	if err != nil {
		return web.Fail(err)
	}
	inputs := make([]actions.OTAMappingInput, len(form.Mappings))
	for i, m := range form.Mappings {
		inputs[i] = actions.OTAMappingInput{
			RatePlanMappingID: m.RatePlanMappingID,
			Occupancy:         m.Occupancy,
			OTARoomCode:       m.OTARoomCode,
			OTARateCode:       m.OTARateCode,
			IsPrimary:         m.IsPrimary,
		}
	}
	if _, err := actions.SaveChannelMappings(r, prop, models.CurrentUser(r), connID, inputs); err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		if errors.Is(err, services.ErrChannexNotConfigured) || errors.Is(err, actions.ErrChannelNotSynced) {
			return web.Invalid("mappings", err.Error())
		}
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Channel mappings saved.")
	return web.Redirect(fmt.Sprintf("/p/%s/settings/channels", prop.Code))
}
