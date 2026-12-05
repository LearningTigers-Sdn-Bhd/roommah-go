package admincommissionrates

import (
	"errors"

	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/commissions"
	"app/models"
)

const path = "/admin/settings/commissions"

type rateForm struct {
	Service       models.CommissionService `json:"service"`
	Rate          string                   `json:"rate"`
	EffectiveFrom string                   `json:"effective_from"`
}

func (f *rateForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Service, rule.Required), rule.Field(&f.Rate, rule.Required),
		rule.Field(&f.EffectiveFrom, rule.Required))
}

func Index(r *web.Request) *web.Response {
	rates, err := model.Query[models.CommissionRate]().OrderByDesc("effective_from").OrderBy("service").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Commissions/Rates", inertia.Props{"rates": rates, "action": path})
}

func Store(r *web.Request) *web.Response {
	f, err := r.Validate[rateForm]()
	if err != nil {
		return web.Fail(err)
	}
	rate, err := numeric.Parse(f.Rate)
	if err != nil {
		return web.Invalid("rate", "Enter a valid decimal rate.")
	}
	effective, err := date.Parse(f.EffectiveFrom)
	if err != nil {
		return web.Invalid("effective_from", "Enter an effective date.")
	}
	err = commissions.SetRate(r, models.CurrentUser(r), f.Service, effective, rate)
	if errors.Is(err, commissions.ErrInvalidRate) {
		return web.Invalid("rate", err.Error())
	}
	if err != nil {
		return web.Fail(err)
	}
	return web.Redirect(path)
}
