package keyportjobcancels

import (
	"fmt"
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions/doorlocks"
	"app/guards"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	prop := guards.CurrentProperty(r)
	jobID, err := r.PathInt("job")
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	var stayID *int64
	if r.PathValue("stay") != "" {
		sid, sErr := r.PathInt("stay")
		if sErr != nil {
			return web.Abort(http.StatusNotFound)
		}
		stayID = &sid
	}
	cancelled, err := doorlocks.CancelKeyportJob(r, prop, models.CurrentUser(r), jobID, stayID)
	if db.IsNotFound(err) {
		return web.Abort(http.StatusNotFound)
	}
	if err != nil {
		return web.Fail(err)
	}
	if !cancelled {
		return web.Invalid("job", "The desk PC already picked this job up, so it cannot be cancelled.")
	}
	inertia.Flash(r, "toast", "Card job cancelled.")
	if stayID != nil {
		return web.Redirect(fmt.Sprintf("/p/%s/stays/%d", prop.Code, *stayID))
	}
	return web.Redirect(fmt.Sprintf("/p/%s/settings/door-locks", prop.Code))
}
