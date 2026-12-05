package channelcertifications

import (
	"fmt"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/guards"
)

func Index(r *web.Request) *web.Response {
	prop := guards.CurrentProperty(r)
	checks, err := actions.BuildChannelCertificationChecklist(r, prop)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Settings/ChannelCertification", inertia.Props{
		"checks":      checks,
		"channelsUrl": fmt.Sprintf("/p/%s/settings/channels", prop.Code),
	})
}
