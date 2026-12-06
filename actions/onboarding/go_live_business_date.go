package onboarding

import (
	"context"
	"fmt"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions/ledger"
	"app/models"
)

func approveGoLive(ctx context.Context, prop *models.Property, review *models.GoLiveReview) error {
	if err := ensureGoLiveReadiness(ctx, prop); err != nil {
		return err
	}
	today, err := CurrentPropertyLocalDate(ctx, prop.ID)
	if err != nil {
		return err
	}
	if err := openProperty(ctx, prop, today); err != nil {
		return err
	}
	review.OpeningDate = &today
	return nil
}

func OpenProvisionedProperty(ctx context.Context, propertyID int64, openingDate date.Date) (models.Property, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (models.Property, error) {
		prop, err := db.SelectOne[models.Property](ctx, "select * from properties where id=? and status='onboarding' for update", propertyID)
		if err != nil {
			return models.Property{}, err
		}
		if err := openProperty(ctx, &prop, openingDate); err != nil {
			return models.Property{}, err
		}
		prop.Status = models.PropertyLive
		if err := model.Save(ctx, &prop); err != nil {
			return models.Property{}, err
		}
		return prop, nil
	})
}

func openProperty(ctx context.Context, prop *models.Property, openingDate date.Date) error {
	if err := openGoLiveBusinessDate(ctx, prop, openingDate); err != nil {
		return err
	}
	prop.BusinessDate = openingDate
	prop.WentLiveAt = new(date.Now(ctx))
	return nil
}

func CurrentPropertyLocalDate(ctx context.Context, propertyID int64) (date.Date, error) {
	loc, err := OnboardingPropertyLocation(ctx, propertyID)
	if err != nil {
		return date.Date{}, err
	}
	return date.TodayIn(ctx, loc), nil
}

func OnboardingPropertyLocation(ctx context.Context, propertyID int64) (*time.Location, error) {
	setting, err := model.Query[models.PropertySetting]().WhereEq("property_id", propertyID).First(ctx)
	if db.IsNotFound(err) {
		return time.LoadLocation("Asia/Kuala_Lumpur")
	}
	if err != nil {
		return nil, err
	}
	loc, err := time.LoadLocation(setting.TimeZone)
	if err != nil {
		return nil, fmt.Errorf("load property time zone: %w", err)
	}
	return loc, nil
}

func openGoLiveBusinessDate(ctx context.Context, prop *models.Property, today date.Date) error {
	current, err := db.SelectOne[models.BusinessDate](ctx, `
		select * from business_dates where property_id = ? and status in ('open', 'auditing') for update
	`, prop.ID)
	if db.IsNotFound(err) {
		if err := ledger.EnsureBusinessDateOpen(ctx, prop.ID, today); err != nil {
			return err
		}
		return model.Create(ctx, &models.BusinessDate{
			PropertyID: prop.ID, Date: today, Status: models.BusinessDateOpen, OpenedAt: date.Now(ctx),
		})
	}
	if err != nil {
		return err
	}
	if current.Status != models.BusinessDateOpen {
		return ErrGoLiveDateConflict
	}
	if current.Date == today {
		return nil
	}

	history, err := db.SelectOne[bool](ctx, `select
		exists(select 1 from business_dates where property_id = ? and status = 'closed') or
		exists(select 1 from night_audits where property_id = ?) or
		exists(select 1 from stays where property_id = ?) or
		exists(select 1 from folio_lines where property_id = ?)
	`, prop.ID, prop.ID, prop.ID, prop.ID)
	if err != nil {
		return err
	}
	if history {
		return ErrGoLiveDateConflict
	}
	// Older setup properties may have an empty opening date from the foundation migration.
	current.Date = today
	current.OpenedAt = date.Now(ctx)
	return model.Save(ctx, &current)
}
