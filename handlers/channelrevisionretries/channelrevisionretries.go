package channelrevisionretries

import (
	"fmt"
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/queue"
	"go.laravel.com/web"

	"app/jobs"
	appmiddleware "app/middleware"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	prop := appmiddleware.CurrentProperty(r)
	revID, err := r.PathInt("revision")
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	rev, err := model.Query[models.ChannelBookingRevision]().
		WhereEq("id", revID).WhereEq("property_id", prop.ID).First(r)
	if db.IsNotFound(err) {
		return web.Abort(http.StatusNotFound)
	}
	if err != nil {
		return web.Fail(err)
	}
	if _, err := queue.Dispatch(r, jobs.ProcessChannexBookingRevision{RevisionRowID: rev.ID}); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Booking revision queued for retry.")
	return web.Redirect(fmt.Sprintf("/p/%s/settings/channels", prop.Code))
}
