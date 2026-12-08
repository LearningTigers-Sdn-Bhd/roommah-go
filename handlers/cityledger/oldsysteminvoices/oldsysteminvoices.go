package oldsysteminvoices

import (
	"fmt"

	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/ledger"
	"app/guards"
	"app/handlers/cityledger"
	"app/handlers/cityledger/citycompanies"
	"app/models"
)

type invoiceForm struct {
	Number   string `json:"number"`
	IssuedOn string `json:"issued_on"`
	DueOn    string `json:"due_on"`
	Amount   string `json:"amount"`
	Reason   string `json:"reason"`
}

func (f *invoiceForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Number, rule.Required, rule.Max(60)),
		rule.Field(&f.IssuedOn, rule.Required),
		rule.Field(&f.DueOn, rule.Required),
		rule.Field(&f.Amount, rule.Required, rule.Max(40)),
		rule.Field(&f.Reason, rule.Required),
	)
}

func Store(r *web.Request) *web.Response {
	company, response := cityledger.OldSystemCompany(r)
	if response != nil {
		return response
	}
	form, err := r.Validate[invoiceForm]()
	if err != nil {
		return web.Fail(err)
	}
	issued, err := date.Parse(form.IssuedOn)
	if err != nil {
		return web.Invalid("issued_on", "Enter a valid issue date.")
	}
	due, err := date.Parse(form.DueOn)
	if err != nil {
		return web.Invalid("due_on", "Enter a valid due date.")
	}
	prop := guards.CurrentProperty(r)
	invoice, err := ledger.AddOldSystemInvoice(r, prop, models.CurrentUser(r), company.ID, ledger.OldSystemInvoiceInput{
		Number: form.Number, IssuedOn: issued, DueOn: due, Amount: form.Amount, Reason: form.Reason,
	})
	if err != nil {
		return cityledger.RespondOldSystemError(err)
	}
	inertia.Flash(r, "toast", fmt.Sprintf("Old invoice %s added.", invoice.Number))
	return web.Redirect(citycompanies.CompanyURLs(prop.Code, company.ID)["details"])
}
