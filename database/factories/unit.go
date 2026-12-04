package factories

import (
	"fmt"

	"go.laravel.com/factory"

	"app/models"
)

var Unit = factory.New(func(fake *factory.Faker) models.Unit {
	return models.Unit{
		Name:   fmt.Sprintf("A-%d", fake.Unique().Number(101, 999)),
		Status: models.UnitAvailable,
	}
}).For("property", Property).For("unit_type", UnitType)
