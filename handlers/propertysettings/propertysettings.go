package propertysettings

import (
	"fmt"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	appmiddleware "app/middleware"
	"app/models"
	"app/services"
)

type UpdateProperty struct {
	Name          string  `json:"name"`
	City          *string `json:"city"`
	ContactEmail  *string `json:"contact_email" transform:"lowercase"`
	ContactPhone  *string `json:"contact_phone"`
	CheckInTime   string  `json:"check_in_time"`
	CheckOutTime  string  `json:"check_out_time"`
	WeekendNights string  `json:"weekend_nights"`
	DefaultLocale string  `json:"default_locale"`
}

func (f *UpdateProperty) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(200)),
		rule.Field(&f.City, rule.Max(100)),
		rule.Field(&f.ContactEmail, rule.Email, rule.Max(255)),
		rule.Field(&f.ContactPhone, rule.Max(40)),
		rule.Field(&f.CheckInTime, rule.Required, rule.Size(5)),
		rule.Field(&f.CheckOutTime, rule.Required, rule.Size(5)),
		rule.Field(&f.WeekendNights, rule.Required, rule.In("fri_sat", "sat_sun")),
		rule.Field(&f.DefaultLocale, rule.Required, rule.In("en", "ms")),
	)
}

func Edit(r *web.Request) *web.Response {
	prop := appmiddleware.CurrentProperty(r)
	if err := actions.SeedPropertyDefaults(r, prop); err != nil {
		return web.Fail(err)
	}

	setting, err := model.Query[models.PropertySetting]().WhereEq("property_id", prop.ID).First(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Settings/Property", inertia.Props{
		"property":              prop,
		"setting":               setting,
		"localeOptions":         models.LocaleOptions(),
		"weekendOptions":        models.WeekendNightOptions(),
		"updateUrl":             fmt.Sprintf("/p/%s/settings/property", prop.Code),
		"onlinePaymentsEnabled": services.From(r).CurlecConfigured(),
	})
}

func Update(r *web.Request) *web.Response {
	prop := appmiddleware.CurrentProperty(r)
	form, err := r.Validate[UpdateProperty]()
	if err != nil {
		return web.Fail(err)
	}

	err = actions.UpdatePropertyAndSettings(r, models.CurrentUser(r), prop, actions.UpdatePropertyInput{
		Name:          form.Name,
		City:          form.City,
		ContactEmail:  form.ContactEmail,
		ContactPhone:  form.ContactPhone,
		CheckInTime:   form.CheckInTime,
		CheckOutTime:  form.CheckOutTime,
		WeekendNights: models.WeekendNights(form.WeekendNights),
		DefaultLocale: models.Locale(form.DefaultLocale),
	})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Property settings saved.")
	return web.Redirect(fmt.Sprintf("/p/%s/settings/property", prop.Code))
}
