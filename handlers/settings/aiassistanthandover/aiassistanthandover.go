package aiassistanthandover

import (
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/aiassistant"
	"app/guards"
	"app/models"
)

type HandoverForm struct {
	HandoverMessage *string `json:"handover_message"`
}

func (f *HandoverForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.HandoverMessage, rule.Max(2000)))
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[HandoverForm]()
	if err != nil {
		return web.Fail(err)
	}
	prop := guards.CurrentProperty(r)
	if _, err := aiassistant.SaveHandoverMessage(r, models.CurrentUser(r), prop, form.HandoverMessage); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Handover message saved.")
	return web.Back()
}
