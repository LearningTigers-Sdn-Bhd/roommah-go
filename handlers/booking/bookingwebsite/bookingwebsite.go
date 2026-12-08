package bookingwebsite

import (
	"context"
	"errors"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/booking"
	"app/actions/operations"
	"app/guards"
	"app/models"
)

type SettingsForm struct {
	Title               string                 `json:"title"`
	Description         string                 `json:"description"`
	Template            models.BookingTemplate `json:"template"`
	HeroURL             string                 `json:"hero_url"`
	SEOTitle            string                 `json:"seo_title"`
	SEODescription      string                 `json:"seo_description"`
	DepositPercent      string                 `json:"deposit_percent"`
	CancellationDays    int                    `json:"cancellation_days"`
	CancellationPercent string                 `json:"cancellation_percent"`
}

func (f *SettingsForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Max(120)),
		rule.Field(&f.Description, rule.Max(3000)),
		rule.Field(&f.Template, rule.Required, rule.In(string(models.BookingClassic), string(models.BookingEditorial))),
		rule.Field(&f.HeroURL, rule.Max(2048)),
		rule.Field(&f.SEOTitle, rule.Max(70)),
		rule.Field(&f.SEODescription, rule.Max(160)),
		rule.Field(&f.CancellationDays, rule.Min(0), rule.Max(180)),
	)
}

func Edit(r *web.Request) *web.Response {
	prop := guards.CurrentProperty(r)
	settings, err := booking.LoadBookingWebsite(r, prop.ID)
	if err != nil {
		return web.Fail(err)
	}
	content, err := booking.LoadBookingContent(r, prop.ID, false)
	if err != nil {
		return web.Fail(err)
	}
	plans, err := model.Query[models.RatePlan]().
		WhereEq("property_id", prop.ID).WhereEq("company_access", models.RatePlanEveryone).
		WhereNull("archived_at").OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	unitTypes, err := db.Select[operations.CalendarOption](r, "select id, name from unit_types where property_id = ? and archived_at is null order by position, id", prop.ID)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Settings/BookingWebsite", inertia.Props{
		"settings": settings, "unitTypes": unitTypes,
		"content": content, "contentOptions": models.BookingContentOptions(), "plans": plans,
		"canManageAPI":      guards.HasPermission(r, models.PermBookingWebsiteAPI),
		"templates":         models.BookingTemplateOptions(),
		"base":              "/p/" + prop.Code + "/settings/booking-website",
		"site":              "/book/" + prop.Code,
		"canPublish":        guards.HasPermission(r, models.PermBookingWebsitePublish),
		"canSwitchPayments": guards.HasPermission(r, models.PermBookingWebsitePaymentMode),
	}).WithHeader("Cache-Control", "no-store")
}

func Update(r *web.Request) *web.Response {
	f, err := r.Validate[SettingsForm]()
	if err != nil {
		return web.Fail(err)
	}
	if f.HeroURL != "" && !booking.SafeBookingURL(f.HeroURL) {
		return web.Invalid("hero_url", "Enter an HTTPS image URL.")
	}
	deposit, err := percent(f.DepositPercent, true)
	if err != nil {
		return web.Invalid("deposit_percent", err.Error())
	}
	cancellation, err := percent(f.CancellationPercent, false)
	if err != nil {
		return web.Invalid("cancellation_percent", err.Error())
	}
	prop := guards.CurrentProperty(r)
	err = booking.UpdateBookingWebsite(r, prop, models.CurrentUser(r), "booking-website.settings-updated", func(_ context.Context, s *models.BookingWebsiteSetting) error {
		s.Title, s.Description, s.Template = f.Title, f.Description, f.Template
		s.HeroURL, s.SEOTitle, s.SEODescription = f.HeroURL, f.SEOTitle, f.SEODescription
		s.DepositPercent, s.CancellationDays, s.CancellationPercent = deposit, f.CancellationDays, cancellation
		return nil
	})
	if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Booking website settings saved.")
	return web.Back()
}

func percent(raw string, positive bool) (numeric.Decimal, error) {
	value, err := numeric.Parse(raw)
	if err != nil || value.Sign() < 0 || (positive && value.Sign() == 0) ||
		value.Cmp(numeric.FromInt(100)) > 0 || !value.Equal(value.Round(2)) {
		return numeric.Decimal{}, errors.New("Enter a percentage up to 100 with at most two decimal places.")
	}
	return value, nil
}
