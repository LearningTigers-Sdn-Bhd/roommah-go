package factories

import (
	"fmt"

	"go.laravel.com/factory"

	"app/models"
)

var UnitType = factory.New(func(fake *factory.Faker) models.UnitType {
	return models.UnitType{
		Name:          fmt.Sprintf("One-Bedroom Suite %d", fake.Unique().Number(1, 9999)),
		MaxAdults:     2,
		BaseOccupancy: 2,
	}
}).For("property", Property)
