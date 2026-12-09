package onboarding

import (
	"context"
	"errors"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"golang.org/x/text/currency"
	"golang.org/x/text/language"

	"app/actions/core"
	"app/actions/ledger"
	"app/models"
)

var (
	ErrCountryLocked           = errors.New("change the country before requesting go-live and before recording bookings or balances")
	ErrCountryConfirmation     = errors.New("confirm the country change and the listed setup reset")
	ErrInvalidPropertyCountry  = errors.New("enter a valid two-letter country code")
	ErrInvalidPropertyCurrency = errors.New("choose a valid currency with no more than two decimal places")
	ErrInvalidPropertyTimeZone = errors.New("choose a valid IANA time zone")
)

type ChangeCountryInput struct {
	Country  string `json:"country_code"`
	Currency string `json:"currency"`
	TimeZone string `json:"time_zone"`
	Confirm  bool   `json:"confirm_country_change"`
}

type CountryChangePreview struct {
	Started        bool `json:"started"`
	Locked         bool `json:"locked"`
	Taxes          int  `json:"taxes"`
	PaymentMethods int  `json:"payment_methods"`
	ChargeItems    int  `json:"charge_items"`
	RatePlans      int  `json:"rate_plans"`
	RateOverrides  int  `json:"rate_overrides"`
	Terms          int  `json:"terms"`
}

func PreviewCountryChange(ctx context.Context, p *models.Property) (CountryChangePreview, error) {
	preview, err := db.SelectOne[CountryChangePreview](ctx, `
		with scoped as (select ?::bigint id)
		select
			exists(select 1 from unit_types a where a.property_id=s.id)
			or exists(select 1 from property_onboarding_steps o where o.property_id=s.id and o.step not in ('basics','payment-methods') and not o.skipped)
			or exists(select 1 from transaction_codes t where t.property_id=s.id and not t.is_system)
			or exists(select 1 from taxes t where t.property_id=s.id and t.enabled) as started,
			exists(select 1 from stays a where a.property_id=s.id)
			or exists(select 1 from business_dates b where b.property_id=s.id and b.status<>'open')
			or exists(select 1 from property_costs c where c.property_id=s.id)
			or exists(select 1 from owner_statements o where o.property_id=s.id) as locked,
			(select count(*) from taxes t where t.property_id=s.id) taxes,
			(select count(*) from payment_methods p where p.property_id=s.id) payment_methods,
			(select count(*) from charge_items c where c.property_id=s.id) charge_items,
			(select count(*) from rate_plans r where r.property_id=s.id) rate_plans,
			(select count(*) from daily_rates d where d.property_id=s.id and d.amount is not null) rate_overrides,
			(select count(*) from registration_card_terms t where t.property_id=s.id) terms
		from scoped s
	`, p.ID)
	preview.Locked = preview.Locked || (p.Status != models.PropertyOnboarding && p.Status != models.PropertyRejected) || p.WentLiveAt != nil
	return preview, err
}

func ChangePropertyCountry(ctx context.Context, propertyID int64, actor *models.User, input ChangeCountryInput) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		prop, err := db.SelectOne[models.Property](ctx, "select * from properties where id=? for update", propertyID)
		if err != nil {
			return err
		}
		preview, err := PreviewCountryChange(ctx, &prop)
		if err != nil {
			return err
		}
		if preview.Locked {
			return ErrCountryLocked
		}
		setting, err := core.EnsurePropertySettings(ctx, prop.ID)
		if err != nil {
			return err
		}
		if err := fillCountryDefaults(&prop, &setting, &input); err != nil {
			return err
		}
		return applyCountryChange(ctx, &prop, &setting, actor, input, preview)
	})
}

func applyCountryChange(ctx context.Context, p *models.Property, s *models.PropertySetting, actor *models.User, input ChangeCountryInput, preview CountryChangePreview) error {
	countryChanged := p.CountryCode != input.Country
	if countryChanged && preview.Started && !input.Confirm {
		return ErrCountryConfirmation
	}
	before := map[string]any{"country": p.CountryCode, "currency": p.Currency, "time_zone": s.TimeZone}
	if !countryChanged && p.Currency == input.Currency && s.TimeZone == input.TimeZone {
		return nil
	}
	if countryChanged {
		if err := resetCountryBoundSetup(ctx, p.ID); err != nil {
			return err
		}
	}
	values := db.Values{"time_zone": input.TimeZone}
	if countryChanged {
		values["default_locale"] = models.LocaleEnglish
	}
	p.CountryCode, p.Currency = input.Country, input.Currency
	if err := model.Save(ctx, p); err != nil {
		return err
	}
	if err := model.Update(ctx, s, values); err != nil {
		return err
	}
	if countryChanged {
		if err := ledger.SeedPropertyDefaults(ctx, p); err != nil {
			return err
		}
	}
	return core.LogActivity(ctx, &p.ID, actor, "property.country-updated", "property", p.ID, map[string]any{
		"before": before, "after": map[string]any{"country": p.CountryCode, "currency": p.Currency, "time_zone": s.TimeZone},
	})
}

func fillCountryDefaults(p *models.Property, s *models.PropertySetting, input *ChangeCountryInput) error {
	region, err := language.ParseRegion(strings.ToUpper(strings.TrimSpace(input.Country)))
	if err != nil || !region.IsCountry() {
		return ErrInvalidPropertyCountry
	}
	input.Country = region.String()
	input.Currency = strings.ToUpper(strings.TrimSpace(input.Currency))
	if input.Currency == "" {
		input.Currency = p.Currency
		if p.CountryCode != input.Country {
			unit, ok := currency.FromRegion(region)
			input.Currency = "USD"
			if ok {
				input.Currency = unit.String()
			}
		}
	}
	unit, err := currency.ParseISO(input.Currency)
	digits, _ := currency.Standard.Rounding(unit)
	if err != nil || digits > 2 || input.Currency == "XXX" || (input.Country == "MY" && input.Currency != "MYR") {
		return ErrInvalidPropertyCurrency
	}
	input.TimeZone = strings.TrimSpace(input.TimeZone)
	if input.TimeZone == "" {
		input.TimeZone = s.TimeZone
		if p.CountryCode != input.Country {
			input.TimeZone = countryTimeZone(input.Country)
		}
	}
	if _, err := time.LoadLocation(input.TimeZone); err != nil || input.TimeZone == "Local" {
		return ErrInvalidPropertyTimeZone
	}
	return nil
}
