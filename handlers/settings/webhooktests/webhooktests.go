package webhooktests

import (
	"errors"
	"strconv"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/core"
	"app/guards"
	"app/handlers/settings/webhookendpoints"
	"app/models"
)

type testForm struct {
	Event models.WebhookEvent `json:"event"`
}

func (f *testForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Event, rule.Required))
}

func Store(r *web.Request) *web.Response {
	id, err := r.PathInt("endpoint")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[testForm]()
	if err != nil {
		return web.Fail(err)
	}
	err = core.SendTestWebhook(r, guards.CurrentProperty(r).ID, id, form.Event)
	if errors.Is(err, core.ErrWebhookEventNotSubscribed) {
		return web.Invalid("event", err.Error())
	}
	if err != nil {
		return web.Fail(err)
	}
	return web.Redirect(webhookendpoints.Path(r) + "/deliveries?endpoint=" + strconv.FormatInt(id, 10))
}
