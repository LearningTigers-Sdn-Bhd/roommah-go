package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var CompanyRatePlan = factory.New(func(_ *factory.Faker) models.CompanyRatePlan {
	return models.CompanyRatePlan{AtDesk: true, InPortal: true}
})
