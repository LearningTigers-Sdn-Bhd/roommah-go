package inventory

import (
	"context"
	"errors"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/numeric"

	"app/actions/core"
	"app/models"
)

var ErrDayUseRateSettings = errors.New("Set a minimum and maximum between 1 and 23 hours and, if used, a window long enough for the minimum.")

type DayUseRateSettings struct {
	MinHours  *int
	MaxHours  *int
	SoldFrom  string
	SoldUntil string
}

func applyDayUseRateSettings(plan *models.RatePlan, settings DayUseRateSettings) error {
	if plan.PricingBasis != models.PricingDayUse {
		return nil
	}
	if plan.IsComplimentary || settings.MinHours == nil || settings.MaxHours == nil ||
		*settings.MinHours < 1 || *settings.MaxHours > 23 || *settings.MaxHours < *settings.MinHours {
		return ErrDayUseRateSettings
	}
	plan.DayUseMinHours, plan.DayUseMaxHours = settings.MinHours, settings.MaxHours
	plan.DayUseFrom, plan.DayUseUntil = nil, nil
	if settings.SoldFrom == "" && settings.SoldUntil == "" {
		return nil
	}
	from, fromErr := ParseLocalClock(settings.SoldFrom)
	until, untilErr := ParseLocalClock(settings.SoldUntil)
	if fromErr != nil || untilErr != nil || until-from < *settings.MinHours*60 {
		return ErrDayUseRateSettings
	}
	plan.DayUseFrom, plan.DayUseUntil = &from, &until
	return nil
}

type HourPriceInput struct {
	UnitTypeID int64
	From       date.Date
	Until      date.Date
	Hours      int
	Amount     numeric.Decimal
	StopSell   bool
}

func SaveHourPrice(ctx context.Context, prop *models.Property, actor *models.User, planID int64, input HourPriceInput) error {
	if input.From.Before(prop.BusinessDate) || input.Until.Before(input.From) || input.From.DaysUntil(input.Until) > 366 {
		return ErrRateRangeInvalid
	}
	if !ValidDayUseAmount(input.Amount) {
		return ErrDayUseAmount
	}
	return db.Transaction(ctx, func(ctx context.Context) error {
		plan, err := lockRatePlan(ctx, prop.ID, planID)
		if err != nil {
			return err
		}
		if plan.IsArchived() || plan.PricingBasis != models.PricingDayUse {
			return ErrDayUsePlan
		}
		if input.Hours < *plan.DayUseMinHours || input.Hours > *plan.DayUseMaxHours {
			return ErrDayUseWindow
		}
		linked, err := IsPlanLinkedToUnitType(ctx, plan.ID, input.UnitTypeID)
		if err != nil {
			return err
		}
		if !linked {
			return ErrRateUnitTypeNotLinked
		}
		_, err = db.Exec(ctx, `
			with rates as (
				insert into daily_rates(property_id, unit_type_id, rate_plan_id, date, stop_sell, created_at, updated_at)
				select ?, ?, ?, d::date, ?, now(), now() from generate_series(?::date, ?::date, interval '1 day') d
				on conflict (unit_type_id, rate_plan_id, date) do update set stop_sell = excluded.stop_sell, updated_at = now()
				returning id
			)
			insert into rate_hour_prices(daily_rate_id, hours, amount)
			select id, ?, ? from rates
			on conflict (daily_rate_id, hours) do update set amount = excluded.amount
		`, prop.ID, input.UnitTypeID, planID, input.StopSell, input.From, input.Until, input.Hours, input.Amount.Round(2))
		if err != nil {
			return err
		}
		return core.LogActivity(ctx, &prop.ID, actor, "rates.day_use_price_updated", "rate_plan", planID, map[string]any{
			"unit_type_id": input.UnitTypeID, "from": input.From.String(), "until": input.Until.String(),
			"hours": input.Hours, "amount": input.Amount.String(), "stop_sell": input.StopSell,
		})
	})
}
