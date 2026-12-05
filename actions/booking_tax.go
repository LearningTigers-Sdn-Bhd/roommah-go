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
	foreign, err := db.SelectOne[bool](ctx, `select h.foreign_guest from booking_holds h
		where h.property_id = ? and (h.stay_id = ? or exists(
			select 1 from booking_hold_units u
			where u.booking_hold_id = h.id and u.property_id = h.property_id and u.stay_id = ?))
	`, prop.ID, stay.ID, stay.ID)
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
