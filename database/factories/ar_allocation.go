package factories

import (
	"go.laravel.com/factory"
	"go.laravel.com/numeric"

	"app/models"
)

var ArAllocation = factory.New(func(*factory.Faker) models.ArAllocation {
	return models.ArAllocation{Amount: numeric.MustParse("100.00")}
})
