package factories

import (
	"fmt"

	"go.laravel.com/factory"
	"go.laravel.com/numeric"

	"app/models"
)

var Tax = factory.New(func(fake *factory.Faker) models.Tax {
	return models.Tax{
		Name:        "Service Tax 8%",
		Code:        fmt.Sprintf("SST%d", fake.Unique().Number(1, 999)),
		RateType:    models.TaxRatePercent,
		Rate:        numeric.MustParse("8.00"),
		IsInclusive: false,
		Enabled:     true,
	}
}).For("property", Property)
