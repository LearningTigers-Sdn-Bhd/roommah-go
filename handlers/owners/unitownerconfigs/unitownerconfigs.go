package unitownerconfigs

import (
	"errors"

	"go.laravel.com/inertia"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/owners"
	"app/guards"
	"app/models"
)

type UpdateConfigForm struct {
	ShowAmounts                 bool            `json:"unit_owner_show_amounts"`
	RevenueBase                 string          `json:"owner_revenue_base"`
	DefaultManagementFeePercent numeric.Decimal `json:"owner_default_management_fee_percent"`
}

func (f *UpdateConfigForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.RevenueBase, rule.Required, rule.In("before_ota", "after_ota")),
	)
}

func Edit(r *web.Request) *web.Response {
	prop := guards.CurrentProperty(r)
	cfg, err := owners.LoadUnitOwnerConfiguration(r, prop)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Settings/UnitOwnerConfiguration", inertia.Props{
		"config":    cfg,
		"canManage": guards.HasPermission(r, models.PermUnitOwnersManage),
		"baseUrl":   "/p/" + prop.Code + "/settings/unit-owners",
	})
}

func Update(r *web.Request) *web.Response {
	prop := guards.CurrentProperty(r)
	form, err := r.Validate[UpdateConfigForm]()
	if err != nil {
		return web.Fail(err)
	}
	_, err = owners.UpdateUnitOwnerConfig(r, prop, models.CurrentUser(r), owners.UnitOwnerConfigInput{
		ShowAmounts:             form.ShowAmounts,
		RevenueBase:             models.OwnerRevenueBase(form.RevenueBase),
		DefaultManagementFeePct: form.DefaultManagementFeePercent,
	})
	if err != nil {
		if errors.Is(err, owners.ErrPercentOutOfRange) {
			return web.Invalid("owner_default_management_fee_percent", err.Error())
		}
		if errors.Is(err, owners.ErrRevenueBaseInvalid) {
			return web.Invalid("owner_revenue_base", err.Error())
		}
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Owner statement settings saved.")
	return web.Redirect("/p/" + prop.Code + "/settings/unit-owners/configuration")
}
