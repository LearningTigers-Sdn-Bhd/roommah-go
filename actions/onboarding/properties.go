package onboarding

import (
	"context"
	"errors"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions/core"
	"app/actions/ledger"
	"app/models"
)

var (
	ErrPropertyAlreadySuspended = errors.New("property is already suspended")
	ErrPropertyNotSuspended     = errors.New("property is not suspended")
)

type CreatePropertyInput = ledger.CreatePropertyInput

type UpdatePropertyInput struct {
	PropertyType        *models.PropertyType
	AddressLine1        *string
	TimeZone            *string
	AutoAssignUnits     *bool
	MissedArrivalPolicy *models.MissedArrivalPolicy
	Name                string
	City                *string
	ContactEmail        *string
	ContactPhone        *string
	CheckInTime         string
	CheckOutTime        string
	WeekendNights       models.WeekendNights
	DefaultLocale       models.Locale
}

func CreateProperty(ctx context.Context, actor *models.User, input CreatePropertyInput) (models.Property, error) {
	return ledger.CreateProperty(ctx, actor, input)
}

func SuspendProperty(ctx context.Context, actor *models.User, prop *models.Property) (models.Property, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (models.Property, error) {
		locked, err := db.SelectOne[models.Property](ctx, "select * from properties where id = ? for update", prop.ID)
		if err != nil {
			return models.Property{}, err
		}
		if locked.Status == models.PropertySuspended {
			return models.Property{}, ErrPropertyAlreadySuspended
		}

		prev := locked.Status
		now := date.Now(ctx)
		locked.SuspendedFromStatus = &prev
		locked.SuspendedAt = &now
		locked.Status = models.PropertySuspended
		if err := model.Save(ctx, &locked); err != nil {
			return models.Property{}, err
		}

		err = core.LogActivity(ctx, new(locked.ID), actor, "property.suspended", "property", locked.ID, map[string]any{
			"from": prev,
			"to":   locked.Status,
		})
		return locked, err
	})
}

func ReactivateProperty(ctx context.Context, actor *models.User, prop *models.Property) (models.Property, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (models.Property, error) {
		locked, err := db.SelectOne[models.Property](ctx, "select * from properties where id = ? for update", prop.ID)
		if err != nil {
			return models.Property{}, err
		}
		if locked.Status != models.PropertySuspended {
			return models.Property{}, ErrPropertyNotSuspended
		}

		target := models.PropertyOnboarding
		if locked.SuspendedFromStatus != nil {
			target = *locked.SuspendedFromStatus
		}
		locked.Status = target
		locked.SuspendedAt = nil
		locked.SuspendedFromStatus = nil
		if err := model.Save(ctx, &locked); err != nil {
			return models.Property{}, err
		}

		err = core.LogActivity(ctx, new(locked.ID), actor, "property.reactivated", "property", locked.ID, map[string]any{
			"from": models.PropertySuspended,
			"to":   target,
		})
		return locked, err
	})
}

func UpdatePropertyAndSettings(ctx context.Context, actor *models.User, prop *models.Property, input UpdatePropertyInput) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := core.SeedPropertySettings(ctx, prop); err != nil {
			return err
		}

		locked, err := db.SelectOne[models.Property](ctx, "select * from properties where id = ? for update", prop.ID)
		if err != nil {
			return err
		}
		setting, err := db.SelectOne[models.PropertySetting](ctx, "select * from property_settings where property_id = ? for update", prop.ID)
		if err != nil {
			return err
		}

		locked.Name = strings.TrimSpace(input.Name)
		if input.PropertyType != nil {
			locked.PropertyType = input.PropertyType
		}
		if input.AddressLine1 != nil {
			locked.AddressLine1 = core.TrimOptional(input.AddressLine1)
		}
		if input.TimeZone != nil && locked.Status.IsSetup() {
			setting.TimeZone = *input.TimeZone
		}
		locked.City = core.TrimOptional(input.City)
		locked.ContactEmail = core.TrimOptional(input.ContactEmail)
		locked.ContactPhone = core.TrimOptional(input.ContactPhone)
		if err := model.Save(ctx, &locked); err != nil {
			return err
		}

		setting.CheckInTime = input.CheckInTime
		setting.CheckOutTime = input.CheckOutTime
		setting.WeekendNights = input.WeekendNights
		setting.DefaultLocale = input.DefaultLocale
		if input.AutoAssignUnits != nil {
			setting.AutoAssignUnits = *input.AutoAssignUnits
		}
		if input.MissedArrivalPolicy != nil {
			setting.MissedArrivalPolicy = *input.MissedArrivalPolicy
		}
		if err := model.Save(ctx, &setting); err != nil {
			return err
		}

		return core.LogActivity(ctx, new(locked.ID), actor, "property.updated", "property", locked.ID, map[string]any{
			"name": locked.Name,
		})
	})
}
