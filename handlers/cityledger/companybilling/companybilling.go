package companybilling

import (
	"errors"
	"fmt"
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/access"
	"app/actions/core"
	"app/guards"
	"app/models"
)

type billingForm struct {
	BRN                   *string `json:"brn"`
	TIN                   *string `json:"tin"`
	SSTRegistrationNumber *string `json:"sst_registration_number"`
	BillingAddressLine1   *string `json:"billing_address_line1"`
	BillingAddressLine2   *string `json:"billing_address_line2"`
	BillingCity           *string `json:"billing_city"`
	BillingStateCode      *string `json:"billing_state_code"`
	BillingPostalCode     *string `json:"billing_postal_code"`
	BillingCountryCode    *string `json:"billing_country_code"`
}

func (f *billingForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.BRN, rule.Max(60)),
		rule.Field(&f.TIN, rule.Max(60)),
		rule.Field(&f.SSTRegistrationNumber, rule.Max(60)),
		rule.Field(&f.BillingAddressLine1, rule.Max(200)),
		rule.Field(&f.BillingAddressLine2, rule.Max(200)),
		rule.Field(&f.BillingCity, rule.Max(100)),
		rule.Field(&f.BillingStateCode, rule.Max(60)),
		rule.Field(&f.BillingPostalCode, rule.Max(20)),
		rule.Field(&f.BillingCountryCode, rule.Max(100)),
	)
}

func Update(r *web.Request) *web.Response {
	id, err := r.PathInt("company")
	if err != nil || id <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	form, err := r.Validate[billingForm]()
	if err != nil {
		return web.Fail(err)
	}
	prop := guards.CurrentProperty(r)
	redirect := fmt.Sprintf("/p/%s/finance/city-ledger/companies/%d", prop.Code, id)
	_, _, err = access.UpdateCompanyBilling(r, prop, models.CurrentUser(r), id, access.CompanyBillingInput{
		BRN: form.BRN, TIN: form.TIN, SSTRegistrationNumber: form.SSTRegistrationNumber,
		BillingAddressLine1: form.BillingAddressLine1, BillingAddressLine2: form.BillingAddressLine2,
		BillingCity: form.BillingCity, BillingStateCode: form.BillingStateCode,
		BillingPostalCode: form.BillingPostalCode, BillingCountryCode: form.BillingCountryCode,
	})
	switch {
	case db.IsNotFound(err):
		return web.Abort(http.StatusNotFound)
	case errors.Is(err, access.ErrCompanyManagedBilling):
		inertia.Flash(r, "toast", err.Error())
		return web.Redirect(redirect)
	case errors.Is(err, core.ErrInvalidCountry):
		return web.Invalid("billing_country_code", err.Error())
	case err != nil:
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Tax numbers and billing address saved.")
	return web.Redirect(redirect)
}
