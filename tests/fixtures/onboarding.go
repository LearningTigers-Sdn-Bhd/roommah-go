package fixtures

import (
	"go.laravel.com/factory"
	"go.laravel.com/laraveltest"

	"app/database/factories"
	"app/models"
)

func SetupProperty(client *laraveltest.Client, status models.PropertyStatus) models.Property {
	return client.Create(factories.Property.State(func(_ *factory.Faker, prop *models.Property) { prop.Status = status }))
}
