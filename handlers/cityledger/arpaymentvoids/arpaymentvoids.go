package arpaymentvoids

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions/ledger"
	"app/handlers/cityledger"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	path, err := cityledger.ArPaymentRoute(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := ledger.VoidArPayment(r, models.CurrentUser(r), path.Property.ID, path.Company, path.Payment); err != nil {
		return cityledger.RespondPaymentError("payment", err)
	}
	inertia.Flash(r, "toast", "Payment voided.")
	return web.Back()
}
