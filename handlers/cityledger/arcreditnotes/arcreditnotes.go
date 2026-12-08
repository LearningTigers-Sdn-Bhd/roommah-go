package arcreditnotes

import (
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/ledger"
	"app/guards"
	"app/handlers/cityledger"
	"app/models"
)

type creditForm struct {
	Amount string `json:"amount"`
	Reason string `json:"reason"`
}

func (f *creditForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Amount, rule.Required, rule.Max(40)), rule.Field(&f.Reason, rule.Required))
}

func Store(r *web.Request) *web.Response {
	id, err := r.PathInt("invoice")
	if err != nil {
		return web.Fail(err)
	}
	prop := guards.CurrentProperty(r)
	if _, err := ledger.FindArInvoice(r, prop, id); err != nil {
		return cityledger.RespondError("invoice", err)
	}
	f, err := r.Validate[creditForm]()
	if err != nil {
		return web.Fail(err)
	}
	if _, err = ledger.IssueCreditNote(r, prop, models.CurrentUser(r), id, f.Amount, f.Reason); err != nil {
		return cityledger.RespondError("invoice", err)
	}
	inertia.Flash(r, "toast", "Credit note issued.")
	return web.Redirect(cityledger.InvoiceURL(prop.Code, id))
}
