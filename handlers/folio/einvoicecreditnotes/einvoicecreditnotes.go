package einvoicecreditnotes

import (
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/einvoice"
	"app/guards"
	"app/handlers/folio/folioeinvoices"
	"app/models"
)

type creditForm struct {
	Amount   string `json:"amount"`
	Refunded bool   `json:"refunded"`
	Key      string `json:"idempotency_key"`
}

func (f *creditForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Amount, rule.Required), rule.Field(&f.Key, rule.Required, rule.Max(100)))
}

func Store(r *web.Request) *web.Response {
	p := guards.CurrentProperty(r)
	id, err := r.PathInt("einvoice")
	if err != nil {
		return web.Fail(err)
	}
	if _, err := einvoice.Find(r, p.ID, id); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[creditForm]()
	if err != nil {
		return web.Fail(err)
	}
	amount, err := numeric.Parse(form.Amount)
	if err != nil {
		return web.Invalid("amount", "Enter a decimal amount.")
	}
	row, err := einvoice.PrepareCredit(r, p, models.CurrentUser(r), id, amount, form.Refunded, form.Key)
	if err != nil {
		return folioeinvoices.Failure(err)
	}
	return folioeinvoices.Queue(r, p, row)
}
