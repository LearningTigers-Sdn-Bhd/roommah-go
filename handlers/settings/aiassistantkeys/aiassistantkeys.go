package aiassistantkeys

import (
	"errors"
	"log/slog"

	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/aiassistant"
	"app/guards"
	"app/integrations/openai"
	"app/models"
)

type KeyForm struct {
	Key string `json:"key"`
}

func (f *KeyForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Key, rule.Required, rule.Max(500)),
	)
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[KeyForm]()
	if err != nil {
		return web.Fail(err)
	}
	prop := guards.CurrentProperty(r)
	status, err := aiassistant.SaveKey(r, models.CurrentUser(r), prop, form.Key)
	if errors.Is(err, aiassistant.ErrInvalidKeyPrefix) {
		return web.Invalid("key", err.Error())
	}
	if errors.Is(err, openai.ErrProviderUnavailable) {
		slog.WarnContext(r, "OpenAI key check could not reach provider", "property_id", prop.ID)
		inertia.Flash(r, "toast", "We could not reach OpenAI. Try again in a minute.")
		inertia.Flash(r, "toastTone", "error")
		return web.Back()
	}
	if err != nil {
		return web.Fail(err)
	}

	flashKeyTestResult(r, status)
	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	prop := guards.CurrentProperty(r)
	removed, err := aiassistant.RemoveKey(r, models.CurrentUser(r), prop)
	if err != nil {
		return web.Fail(err)
	}
	if removed {
		inertia.Flash(r, "toast", "OpenAI key removed. The assistant is off.")
	}
	return web.Back()
}

func flashKeyTestResult(r *web.Request, status *models.AIKeyStatus) {
	if status == nil {
		inertia.Flash(r, "toast", "The OpenAI key changed while we tested it. Test the saved key again.")
		inertia.Flash(r, "toastTone", "error")
		return
	}
	if *status == models.AIKeyWorking {
		inertia.Flash(r, "toast", "Your OpenAI key works.")
		return
	}
	inertia.Flash(r, "toast", "OpenAI refused this key. Check the key and your OpenAI credit.")
	inertia.Flash(r, "toastTone", "error")
}
