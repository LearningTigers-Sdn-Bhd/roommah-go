package arautoallocations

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
	lines, err := ledger.AutoAllocateArPayment(r, models.CurrentUser(r), path.Property.ID, path.Company, path.Payment)
	if err != nil {
		return cityledger.RespondPaymentError("allocations", err)
	}
	if len(lines) > 0 {
		inertia.Flash(r, "toast", "Payment allocated to the oldest invoices.")
	} else {
		inertia.Flash(r, "toast", "There is no unpaid invoice balance to allocate to, or this payment has already been allocated.")
	}
	return web.Redirect(cityledger.PaymentsURL(path.Property.Code, path.Company))
}
