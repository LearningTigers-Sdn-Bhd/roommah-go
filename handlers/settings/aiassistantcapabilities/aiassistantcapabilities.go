package aiassistantcapabilities

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions/aiassistant"
	"app/actions/core"
	"app/guards"
	"app/models"
)

type scopeItemProp struct {
	Scope       string `json:"scope"`
	Label       string `json:"label"`
	Description string `json:"description"`
	Note        string `json:"note"`
	Enabled     bool   `json:"enabled"`
}

func Index(r *web.Request) *web.Response {
	prop := guards.CurrentProperty(r)
	setting, err := core.EnsurePropertySettings(r, prop.ID)
	if err != nil {
		return web.Fail(err)
	}
	allowed, err := aiassistant.ForProperty(r, prop)
	if err != nil {
		return web.Fail(err)
	}
	rows, err := aiassistant.ScopeRows(r, prop.ID)
	if err != nil {
		return web.Fail(err)
	}
	status, err := aiassistant.BuildStatus(r, prop)
	if err != nil {
		return web.Fail(err)
	}

	scopes := make([]scopeItemProp, 0)
	for _, scope := range allowed {
		if scope.Kind() != models.AIScopeKindCapability {
			continue
		}
		scopes = append(scopes, scopeItemProp{
			Scope:       string(scope),
			Label:       scope.Label(),
			Description: scope.Description(),
			Note:        scope.Note(),
			Enabled:     rows[scope].Enabled,
		})
	}

	return inertia.Render("Settings/AiAssistantCapabilities", inertia.Props{
		"base": "/p/" + prop.Code + "/settings/ai-assistant",
		"settings": map[string]any{
			"hasKey": aiassistant.HasKey(&setting),
			"scopes": scopes,
		},
		"status": status,
	})
}
