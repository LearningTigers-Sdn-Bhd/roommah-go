package aiassistantkeytests

import (
	"errors"
	"log/slog"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions/aiassistant"
	"app/guards"
	"app/integrations/openai"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	prop := guards.CurrentProperty(r)
	status, err := aiassistant.TestKey(r, prop)
	if errors.Is(err, openai.ErrProviderUnavailable) {
		slog.WarnContext(r, "OpenAI key test could not reach provider", "property_id", prop.ID)
		inertia.Flash(r, "toast", "We could not reach OpenAI. Try again in a minute.")
		inertia.Flash(r, "toastTone", "error")
		return web.Back()
	}
	if err != nil {
		return web.Fail(err)
	}
	if status == nil {
		inertia.Flash(r, "toast", "Save an OpenAI key before testing it.")
		inertia.Flash(r, "toastTone", "error")
		return web.Back()
	}
	if *status == models.AIKeyWorking {
		inertia.Flash(r, "toast", "Your OpenAI key works.")
		return web.Back()
	}
	inertia.Flash(r, "toast", "OpenAI refused this key. Check the key and your OpenAI credit.")
	inertia.Flash(r, "toastTone", "error")
	return web.Back()
}
