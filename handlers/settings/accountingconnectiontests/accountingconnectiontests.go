package accountingconnectiontests

import (
	"errors"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions/accounting"
	"app/guards"
	"app/handlers/settings/accountingconnections"
	"app/integrations/bukku"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	p := guards.CurrentProperty(r)
	if err := accounting.TestConnection(r, p, models.CurrentUser(r)); err != nil {
		var providerError *bukku.APIError
		if errors.As(err, &providerError) || errors.Is(err, accounting.ErrConnection) || errors.Is(err, accounting.ErrMapping) {
			return web.Invalid("accounting", err.Error())
		}
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Connected to Bukku. Saved accounts are available.")
	return web.Redirect(accountingconnections.Path(p))
}
