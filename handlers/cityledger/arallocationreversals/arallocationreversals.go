package arallocationreversals

import (
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/ledger"
	"app/handlers/cityledger"
	"app/models"
)

type reversalForm struct {
	Reason string `json:"reason"`
}

func (f *reversalForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Reason, rule.Required, rule.Max(500)))
}

func Store(r *web.Request) *web.Response {
	path, err := cityledger.ArPaymentRoute(r)
	if err != nil {
		return web.Fail(err)
	}
	allocation, err := r.PathInt("allocation")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[reversalForm]()
	if err != nil {
		return web.Fail(err)
	}
	if err := ledger.ReverseArAllocation(r, models.CurrentUser(r), path.Property.ID, path.Company, path.Payment, allocation, form.Reason); err != nil {
		return cityledger.RespondPaymentError("allocation", err)
	}
	inertia.Flash(r, "toast", "Allocation reversed.")
	return web.Back()
}
