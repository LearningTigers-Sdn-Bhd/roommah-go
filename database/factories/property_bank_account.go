package factories

import (
	"fmt"

	"go.laravel.com/factory"

	"app/models"
)

var PropertyBankAccount = factory.New(func(fake *factory.Faker) models.PropertyBankAccount {
	return models.PropertyBankAccount{
		BankName: "Maybank", AccountName: "Sand Bay Resort Sdn Bhd",
		AccountNumber: fmt.Sprint(fake.Unique().Number(1000000000, 9999999999)),
		Position:      1, Active: true,
	}
}).For("property", Property)
