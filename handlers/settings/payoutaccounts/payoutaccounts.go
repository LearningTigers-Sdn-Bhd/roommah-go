package payoutaccounts

import (
	"errors"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/commissions"
	"app/guards"
	"app/handlers/folio/propertypayouts"
	"app/models"
)

type accountForm struct {
	Bank        string `json:"bank"`
	Beneficiary string `json:"beneficiary"`
	Account     string `json:"account"`
}

func (f *accountForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Bank, rule.Required, rule.Max(120)),
		rule.Field(&f.Beneficiary, rule.Required, rule.Max(120)), rule.Field(&f.Account, rule.Required, rule.Max(40)))
}

func Update(r *web.Request) *web.Response {
	p := guards.CurrentProperty(r)
	if denied := propertypayouts.Visible(r, p.ID); denied != nil {
		return denied
	}
	form, err := r.Validate[accountForm]()
	if err != nil {
		return web.Fail(err)
	}
	err = commissions.SavePayoutAccount(r, p.ID, models.CurrentUser(r), form.Bank, form.Beneficiary, form.Account)
	if errors.Is(err, commissions.ErrAccount) {
		return web.Invalid("account", err.Error())
	}
	if err != nil {
		return web.Fail(err)
	}
	return web.Redirect("/p/" + p.Code + "/finance/payouts")
}
