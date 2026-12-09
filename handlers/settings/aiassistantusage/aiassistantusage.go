package aiassistantusage

import (
	"errors"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions/aiassistant"
	"app/guards"
)

type usageQuery struct {
	Month string `json:"month"`
}

func Index(r *web.Request) *web.Response {
	query, err := r.Query[usageQuery]()
	if err != nil {
		return web.Fail(err)
	}
	prop := guards.CurrentProperty(r)
	report, err := aiassistant.BuildUsageReport(r, prop, query.Month)
	if errors.Is(err, aiassistant.ErrInvalidMonth) {
		return web.Invalid("month", err.Error())
	}
	if err != nil {
		return web.Fail(err)
	}
	status, err := aiassistant.BuildStatus(r, prop)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Settings/AiAssistantUsage", inertia.Props{
		"base":     "/p/" + prop.Code + "/settings/ai-assistant",
		"settings": report,
		"status":   status,
	})
}
