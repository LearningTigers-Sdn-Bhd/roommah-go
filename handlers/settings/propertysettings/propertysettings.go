package propertysettings

import (
	"fmt"
	"time"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/core"
	"app/actions/ledger"
	"app/actions/onboarding"
	"app/guards"
	"app/models"
	"app/services"
)

type UpdateProperty struct {
	PropertyType  *models.PropertyType `json:"property_type"`
	AddressLine1  *string              `json:"address_line1"`
	TimeZone      *string              `json:"time_zone"`
	Name          string               `json:"name"`
	City          *string              `json:"city"`
	ContactEmail  *string              `json:"contact_email" transform:"lowercase"`
	ContactPhone  *string              `json:"contact_phone"`
	CheckInTime   string               `json:"check_in_time"`
	CheckOutTime  string               `json:"check_out_time"`
	WeekendNights string               `json:"weekend_nights"`
	DefaultLocale string               `json:"default_locale"`
}

func (f *UpdateProperty) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.PropertyType, rule.In("homestay", "serviced_apartment", "vacation_rental", "villa", "hotel")),
		rule.Field(&f.AddressLine1, rule.Max(255)),
		rule.Field(&f.TimeZone, rule.Max(64)),
		rule.Field(&f.Name, rule.Required, rule.Max(200)),
		rule.Field(&f.City, rule.Max(100)),
		rule.Field(&f.ContactEmail, rule.Email, rule.Max(255)),
		rule.Field(&f.ContactPhone, rule.Max(40)),
		rule.Field(&f.CheckInTime, rule.Required, rule.Regex("^([01][0-9]|2[0-3]):[0-5][0-9]$")),
		rule.Field(&f.CheckOutTime, rule.Required, rule.Regex("^([01][0-9]|2[0-3]):[0-5][0-9]$")),
		rule.Field(&f.WeekendNights, rule.Required, rule.In("fri_sat", "sat_sun")),
		rule.Field(&f.DefaultLocale, rule.Required, rule.In("en", "ms")),
	)
}

func Edit(r *web.Request) *web.Response {
	prop := guards.CurrentProperty(r)
	if err := ledger.SeedPropertyDefaults(r, prop); err != nil {
		return web.Fail(err)
	}

	setting, err := model.Query[models.PropertySetting]().WhereEq("property_id", prop.ID).First(r)
	if err != nil {
		return web.Fail(err)
	}
	role := guards.CurrentRole(r)

	return inertia.Render("Settings/Property", inertia.Props{
		"property":              prop,
		"setting":               setting,
		"propertyTypeOptions":   models.PropertyTypeOptions(),
		"canEditTimeZone":       prop.Status.IsSetup(),
		"canEditSupportMoney":   role != nil && role.IsOwner() && core.CurrentSupportSession(r) == nil,
		"isPropertyOwner":       role != nil && role.IsOwner(),
		"localeOptions":         models.LocaleOptions(),
		"weekendOptions":        models.WeekendNightOptions(),
		"updateUrl":             fmt.Sprintf("/p/%s/settings/property", prop.Code),
		"onlinePaymentsEnabled": services.From(r).CurlecConfigured(),
	})
}

func Update(r *web.Request) *web.Response {
	prop := guards.CurrentProperty(r)
	form, err := r.Validate[UpdateProperty]()
	if err != nil {
		return web.Fail(err)
	}

	if form.TimeZone != nil {
		if _, err := time.LoadLocation(*form.TimeZone); err != nil || *form.TimeZone == "" || *form.TimeZone == "Local" {
			return web.Invalid("time_zone", "Enter an IANA time zone such as Asia/Kuala_Lumpur or Asia/Kuching.")
		}
	}
	err = onboarding.UpdatePropertyAndSettings(r, models.CurrentUser(r), prop, onboarding.UpdatePropertyInput{
		Name:          form.Name,
		PropertyType:  form.PropertyType,
		AddressLine1:  form.AddressLine1,
		TimeZone:      form.TimeZone,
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
