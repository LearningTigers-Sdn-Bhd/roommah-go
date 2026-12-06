package seeders

import (
	"context"
	"fmt"

	"go.laravel.com/numeric"

	"app/actions/inventory"
	"app/models"
)

type demoUnitType struct {
	name   string
	prefix string
	count  int
	rate   string
	adults int
}

type demoUnit struct {
	unit models.Unit
	plan models.RatePlan
}

func seedDemoInventory(ctx context.Context, p *demoProperty, kind demoUnitType) error {
	unitType, err := inventory.CreateUnitType(ctx, &p.property, &p.owner, inventory.UnitTypeInput{
		Name: kind.name, MaxAdults: kind.adults, BaseOccupancy: 2,
	})
	if err != nil {
		return err
	}
	plan, err := inventory.CreateRatePlan(ctx, &p.property, &p.owner, inventory.RatePlanInput{
		Name: kind.name + " nightly", NightlyRate: numeric.MustParse(kind.rate), UnitTypeIDs: []int64{unitType.ID},
	})
	if err != nil {
		return err
	}
	for i := range kind.count {
		unit, err := inventory.CreateUnit(ctx, &p.property, &p.owner, inventory.UnitInput{
			UnitTypeID: unitType.ID, Name: fmt.Sprintf("%s-%02d", kind.prefix, i+1),
		})
		if err != nil {
			return err
		}
		p.inventory = append(p.inventory, demoUnit{unit: unit, plan: plan})
	}
	return nil
}
