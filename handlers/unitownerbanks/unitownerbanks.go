package unitownerbanks

import (
	"errors"
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	appmiddleware "app/middleware"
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
	prop := appmiddleware.CurrentProperty(r)
	ownerID, err := r.PathInt("owner")
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	form, err := r.Validate[SaveBankForm]()
	if err != nil {
		return web.Fail(err)
	}

	_, err = actions.SaveUnitOwnerBankAccount(r, prop, models.CurrentUser(r), ownerID, actions.BankAccountInput{
		BankName:      form.BankName,
		AccountName:   form.AccountName,
		AccountNumber: form.AccountNumber,
		SwiftCode:     form.SwiftCode,
	}, actions.BankUpdatedByOperator)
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
	case errors.Is(err, actions.ErrBankNameRequired):
		return web.Invalid("bank_name", err.Error())
	case errors.Is(err, actions.ErrAccountNameRequired):
		return web.Invalid("account_name", err.Error())
	case errors.Is(err, actions.ErrAccountNumberInvalid):
		return web.Invalid("account_number", err.Error())
	case errors.Is(err, actions.ErrSwiftCodeInvalid):
		return web.Invalid("swift_code", err.Error())
	case errors.Is(err, actions.ErrUnitOwnerArchived):
		return web.Invalid("bank_name", err.Error())
	default:
		return web.Fail(err)
	}
}
