package staffnotifications

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions/core"
	"app/guards"
	"app/models"
)

func Index(r *web.Request) *web.Response {
	prop := guards.CurrentProperty(r)
	items, unread, err := core.ListStaffNotifications(r, prop, models.CurrentUser(r))
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Notifications/Index", inertia.Props{
		"notifications": items,
		"unreadCount":   unread,
		"baseUrl":       "/p/" + prop.Code,
	})
}
