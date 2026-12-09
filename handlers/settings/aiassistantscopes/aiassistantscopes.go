package aiassistantscopes

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions/aiassistant"
	"app/guards"
	"app/models"
)

type ScopesForm struct {
	Scopes map[string]bool `json:"scopes"`
}

func Update(r *web.Request) *web.Response {
	form, err := r.Bind[ScopesForm]()
	if err != nil {
		return web.Fail(err)
	}
	if len(form.Scopes) == 0 {
		return web.Invalid("scopes", "Choose at least one AI assistant switch.")
	}

	parsed := make(map[models.AIScope]bool, len(form.Scopes))
	for raw, on := range form.Scopes {
		scope, ok := models.ParseAIScope(raw)
		if !ok {
			return web.Invalid("scopes", "Unknown AI assistant scope.")
		}
		parsed[scope] = on
	}

	prop := guards.CurrentProperty(r)
	saved, err := aiassistant.SetScopesEnabled(r, models.CurrentUser(r), prop, parsed)
	if err != nil {
		return web.Fail(err)
	}
	if !saved {
		inertia.Flash(r, "toast", "Roommah no longer allows one of these. Reload the page.")
		inertia.Flash(r, "toastTone", "error")
		return web.Back()
	}
	inertia.Flash(r, "toast", "AI assistant switches saved.")
	return web.Back()
}
