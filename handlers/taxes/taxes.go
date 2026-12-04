package taxes

import (
	"errors"
	"fmt"

	"go.laravel.com/inertia"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	appmiddleware "app/middleware"
	"app/models"
)

type StoreTax struct {
	Name              string          `json:"name"`
	Code              string          `json:"code" transform:"uppercase"`
	RateType          string          `json:"rate_type"`
	Rate              numeric.Decimal `json:"rate"`
	IsInclusive       bool            `json:"is_inclusive"`
	ForeignGuestsOnly bool            `json:"foreign_guests_only"`
	CollectAtCheckIn  bool            `json:"collect_at_check_in"`
	CanBeWaived       bool            `json:"can_be_waived"`
	Enabled           bool            `json:"enabled"`
}

func (f *StoreTax) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(120)),
		rule.Field(&f.Code, rule.Required, rule.Max(20)),
		rule.Field(&f.RateType, rule.Required, rule.In("percent", "flat")),
		rule.Field(&f.Rate, rule.Required),
	)
}

type UpdateTax struct {
	Enabled bool `json:"enabled"`
}

func Store(r *web.Request) *web.Response {
	prop := appmiddleware.CurrentProperty(r)
	form, err := r.Validate[StoreTax]()
	if err != nil {
		return web.Fail(err)
	}

	tax, err := actions.CreateTax(r, prop, models.CurrentUser(r), actions.TaxInput{
		Name:              form.Name,
		Code:              form.Code,
		RateType:          models.TaxRateType(form.RateType),
		Rate:              form.Rate,
		IsInclusive:       form.IsInclusive,
		ForeignGuestsOnly: form.ForeignGuestsOnly,
		CollectAtCheckIn:  form.CollectAtCheckIn,
		CanBeWaived:       form.CanBeWaived,
		Enabled:           form.Enabled,
	})
	if err != nil {
		if errors.Is(err, actions.ErrDuplicateCode) {
			return web.Invalid("code", err.Error())
		}
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", fmt.Sprintf("Tax %s created.", tax.Name))
	return web.Redirect(fmt.Sprintf("/p/%s/settings/catalogues", prop.Code))
}

func Update(r *web.Request) *web.Response {
	prop := appmiddleware.CurrentProperty(r)
	taxID, err := r.PathInt("tax")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Bind[UpdateTax]()
	if err != nil {
		return web.Fail(err)
	}

	if _, err := actions.SetTaxEnabled(r, prop, models.CurrentUser(r), taxID, form.Enabled); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Tax updated.")
	return web.Redirect(fmt.Sprintf("/p/%s/settings/catalogues", prop.Code))
}
