package channelalertresolutions

import (
	"fmt"
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions/channels"
	"app/guards"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	prop := guards.CurrentProperty(r)
	alertID, err := r.PathInt("alert")
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	if err := channels.ResolveChannelAlert(r, prop, models.CurrentUser(r), alertID); err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Alert resolved.")
	return web.Redirect(fmt.Sprintf("/p/%s/settings/channels", prop.Code))
}
