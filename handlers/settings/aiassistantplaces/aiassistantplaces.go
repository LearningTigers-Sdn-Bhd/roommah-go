package aiassistantplaces

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions/aiassistant"
	"app/guards"
	"app/models"
)

func Index(r *web.Request) *web.Response {
	prop := guards.CurrentProperty(r)
	scopes, err := aiassistant.ScopeChoices(r, prop, models.AIScopeKindPlace)
	if err != nil {
		return web.Fail(err)
	}
	status, err := aiassistant.BuildStatus(r, prop)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Settings/AiAssistantPlaces", inertia.Props{
		"base": "/p/" + prop.Code + "/settings/ai-assistant",
		"settings": map[string]any{
			"hasKey": status.HasKey,
			"scopes": scopes,
		},
		"status": status,
	})
}
