package channelfullsyncs

import (
	"app/integrations/channex"
	"errors"
	"fmt"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/guards"
	"app/models"
	"app/services"
)

func Store(r *web.Request) *web.Response {
	prop := guards.CurrentProperty(r)
	if !services.From(r).ChannexConfigured() {
		return web.Invalid("channex", channex.ErrNotConfigured.Error())
	}
	if _, err := actions.QueueChannelFullSync(r, prop, models.CurrentUser(r), false); err != nil {
		if errors.Is(err, actions.ErrChannelNotSynced) || errors.Is(err, actions.ErrChannelFullSyncCooldown) {
			return web.Invalid("channex", err.Error())
		}
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "500-day full ARI sync queued.")
	return web.Redirect(fmt.Sprintf("/p/%s/settings/channels", prop.Code))
}
