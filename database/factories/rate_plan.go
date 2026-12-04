package factories

import (
	"go.laravel.com/factory"
	"go.laravel.com/numeric"

	"app/models"
)

var RatePlan = factory.New(func(fake *factory.Faker) models.RatePlan {
	return models.RatePlan{
		Name:        "Standard Nightly Rate",
		NightlyRate: numeric.MustParse("300.00"),
		Active:      true,
	}
}).For("property", Property).For("unit_type", UnitType)
