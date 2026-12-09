package aiassistantcaps

import (
	"errors"

	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/aiassistant"
	"app/guards"
	"app/models"
)

type CapForm struct {
	CapUSD *string `json:"cap_usd"`
}

func (f *CapForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.CapUSD, rule.Max(20)))
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[CapForm]()
	if err != nil {
		return web.Fail(err)
	}
	raw := ""
	if form.CapUSD != nil {
		raw = *form.CapUSD
	}
	capMicros, err := aiassistant.CapToMicros(raw)
	if errors.Is(err, aiassistant.ErrInvalidCap) {
		return web.Invalid("cap_usd", err.Error())
	}
	if err != nil {
		return web.Fail(err)
	}

	prop := guards.CurrentProperty(r)
	if _, err := aiassistant.SetMonthlyCap(r, models.CurrentUser(r), prop, capMicros); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Monthly cap saved.")
	return web.Back()
}
