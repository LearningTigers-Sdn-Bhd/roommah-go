package bankaccounts

import (
	"errors"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/access"
	"app/guards"
	"app/models"
)

type accountForm access.BankAccountInput

func (f *accountForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.BankName, rule.Required, rule.Max(100)),
		rule.Field(&f.AccountName, rule.Required, rule.Max(150)),
		rule.Field(&f.AccountNumber, rule.Required, rule.Max(34)),
	)
}

func Index(r *web.Request) *web.Response {
	property := guards.CurrentProperty(r)
	accounts, err := model.Query[models.PropertyBankAccount]().WhereEq("property_id", property.ID).WhereNull("deleted_at").
		OrderByDesc("active").OrderBy("position").OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Settings/BankAccounts", inertia.Props{
		"accounts": accounts, "url": "/p/" + property.Code + "/settings/bank-accounts",
		"orderUrl": "/p/" + property.Code + "/settings/bank-account-order",
	})
}

func Store(r *web.Request) *web.Response { return save(r, 0) }

func Update(r *web.Request) *web.Response {
	id, err := r.PathInt("account")
	if err != nil || id <= 0 {
		return web.Abort(404)
	}
	return save(r, id)
}

func Destroy(r *web.Request) *web.Response {
	id, err := r.PathInt("account")
	if err != nil || id <= 0 {
		return web.Abort(404)
	}
	property := guards.CurrentProperty(r)
	if err := access.ArchiveBankAccount(r, property.ID, id, models.CurrentUser(r)); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Bank account archived.")
	return web.Redirect("/p/" + property.Code + "/settings/bank-accounts")
}

func save(r *web.Request, id int64) *web.Response {
	property := guards.CurrentProperty(r)
	form, err := r.Validate[accountForm]()
	if err != nil {
		return web.Fail(err)
	}
	err = access.SaveBankAccount(r, property.ID, id, models.CurrentUser(r), access.BankAccountInput(form))
	switch {
	case errors.Is(err, access.ErrBankAccountNumber):
		return web.Invalid("account_number", err.Error())
	case errors.Is(err, access.ErrBankAccountSWIFT):
		return web.Invalid("swift_code", err.Error())
	case err != nil:
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Bank account saved.")
	return web.Redirect("/p/" + property.Code + "/settings/bank-accounts")
}
