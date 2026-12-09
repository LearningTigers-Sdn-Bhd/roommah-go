package channelfullsyncs

import (
	"errors"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions/channels"
	"app/guards"
	channelpage "app/handlers/channels/channels"
	"app/integrations/channex"
	"app/models"
	"app/services"
)

func Store(r *web.Request) *web.Response {
	prop := guards.CurrentProperty(r)
	if !services.From(r).ChannexConfigured() {
		return web.Invalid("channex", channex.ErrNotConfigured.Error())
	}
	if _, err := channels.QueueChannelFullSync(r, prop, models.CurrentUser(r), false); err != nil {
		if errors.Is(err, channels.ErrChannelNotSynced) || errors.Is(err, channels.ErrChannelFullSyncCooldown) {
			return web.Invalid("channex", err.Error())
		}
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "500-day full ARI sync queued.")
	return web.Redirect(channelpage.Path(r))
}
