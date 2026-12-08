package factories

import (
	"fmt"

	"go.laravel.com/date"
	"go.laravel.com/factory"
	"go.laravel.com/numeric"

	"app/models"
)

var ArInvoice = factory.New(func(fake *factory.Faker) models.ArInvoice {
	issued := date.Date{Year: 2026, Month: 10, Day: 12}
	return models.ArInvoice{Type: models.ArInvoiceSale, Status: models.ArInvoiceOpen,
		Number: fmt.Sprintf("INV-%d", fake.Unique().Number(100001, 999999)), IssuedOn: issued, DueOn: new(issued.AddDays(30)),
		Amount: numeric.MustParse("500.00")}
})
