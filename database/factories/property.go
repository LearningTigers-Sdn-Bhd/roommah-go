package factories

import (
	"fmt"

	"go.laravel.com/date"
	"go.laravel.com/factory"

	"app/models"
)

var Property = factory.New(func(fake *factory.Faker) models.Property {
	return models.Property{
		Code:         fmt.Sprintf("RM%d", fake.Unique().Number(1101, 9999)),
		Name:         fake.Company(),
		Currency:     "MYR",
		BusinessDate: date.Date{Year: 2026, Month: 10, Day: 12},
	}
})
