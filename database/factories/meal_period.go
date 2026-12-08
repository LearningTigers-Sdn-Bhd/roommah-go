package factories

import (
	"fmt"

	"go.laravel.com/factory"

	"app/models"
)

var MealPeriod = factory.New(func(fake *factory.Faker) models.MealPeriod {
	return models.MealPeriod{
		Name:     fmt.Sprintf("Meal %d", fake.Unique().Number(1, 99999)),
		StartsAt: "07:00",
		EndsAt:   "10:00",
		Active:   true,
	}
}).For("property", Property)
