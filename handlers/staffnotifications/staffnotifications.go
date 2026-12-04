package staffnotifications

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	appmiddleware "app/middleware"
	"app/models"
)

func Index(r *web.Request) *web.Response {
	prop := appmiddleware.CurrentProperty(r)
	items, unread, err := actions.ListStaffNotifications(r, prop, models.CurrentUser(r))
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Notifications/Index", inertia.Props{
		"notifications": items,
		"unreadCount":   unread,
		"baseUrl":       "/p/" + prop.Code,
	})
}
