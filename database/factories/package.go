package factories

import (
	"go.laravel.com/date"
	"go.laravel.com/factory"
	"go.laravel.com/numeric"

	"app/models"
)

var RatePlanInclusion = factory.New(func(_ *factory.Faker) models.RatePlanInclusion {
	return models.RatePlanInclusion{
		ChargingUnit:    models.ChargingPerGuestNight,
		Quantity:        1,
		AllocatedAmount: numeric.MustParse("25.00"),
		StartsOn:        models.InclusionStartDayAfterArrival,
		EndsOn:          models.InclusionEndDepartureDay,
		Position:        0,
	}
}).For("property", Property).For("rate_plan", RatePlan)

var PackagePrice = factory.New(func(_ *factory.Faker) models.PackagePrice {
	return models.PackagePrice{
		ArrivalFrom: date.Date{Year: 2026, Month: 6, Day: 1},
		ArrivalTo:   date.Date{Year: 2026, Month: 6, Day: 30},
		Amount:      numeric.MustParse("600.00"),
	}
}).For("property", Property).For("rate_plan", RatePlan)
