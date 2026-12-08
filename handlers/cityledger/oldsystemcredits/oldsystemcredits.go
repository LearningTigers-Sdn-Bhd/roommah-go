package oldsystemcredits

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

type creditForm struct {
	Reference      string `json:"reference"`
	ReceivedOn     string `json:"received_on"`
	Amount         string `json:"amount"`
	Reason         string `json:"reason"`
	IdempotencyKey string `json:"idempotency_key"`
}

func (f *creditForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Reference, rule.Required, rule.Max(100)),
		rule.Field(&f.ReceivedOn, rule.Required),
		rule.Field(&f.Amount, rule.Required, rule.Max(40)),
		rule.Field(&f.Reason, rule.Required),
		rule.Field(&f.IdempotencyKey, rule.Required, rule.Max(120)),
	)
}

func Store(r *web.Request) *web.Response {
	company, response := cityledger.OldSystemCompany(r)
	if response != nil {
		return response
	}
	form, err := r.Validate[creditForm]()
	if err != nil {
		return web.Fail(err)
	}
	received, err := date.Parse(form.ReceivedOn)
	if err != nil {
		return web.Invalid("received_on", "Enter a valid received date.")
	}
	prop := guards.CurrentProperty(r)
	result, err := ledger.AddOldSystemCredit(r, prop, models.CurrentUser(r), company.ID, ledger.OldSystemCreditInput{
		Reference: form.Reference, ReceivedOn: received, Amount: form.Amount, Reason: form.Reason, IdempotencyKey: form.IdempotencyKey,
	})
	if err != nil {
		return cityledger.RespondOldSystemError(err)
	}
	inertia.Flash(r, "toast", fmt.Sprintf("Old credit %s added.", *result.Payment.Reference))
	return web.Redirect(citycompanies.CompanyURLs(prop.Code, company.ID)["details"])
}
