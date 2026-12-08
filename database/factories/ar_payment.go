package factories

import (
	"fmt"

	"go.laravel.com/date"
	"go.laravel.com/factory"
	"go.laravel.com/numeric"

	"app/models"
)

var ArPayment = factory.New(func(fake *factory.Faker) models.ArPayment {
	key := fmt.Sprintf("ar-payment-%d", fake.Unique().Number(100001, 999999))
	return models.ArPayment{
		Amount: numeric.MustParse("500.00"), ReceivedOn: date.Date{Year: 2026, Month: 10, Day: 8},
		ReceiptNumber: new("RCP-" + key), IdempotencyKey: key,
	}
})
