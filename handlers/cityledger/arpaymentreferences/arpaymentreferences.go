package arpaymentreferences

import (
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/access"
	"app/actions/ledger"
	"app/guards"
)

type referenceForm struct {
	Reference string `json:"reference"`
}

func (f *referenceForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Reference, rule.Max(100)))
}

func Store(r *web.Request) *web.Response {
	company, err := r.PathInt("company")
	if err != nil {
		return web.Fail(err)
	}
	prop := guards.CurrentProperty(r)
	if _, err := access.FindCompany(r, prop.ID, company); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[referenceForm]()
	if err != nil {
		return web.Fail(err)
	}
	warning, err := ledger.ArPaymentReferenceWarning(r, prop.ID, company, form.Reference)
	if err != nil {
		return web.Fail(err)
	}
	var value *string
	if warning != "" {
		value = &warning
	}
	return web.JSON(map[string]*string{"warning": value}).WithHeader("Cache-Control", "private, no-store")
}
