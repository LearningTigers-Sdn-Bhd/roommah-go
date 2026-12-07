package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var MarketSegment = factory.New(func(fake *factory.Faker) models.MarketSegment {
	return models.MarketSegment{Name: fake.Company(), Active: true}
}).For("property", Property)
