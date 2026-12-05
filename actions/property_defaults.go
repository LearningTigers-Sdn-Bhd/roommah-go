package actions

import (
	"context"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

func SeedPropertyDefaults(ctx context.Context, prop *models.Property) error {
	if err := seedPropertySettings(ctx, prop); err != nil {
		return err
	}
	if err := SeedDefaultRoles(ctx, prop); err != nil {
		return err
	}
	if err := SeedBookingSources(ctx, prop); err != nil {
		return err
	}
	if err := SeedDefaultRegistrationTerms(ctx, prop); err != nil {
		return err
	}

	return SeedCatalogues(ctx, prop)
}

func EnsurePropertySettings(ctx context.Context, propertyID int64) (models.PropertySetting, error) {
	setting, err := model.Query[models.PropertySetting]().WhereEq("property_id", propertyID).First(ctx)
	if err == nil {
		return setting, nil
	}
	if !db.IsNotFound(err) {
		return models.PropertySetting{}, err
	}
	prop, err := model.Find[models.Property](ctx, propertyID)
	if err != nil {
		return models.PropertySetting{}, err
	}
	if err := seedPropertySettings(ctx, &prop); err != nil {
		return models.PropertySetting{}, err
	}
	return model.Query[models.PropertySetting]().WhereEq("property_id", propertyID).First(ctx)
}

func seedPropertySettings(ctx context.Context, prop *models.Property) error {
	_, err := model.Query[models.PropertySetting]().WhereEq("property_id", prop.ID).First(ctx)
	if err == nil {
		return nil
	}
	if !db.IsNotFound(err) {
		return err
	}

	tz := "UTC"
	if strings.EqualFold(prop.CountryCode, "MY") || prop.CountryCode == "" {
		tz = "Asia/Kuala_Lumpur"
	}

	setting := models.PropertySetting{
		PropertyID:                   prop.ID,
		TimeZone:                     tz,
		DefaultLocale:                models.LocaleEnglish,
		CheckInTime:                  "15:00",
		CheckOutTime:                 "11:00",
		AutoAssignUnits:              true,
		WeekendNights:                models.WeekendFriSat,
		AllowSupportAccess:           true,
		AllowSupportMoneyCorrections: true,
	}

	return model.Create(ctx, &setting)
}
