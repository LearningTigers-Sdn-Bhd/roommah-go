package maillogs

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	appmiddleware "app/middleware"
)

func Index(r *web.Request) *web.Response {
	prop := appmiddleware.CurrentProperty(r)
	logs, err := actions.ListPropertyMailLogs(r, prop)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Settings/MailLog", inertia.Props{
		"logs":    logs,
		"baseUrl": "/p/" + prop.Code,
	})
}
