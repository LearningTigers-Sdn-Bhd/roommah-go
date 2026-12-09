package webhooksecrets

import (
	"go.laravel.com/web"

	"app/actions/core"
	"app/guards"
	"app/handlers/settings/webhookendpoints"
)

func Store(r *web.Request) *web.Response {
	id, err := r.PathInt("endpoint")
	if err != nil {
		return web.Fail(err)
	}
	secret, err := core.RotateWebhookSecret(r, guards.CurrentProperty(r).ID, id)
	if err != nil {
		return web.Fail(err)
	}
	return webhookendpoints.RedirectWithSecret(r, secret)
}
