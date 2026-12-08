package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var Company = factory.New(func(fake *factory.Faker) models.Company {
	return models.Company{
		Name:                   fake.Company(),
		Type:                   models.CompanyCorporate,
		Status:                 models.CompanyActive,
		DirectBillEnabled:      true,
		PaymentScheduleEnabled: true,
	}
}).For("property", Property)
