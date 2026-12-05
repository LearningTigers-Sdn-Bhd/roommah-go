package ownerportalbanks

import (
	"errors"

	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	appmiddleware "app/middleware"
	"app/models"
)

type OwnerBankForm struct {
	BankName      string  `json:"bank_name"`
	AccountName   string  `json:"account_name"`
	AccountNumber string  `json:"account_number"`
	SwiftCode     *string `json:"swift_code"`
}

func (f *OwnerBankForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.BankName, rule.Required, rule.Max(120)),
		rule.Field(&f.AccountName, rule.Required, rule.Max(120)),
		rule.Field(&f.AccountNumber, rule.Required, rule.Max(40)),
		rule.Field(&f.SwiftCode, rule.Max(16)),
	)
}

func Edit(r *web.Request) *web.Response {
	prop := appmiddleware.CurrentOwnerProperty(r)
	owner := appmiddleware.CurrentUnitOwner(r)
	bank, err := actions.GetOwnerBankForSelf(r, prop.ID, owner.ID)
	if err != nil {
		return web.Fail(err)
	}
	history, err := actions.GetOwnerBankHistory(r, prop.ID, owner.ID)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Owner/Bank", inertia.Props{
		"bank":      bank,
		"history":   history,
		"updateUrl": "/owner/" + prop.Code + "/bank",
	})
}

func Update(r *web.Request) *web.Response {
	prop := appmiddleware.CurrentOwnerProperty(r)
	owner := appmiddleware.CurrentUnitOwner(r)
	form, err := r.Validate[OwnerBankForm]()
	if err != nil {
		return web.Fail(err)
	}
	_, err = actions.SaveUnitOwnerBankAccount(r, prop, models.CurrentUser(r), owner.ID, actions.BankAccountInput{
		BankName:      form.BankName,
		AccountName:   form.AccountName,
		AccountNumber: form.AccountNumber,
		SwiftCode:     form.SwiftCode,
	}, actions.BankUpdatedByOwner)
	if err != nil {
		switch {
		case errors.Is(err, actions.ErrBankNameRequired):
			return web.Invalid("bank_name", err.Error())
		case errors.Is(err, actions.ErrAccountNameRequired):
			return web.Invalid("account_name", err.Error())
		case errors.Is(err, actions.ErrAccountNumberInvalid):
			return web.Invalid("account_number", err.Error())
		case errors.Is(err, actions.ErrSwiftCodeInvalid):
			return web.Invalid("swift_code", err.Error())
		default:
			return web.Fail(err)
		}
	}
	inertia.Flash(r, "toast", "Bank details saved.")
	return web.Redirect("/owner/" + prop.Code + "/bank")
}
