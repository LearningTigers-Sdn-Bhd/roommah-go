package factories

import (
	"fmt"

	"go.laravel.com/date"
	"go.laravel.com/factory"

	"app/models"
)

var Stay = factory.New(func(fake *factory.Faker) models.Stay {
	return models.Stay{
		Reference:     fmt.Sprintf("RM-%d", fake.Unique().Number(100001, 999999)),
		ArrivalDate:   date.Date{Year: 2026, Month: 10, Day: 12},
		DepartureDate: date.Date{Year: 2026, Month: 10, Day: 14},
		Adults:        2,
		Status:        models.StayConfirmed,
	}
}).For("property", Property).For("guest", Guest).For("unit_type", UnitType).For("unit", Unit).For("rate_plan", RatePlan)
