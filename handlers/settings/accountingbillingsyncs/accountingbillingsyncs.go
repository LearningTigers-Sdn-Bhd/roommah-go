package accountingbillingsyncs

import (
	"errors"
	"fmt"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions/accounting"
	"app/guards"
	"app/handlers/settings/accountingconnections"
)

func Store(r *web.Request) *web.Response {
	p := guards.CurrentProperty(r)
	connection, err := accounting.Connection(r, p.ID)
	if err != nil {
		return web.Fail(err)
	}
	if !accounting.CompanyBillingEnabled(r, connection) {
		return web.Invalid("accounting", "Enable company billing on the Connection tab to sync documents.")
	}
	result, err := accounting.ReconcileCompanyBilling(r, p.ID)
	if errors.Is(err, accounting.ErrBillingBusy) {
		return web.Invalid("accounting", err.Error())
	}
	if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", fmt.Sprintf("Company billing sync finished. %d changed, %d failed.", result.Changed, result.Failed))
	return web.Redirect(accountingconnections.Path(p) + "/history")
}
