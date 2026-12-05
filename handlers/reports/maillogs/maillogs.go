package maillogs

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions/ledger"
	"app/guards"
)

func Index(r *web.Request) *web.Response {
	prop := guards.CurrentProperty(r)
	logs, err := ledger.ListPropertyMailLogs(r, prop)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Settings/MailLog", inertia.Props{
		"logs":    logs,
		"baseUrl": "/p/" + prop.Code,
	})
}
