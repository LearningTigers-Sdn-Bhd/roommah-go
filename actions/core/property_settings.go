package core

import (
	"context"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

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
	if err := SeedPropertySettings(ctx, &prop); err != nil {
		return models.PropertySetting{}, err
	}
	return model.Query[models.PropertySetting]().WhereEq("property_id", propertyID).First(ctx)
}

func SeedPropertySettings(ctx context.Context, prop *models.Property) error {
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
