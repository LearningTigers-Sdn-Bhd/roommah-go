package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var Guest = factory.New(func(fake *factory.Faker) models.Guest {
	email := fake.Unique().Email()
	return models.Guest{
		Name:  fake.Name(),
		Email: &email,
	}
}).For("property", Property)
