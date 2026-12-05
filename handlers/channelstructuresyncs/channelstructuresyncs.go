package channelstructuresyncs

import (
	"fmt"

	"go.laravel.com/inertia"
	"go.laravel.com/queue"
	"go.laravel.com/web"

	"app/jobs"
	appmiddleware "app/middleware"
	"app/models"
	"app/services"
)

func Store(r *web.Request) *web.Response {
	prop := appmiddleware.CurrentProperty(r)
	if !services.From(r).ChannexConfigured() {
		return web.Invalid("channex", services.ErrChannexNotConfigured.Error())
	}
	var actorID *int64
	if user := models.CurrentUser(r); user != nil {
		actorID = new(user.ID)
	}
	if _, err := queue.Dispatch(r, jobs.SyncChannelStructure{PropertyID: prop.ID, ActorID: actorID}); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Structure sync queued for Channex.")
	return web.Redirect(fmt.Sprintf("/p/%s/settings/channels", prop.Code))
}
