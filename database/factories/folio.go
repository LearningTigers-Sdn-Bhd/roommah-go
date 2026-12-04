package factories

import (
	"fmt"

	"go.laravel.com/date"
	"go.laravel.com/factory"
	"go.laravel.com/numeric"

	"app/models"
)

var Folio = factory.New(func(fake *factory.Faker) models.Folio {
	return models.Folio{
		Number: fmt.Sprintf("F-%d", fake.Unique().Number(100001, 999999)),
		Status: models.FolioOpen,
	}
}).For("property", Property).For("stay", Stay)

var FolioLine = factory.New(func(fake *factory.Faker) models.FolioLine {
	d := date.Date{Year: 2026, Month: 10, Day: 12}
	return models.FolioLine{
		Kind:           models.TransactionCharge,
		Description:    "Nightly charge",
		Quantity:       1,
		UnitAmount:     numeric.MustParse("100.00"),
		Amount:         numeric.MustParse("100.00"),
		PostingDate:    d,
		ServiceDate:    d,
		IdempotencyKey: fmt.Sprintf("manual:%s", fake.Unique().Alphanumeric(12)),
	}
}).For("folio", Folio)
