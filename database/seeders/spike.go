package seeders

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/database/factories"
	"app/models"
)

func spike(ctx context.Context) error {
	prop, err := factories.Property.Create(ctx, func(p *models.Property) {
		p.Code = "RM1101"
		p.Name = "Orchid Suites KL"
		p.Currency = "MYR"
		p.BusinessDate = date.Date{Year: 2026, Month: 10, Day: 12}
	})
	if err != nil {
		return err
	}

	if _, err := factories.User.State(factories.ForProperty(prop)).Create(ctx, func(u *models.User) {
		u.Name = "Aina Rahman"
		u.Email = "host@roommah.test"
	}); err != nil {
		return err
	}

	return seedSpikeInventory(ctx, prop.ID)
}

func seedSpikeInventory(ctx context.Context, propertyID int64) error {
	unitType := models.UnitType{PropertyID: propertyID, Name: "One-Bedroom Suite", MaxAdults: 2, BaseOccupancy: 2}
	if err := model.Create(ctx, &unitType); err != nil {
		return err
	}

	for _, name := range []string{"A-101", "A-102"} {
		unit := models.Unit{PropertyID: propertyID, UnitTypeID: unitType.ID, Name: name, Status: models.UnitAvailable}
		if err := model.Create(ctx, &unit); err != nil {
			return err
		}
	}

	plan := models.RatePlan{PropertyID: propertyID, UnitTypeID: unitType.ID, Name: "Standard Nightly Rate", NightlyRate: numeric.MustParse("300.00"), Active: true}
	if err := model.Create(ctx, &plan); err != nil {
		return err
	}

	tax := models.Tax{PropertyID: propertyID, Name: "Service Tax 8%", Code: "SST8", RateType: models.TaxRatePercent, Rate: numeric.MustParse("8.00"), Enabled: true}
	return model.Create(ctx, &tax)
}
