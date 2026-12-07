package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

func DiscountFor(code models.TransactionCode) *factory.Factory[models.Discount] {
	return factory.New(func(_ *factory.Faker) models.Discount {
		return models.Discount{
			PropertyID: code.PropertyID, TransactionCodeID: code.ID, Type: models.DiscountOpen,
			AllowOverride: true, Scope: models.DiscountAllCharges, Position: 1, Active: true,
		}
	})
}
