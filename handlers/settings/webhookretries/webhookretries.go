package webhookretries

import (
	"errors"
	"strconv"

	"go.laravel.com/web"

	"app/actions/core"
	"app/guards"
	"app/handlers/settings/webhookendpoints"
)

func Store(r *web.Request) *web.Response {
	id, err := r.PathInt("delivery")
	if err != nil {
		return web.Fail(err)
	}
	err = core.RetryWebhookDelivery(r, guards.CurrentProperty(r).ID, id)
	if errors.Is(err, core.ErrWebhookRetryUnavailable) {
		return web.Invalid("retry", err.Error())
	}
	if err != nil {
		return web.Fail(err)
	}
	return web.Redirect(webhookendpoints.Path(r) + "/deliveries/" + strconv.FormatInt(id, 10))
}
