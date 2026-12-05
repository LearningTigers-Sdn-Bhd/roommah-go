package actions

import (
	"context"
	"slices"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

func taxesForStay(ctx context.Context, prop *models.Property, stay models.Stay) ([]models.Tax, error) {
	taxes, err := loadEnabledTaxes(ctx, prop.ID)
	if err != nil || !slices.ContainsFunc(taxes, func(tax models.Tax) bool { return tax.ForeignGuestsOnly }) {
		return taxes, err
	}
	foreign, err := db.SelectOne[bool](ctx, "select foreign_guest from booking_holds where property_id = ? and stay_id = ?", prop.ID, stay.ID)
	if db.IsNotFound(err) {
		return taxes, nil
	}
	if err != nil || foreign {
		return taxes, err
	}
	return slices.DeleteFunc(taxes, func(tax models.Tax) bool { return tax.ForeignGuestsOnly }), nil
}

func loadEnabledTaxes(ctx context.Context, propertyID int64) ([]models.Tax, error) {
	return model.Query[models.Tax]().WhereEq("property_id", propertyID).
		WhereEq("enabled", true).OrderBy("id").Get(ctx)
}

func bookingTaxesForNationality(taxes []models.Tax, nationality, propertyCountry string) []models.Tax {
	if nationality != "" && nationality != propertyCountry {
		return taxes
	}
	return slices.DeleteFunc(taxes, func(tax models.Tax) bool { return tax.ForeignGuestsOnly })
}
