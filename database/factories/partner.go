package factories

import (
	"crypto/rand"

	"go.laravel.com/factory"

	"app/models"
)

var Partner = factory.New(func(f *factory.Faker) models.Partner {
	random := rand.Text()
	return models.Partner{
		Name:       "Rental Partner " + random[:6],
		CodePrefix: "RH",
		SignupCode: "K9TY37",
		Status:     models.PartnerActive,
	}
})
