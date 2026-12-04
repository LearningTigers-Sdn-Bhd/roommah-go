package notificationreads

import (
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/web"

	"app/actions"
	appmiddleware "app/middleware"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	notifID, err := r.PathInt("notification")
	if err != nil {
		return web.Fail(err)
	}
	prop := appmiddleware.CurrentProperty(r)
	if err := actions.MarkNotificationRead(r, prop, models.CurrentUser(r), notifID); err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}

	return web.Redirect("/p/" + prop.Code + "/notifications")
}
