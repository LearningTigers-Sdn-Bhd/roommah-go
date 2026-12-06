package propertycountries

import (
	"errors"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions/core"
	"app/actions/onboarding"
	"app/guards"
	"app/models"
)

func Edit(r *web.Request) *web.Response {
	prop := guards.CurrentProperty(r)
	preview, err := onboarding.PreviewCountryChange(r, prop)
	if err != nil {
		return web.Fail(err)
	}
	setting, err := core.EnsurePropertySettings(r, prop.ID)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Settings/Country", inertia.Props{
		"property": prop, "timeZone": setting.TimeZone, "preview": preview,
	})
}

func Update(r *web.Request) *web.Response {
	prop := guards.CurrentProperty(r)
	form, err := r.Bind[onboarding.ChangeCountryInput]()
	if err != nil {
		return web.Fail(err)
	}
	err = onboarding.ChangePropertyCountry(r, prop.ID, models.CurrentUser(r), form)
	switch {
	case errors.Is(err, onboarding.ErrCountryLocked):
		return web.Abortf(403, "%s", err)
	case errors.Is(err, onboarding.ErrCountryConfirmation):
		return web.Invalid("confirm_country_change", err.Error())
	case errors.Is(err, onboarding.ErrInvalidPropertyCountry):
		return web.Invalid("country_code", err.Error())
	case errors.Is(err, onboarding.ErrInvalidPropertyCurrency):
		return web.Invalid("currency", err.Error())
	case errors.Is(err, onboarding.ErrInvalidPropertyTimeZone):
		return web.Invalid("time_zone", err.Error())
	case err != nil:
		return web.Fail(err)
	}
	return web.Redirect("/p/" + prop.Code + "/settings/country")
}
