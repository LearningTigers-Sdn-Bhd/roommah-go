package notificationreadalls

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions/core"
	"app/guards"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	prop := guards.CurrentProperty(r)
	if err := core.MarkAllNotificationsRead(r, prop, models.CurrentUser(r)); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "All notifications marked read.")
	return web.Redirect("/p/" + prop.Code + "/notifications")
}
