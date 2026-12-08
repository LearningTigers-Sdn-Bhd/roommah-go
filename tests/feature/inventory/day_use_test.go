package inventory_test

import (
	"errors"
	"testing"

	"go.laravel.com/numeric"

	"app/actions/inventory"
	"app/actions/ledger"
	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestDayUseHourPricesAndOvernightBoundary(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	prop := client.Create(factories.Property)
	unitType := client.Create(factories.UnitType.For("property", prop))
	unit := client.Create(factories.Unit.For("property", prop).For("unit_type", unitType))
	plan, err := inventory.CreateRatePlan(ctx, &prop, nil, inventory.RatePlanInput{
		Name: "Day use", PricingBasis: models.PricingDayUse, UnitTypeIDs: []int64{unitType.ID},
		DayUse: inventory.DayUseRateSettings{MinHours: new(2), MaxHours: new(6), SoldFrom: "08:00", SoldUntil: "18:00"},
	})
	if err != nil {
		t.Fatal(err)
	}
	day := prop.BusinessDate.AddDays(1)
	for i, price := range []string{"60.00", "80.00", "100.00", "120.00", "140.00"} {
		err := inventory.SaveHourPrice(ctx, &prop, nil, plan.ID, inventory.HourPriceInput{
			UnitTypeID: unitType.ID, From: day, Until: day, Hours: i + 2, Amount: numeric.MustParse(price),
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	offers, err := inventory.DayUseOffers(ctx, plan, unitType.ID, day, 14*60, false, false)
	if err != nil || len(offers) != 3 || offers[0].Amount.String() != "60.00" || offers[2].Amount.String() != "100.00" {
		t.Fatalf("14:00 offers: %+v, %v", offers, err)
	}
	input := ledger.CreateStayInput{
		StayType: models.StayDayUse, UnitTypeID: unitType.ID, UnitID: &unit.ID, RatePlanID: plan.ID,
		ArrivalDate: day, StartTime: "13:00", Hours: 4, Adults: 2, GuestName: "Day guest",
	}
	stay, err := ledger.CreateStay(ctx, &prop, nil, input)
	if err != nil {
		t.Fatal(err)
	}
	if stay.DayUseAmount.String() != "100.00" || stay.DepartureDate != stay.ArrivalDate {
		t.Fatalf("unexpected day-use stay: %+v", stay)
	}
	availability, err := inventory.UnitTypeAvailability(ctx, prop.ID, []int64{unitType.ID}, day, day.AddDays(1))
	if err != nil || inventory.AvailableForStay(availability[unitType.ID]) != 1 {
		t.Fatalf("day use consumed a night: %+v, %v", availability, err)
	}
	free, err := inventory.FreeUnits(ctx, prop.ID, unitType.ID, day, day.AddDays(1))
	if err != nil || len(free) != 0 {
		t.Fatalf("15:00 arrival should overlap the block: %+v, %v", free, err)
	}
	input.StartTime, input.GuestName = "12:00", "Second day guest"
	if _, err := ledger.CreateStay(ctx, &prop, nil, input); !errors.Is(err, inventory.ErrUnitNotAvailable) {
		t.Fatalf("overlapping day use: %v", err)
	}
	if _, err := ledger.TransitionStayStatus(ctx, &prop, nil, stay.ID, models.StayCancelled); err != nil {
		t.Fatal(err)
	}
	free, err = inventory.FreeUnits(ctx, prop.ID, unitType.ID, day, day.AddDays(1))
	if err != nil || len(free) != 1 {
		t.Fatalf("cancellation did not release the unit: %+v, %v", free, err)
	}
}
