package staypasscodesyncs

import (
	"app/integrations/ttlock"
	"fmt"
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/queue"
	"go.laravel.com/web"

	"app/guards"
	"app/jobs"
	"app/models"
	"app/services"
)

func Store(r *web.Request) *web.Response {
	prop := guards.CurrentProperty(r)
	stayID, err := r.PathInt("stay")
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	if _, err := model.Query[models.Stay]().WhereEq("id", stayID).WhereEq("property_id", prop.ID).First(r); err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}
	if !services.From(r).TTLockConfigured() {
		return web.Invalid("ttlock", ttlock.ErrNotConfigured.Error())
	}
	if _, err := queue.Dispatch(r, jobs.SyncStayPasscodes{PropertyID: prop.ID, StayID: stayID}); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Door passcode sync queued.")
	return web.Redirect(fmt.Sprintf("/p/%s/stays/%d", prop.Code, stayID))
}
