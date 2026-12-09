package channelstructuresyncs

import (
	"app/integrations/channex"

	"go.laravel.com/inertia"
	"go.laravel.com/queue"
	"go.laravel.com/web"

	"app/guards"
	channelpage "app/handlers/channels/channels"
	"app/jobs"
	"app/models"
	"app/services"
)

func Store(r *web.Request) *web.Response {
	prop := guards.CurrentProperty(r)
	if !services.From(r).ChannexConfigured() {
		return web.Invalid("channex", channex.ErrNotConfigured.Error())
	}
	var actorID *int64
	if user := models.CurrentUser(r); user != nil {
		actorID = new(user.ID)
	}
	if _, err := queue.Dispatch(r, jobs.SyncChannelStructure{PropertyID: prop.ID, ActorID: actorID}); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Structure sync queued for Channex.")
	return web.Redirect(channelpage.Path(r))
}
