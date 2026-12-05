package commissions

import (
	"context"
	"errors"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/numeric"

	"app/actions/core"
	"app/models"
)

var ErrInvalidPeriod = errors.New("Choose a date on or after today and outside existing charging periods.")
var ErrClosedPeriod = errors.New("Only open periods can be stopped, and only future periods can be cancelled.")
var ErrInvalidRate = errors.New("Choose a rate from 0 to 100 with an unused future effective date.")

func malaysiaDate(at time.Time) date.Date {
	return date.Of(at.In(time.FixedZone("Malaysia", 8*60*60)))
}

func SetRate(ctx context.Context, actor *models.User, service models.CommissionService, starts date.Date, rate numeric.Decimal) error {
	if !service.Valid() || !starts.After(malaysiaDate(date.Now(ctx))) ||
		rate.Sign() < 0 || rate.Cmp(numeric.FromInt(100)) > 0 || !rate.Equal(rate.Round(2)) {
		return ErrInvalidRate
	}
	return db.Transaction(ctx, func(ctx context.Context) error {
		id, err := db.SelectOne[int64](ctx, `
            insert into commission_rates (service, effective_from, rate, created_by) values (?, ?, ?, ?)
            on conflict (service, effective_from) do nothing returning id
        `, service, starts, rate, actor.ID)
		if db.IsNotFound(err) {
			return ErrInvalidRate
		}
		if err != nil {
			return err
		}
		return core.LogActivity(ctx, nil, actor, "commission.rate_changed", "commission_rate", id,
			map[string]any{"service": service, "rate": rate, "effective_from": starts})
	})
}

func StartPeriod(ctx context.Context, propertyID int64, actor *models.User, service models.CommissionService, starts date.Date) error {
	if !service.Valid() || starts.Before(malaysiaDate(date.Now(ctx))) {
		return ErrInvalidPeriod
	}
	return db.Transaction(ctx, func(ctx context.Context) error {
		if _, err := lockPropertyTx(ctx, propertyID); err != nil {
			return err
		}
		overlaps, err := db.SelectOne[bool](ctx, `
            select exists (select 1 from property_commission_periods where property_id = ? and service = ?
                and cancelled_at is null and (ends_on is null or ends_on >= ?))
        `, propertyID, service, starts)
		if err != nil {
			return err
		}
		if overlaps {
			return ErrInvalidPeriod
		}
		id, err := db.SelectOne[int64](ctx, `
            insert into property_commission_periods (property_id, service, starts_on, created_by) values (?, ?, ?, ?) returning id
        `, propertyID, service, starts, actor.ID)
		if err != nil {
			return err
		}
		return core.LogActivity(ctx, &propertyID, actor, "commission.period_started", "property_commission_period", id,
			map[string]any{"service": service, "starts_on": starts})
	})
}

func EndPeriod(ctx context.Context, propertyID, periodID int64, actor *models.User, end *date.Date) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if _, err := lockPropertyTx(ctx, propertyID); err != nil {
			return err
		}
		period, err := db.SelectOne[models.PropertyCommissionPeriod](ctx,
			"select * from property_commission_periods where property_id = ? and id = ?", propertyID, periodID)
		if err != nil {
			return err
		}
		today := malaysiaDate(date.Now(ctx))
		if period.CancelledAt != nil || (end != nil && period.EndsOn != nil) ||
			(end == nil && !period.StartsOn.After(today)) {
			return ErrClosedPeriod
		}
		if end != nil && (end.Before(today) || end.Before(period.StartsOn)) {
			return ErrInvalidPeriod
		}
		event := "commission.period_stopped"
		var cancelled *time.Time
		if end == nil {
			event, cancelled = "commission.period_cancelled", new(date.Now(ctx))
		}
		if _, err := db.Exec(ctx, "update property_commission_periods set ends_on = ?, cancelled_at = ? where property_id = ? and id = ?",
			end, cancelled, propertyID, periodID); err != nil {
			return err
		}
		return core.LogActivity(ctx, &propertyID, actor, event, "property_commission_period", periodID,
			map[string]any{"ends_on": end})
	})
}
