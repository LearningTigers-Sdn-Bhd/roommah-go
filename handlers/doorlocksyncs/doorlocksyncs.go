package doorlocksyncs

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
	if !services.From(r).TTLockConfigured() {
		return web.Invalid("ttlock", services.ErrTTLockNotConfigured.Error())
	}
	var actorID *int64
	if user := models.CurrentUser(r); user != nil {
		actorID = new(user.ID)
	}
	if _, err := queue.Dispatch(r, jobs.SyncDoorLocks{PropertyID: prop.ID, ActorID: actorID}); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Lock sync queued.")
	return web.Redirect(fmt.Sprintf("/p/%s/settings/door-locks", prop.Code))
}
