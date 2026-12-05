package unitownerbanks

import (
	"errors"
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/owners"
	"app/guards"
	"app/models"
)

type SaveBankForm struct {
	BankName      string  `json:"bank_name"`
	AccountName   string  `json:"account_name"`
	AccountNumber string  `json:"account_number"`
	SwiftCode     *string `json:"swift_code"`
}

func (f *SaveBankForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.BankName, rule.Required, rule.Max(120)),
		rule.Field(&f.AccountName, rule.Required, rule.Max(120)),
		rule.Field(&f.AccountNumber, rule.Required, rule.Max(40)),
		rule.Field(&f.SwiftCode, rule.Max(16)),
	)
}

func Update(r *web.Request) *web.Response {
	prop := guards.CurrentProperty(r)
	ownerID, err := r.PathInt("owner")
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	form, err := r.Validate[SaveBankForm]()
	if err != nil {
		return web.Fail(err)
	}

	_, err = owners.SaveUnitOwnerBankAccount(r, prop, models.CurrentUser(r), ownerID, owners.BankAccountInput{
		BankName:      form.BankName,
		AccountName:   form.AccountName,
		AccountNumber: form.AccountNumber,
		SwiftCode:     form.SwiftCode,
	}, owners.BankUpdatedByOperator)
	if err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		return mapBankError(err)
	}

	inertia.Flash(r, "toast", "Owner bank account saved.")
	return web.Redirect("/p/" + prop.Code + "/settings/unit-owners")
}

func mapBankError(err error) *web.Response {
	switch {
	case errors.Is(err, owners.ErrBankNameRequired):
		return web.Invalid("bank_name", err.Error())
	case errors.Is(err, owners.ErrAccountNameRequired):
		return web.Invalid("account_name", err.Error())
	case errors.Is(err, owners.ErrAccountNumberInvalid):
		return web.Invalid("account_number", err.Error())
	case errors.Is(err, owners.ErrSwiftCodeInvalid):
		return web.Invalid("swift_code", err.Error())
	case errors.Is(err, owners.ErrUnitOwnerArchived):
		return web.Invalid("bank_name", err.Error())
	default:
		return web.Fail(err)
	}
}
