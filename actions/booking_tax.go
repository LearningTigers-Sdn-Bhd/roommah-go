package actions

import (
	"slices"

	"app/models"
)

func bookingTaxesForNationality(taxes []models.Tax, nationality, propertyCountry string) []models.Tax {
	if nationality != "" && nationality != propertyCountry {
		return taxes
	}
	return slices.DeleteFunc(taxes, func(tax models.Tax) bool { return tax.ForeignGuestsOnly })
}
