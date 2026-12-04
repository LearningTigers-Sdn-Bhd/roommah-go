package notificationreadalls

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	appmiddleware "app/middleware"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	prop := appmiddleware.CurrentProperty(r)
	if err := actions.MarkAllNotificationsRead(r, prop, models.CurrentUser(r)); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "All notifications marked read.")
	return web.Redirect("/p/" + prop.Code + "/notifications")
}
