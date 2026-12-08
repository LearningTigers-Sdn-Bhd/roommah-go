package staycompanies

import (
	"errors"
	"fmt"
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/ledger"
	"app/guards"
	"app/models"
)

type companyForm struct {
	CompanyID            *int64  `json:"company_id"`
	CreditOverrideReason *string `json:"credit_override_reason"`
}

func (f *companyForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.CreditOverrideReason, rule.Max(500)))
}

func Update(r *web.Request) *web.Response {
	id, err := r.PathInt("stay")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[companyForm]()
	if err != nil {
		return web.Fail(err)
	}
	prop := guards.CurrentProperty(r)
	err = ledger.UpdateStayCompany(r, prop, models.CurrentUser(r), id, form.CompanyID, form.CreditOverrideReason)
	return companyResponse(prop, err, "stays", id)
}

func UpdateGroup(r *web.Request) *web.Response {
	id, err := r.PathInt("group")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[companyForm]()
	if err != nil {
		return web.Fail(err)
	}
	prop := guards.CurrentProperty(r)
	err = ledger.UpdateStayGroupCompany(r, prop, models.CurrentUser(r), id, form.CompanyID, form.CreditOverrideReason)
	return companyResponse(prop, err, "stay-groups", id)
}

func companyResponse(prop *models.Property, err error, resource string, id int64) *web.Response {
	switch {
	case db.IsNotFound(err):
		return web.Abort(http.StatusNotFound)
	case errors.Is(err, ledger.ErrCreditLimitExceeded):
		return web.Invalid("credit_override_reason", err.Error())
	case errors.Is(err, ledger.ErrBookingCompany), errors.Is(err, ledger.ErrMasterHasPayments), errors.Is(err, ledger.ErrMasterHasArInvoice):
		return web.Invalid("company_id", err.Error())
	case err != nil:
		return web.Fail(err)
	default:
		return web.Redirect(fmt.Sprintf("/p/%s/%s/%d", prop.Code, resource, id))
	}
}
