package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var UnitType = factory.New(func(fake *factory.Faker) models.UnitType {
	return models.UnitType{
		Name:          "One-Bedroom Suite",
		MaxAdults:     2,
		BaseOccupancy: 2,
	}
}).For("property", Property)
