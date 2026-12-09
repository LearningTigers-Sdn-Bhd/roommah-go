package factories

import (
	"go.laravel.com/crypt"
	"go.laravel.com/factory"

	"app/models"
)

var WebhookEndpoint = factory.New(func(f *factory.Faker) models.WebhookEndpoint {
	return models.WebhookEndpoint{
		Name: "Automation receiver", URL: "https://8.8.8.8/hooks", IsActive: true,
		Secret: crypt.NewEncrypted("whsec_" + f.Unique().Email()),
	}
})
