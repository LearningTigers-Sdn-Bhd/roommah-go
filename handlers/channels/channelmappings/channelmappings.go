package channelmappings

import (
	"errors"
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions/channels"
	"app/guards"
	channelpage "app/handlers/channels/channels"
	"app/integrations/channex"
	"app/models"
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
	prop := guards.CurrentProperty(r)
	connID, err := r.PathInt("connection")
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	form, err := r.Bind[UpdateMappings]()
	if err != nil {
		return web.Fail(err)
	}
	inputs := make([]channels.OTAMappingInput, len(form.Mappings))
	for i, m := range form.Mappings {
		inputs[i] = channels.OTAMappingInput{
			RatePlanMappingID: m.RatePlanMappingID,
			Occupancy:         m.Occupancy,
			OTARoomCode:       m.OTARoomCode,
			OTARateCode:       m.OTARateCode,
			IsPrimary:         m.IsPrimary,
		}
	}
	if _, err := channels.SaveChannelMappings(r, prop, models.CurrentUser(r), connID, inputs); err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		if errors.Is(err, channex.ErrNotConfigured) || errors.Is(err, channels.ErrChannelNotSynced) {
			return web.Invalid("mappings", err.Error())
		}
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Channel mappings saved.")
	return web.Redirect(channelpage.Path(r))
}
