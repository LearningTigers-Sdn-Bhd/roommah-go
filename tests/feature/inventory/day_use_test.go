package inventory_test

import (
	"errors"
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/numeric"

	"app/actions/inventory"
	"app/actions/ledger"
	"app/database/factories"
	"app/models"
	"app/tests"
	"app/tests/fixtures"
)

func TestDayUseRejectsBedSoldType(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	prop := client.Create(factories.Property)
	owner := fixtures.CreateStaffWithRole(t, client, prop, models.RoleOwner)
	dormType, dorm := seedDormUnit(t, client, prop, owner, "D1")
	plan, err := inventory.CreateRatePlan(ctx, &prop, nil, inventory.RatePlanInput{
		Name: "Nightly", UnitTypeIDs: []int64{dormType.ID},
	})
	if err != nil {
		t.Fatal(err)
	}
	day := prop.BusinessDate.AddDays(1)
	amount := numeric.MustParse("100.00")
	_, err = inventory.QuoteDayUse(ctx, plan, dormType.ID, day, 600, 4, &amount, false, false)
	if !errors.Is(err, inventory.ErrDayUseBedType) {
		t.Fatalf("day-use quote for bed type: %v", err)
	}
	base := "/p/" + prop.Code + "/stays"
	client = client.ActingAs(&owner)
	client.Post(base, url.Values{
		"stay_type": {"day_use"}, "unit_type_id": {fmt.Sprint(dormType.ID)}, "unit_id": {fmt.Sprint(dorm.ID)},
		"rate_plan_id": {fmt.Sprint(plan.ID)}, "arrival_date": {day.String()}, "start_time": {"10:00"},
		"hours": {"4"}, "override_total": {amount.String()}, "adults": {"1"}, "guest_name": {"Day guest"},
	}).AssertInvalid("unit_type_id")
	query := url.Values{
		"unit_type_id": {fmt.Sprint(dormType.ID)}, "rate_plan_id": {fmt.Sprint(plan.ID)},
		"date": {day.String()}, "start_time": {"10:00"}, "hours": {"4"},
	}
	client.GetJSON(base + "/day-use-offers?" + query.Encode()).AssertInvalid("unit_type_id")
	client.AssertDatabaseCount("stays", 0)
}

func TestUnitWithFutureDayUseCannotBecomeDorm(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	prop := client.Create(factories.Property)
	owner := fixtures.CreateStaffWithRole(t, client, prop, models.RoleOwner)
	dormType, _ := seedDormUnit(t, client, prop, owner, "D1")
	unitType := client.Create(factories.UnitType.For("property", prop))
	unit := client.Create(factories.Unit.For("property", prop).For("unit_type", unitType))
	plan, err := inventory.CreateRatePlan(ctx, &prop, nil, inventory.RatePlanInput{
		Name: "Nightly", UnitTypeIDs: []int64{unitType.ID},
	})
	if err != nil {
		t.Fatal(err)
	}
	day := prop.BusinessDate.AddDays(1)
	input := ledger.CreateStayInput{
		StayType: models.StayDayUse, UnitTypeID: unitType.ID, UnitID: &unit.ID, RatePlanID: plan.ID,
		ArrivalDate: day, StartTime: "13:00", Hours: 4, Adults: 1, GuestName: "Day guest",
		OverrideTotal: new(numeric.MustParse("100.00")),
	}
	stay, err := ledger.CreateStay(ctx, &prop, nil, input)
	if err != nil {
		t.Fatal(err)
	}
	base := "/p/" + prop.Code
	client = client.ActingAs(&owner)
	client.Put(fmt.Sprintf("%s/unit-types/%d", base, unitType.ID), url.Values{
		"name": {unitType.Name}, "sell_unit": {"bed"}, "max_adults": {"2"}, "base_occupancy": {"1"},
	}).AssertInvalid("sell_unit")
	path := fmt.Sprintf("%s/units/%d", base, unit.ID)
	form := url.Values{"name": {unit.Name}, "unit_type_id": {fmt.Sprint(dormType.ID)}}
	client.Put(path, form).AssertInvalid("unit_type_id")
	client.AssertDatabaseHas("units", db.Values{"id": unit.ID, "unit_type_id": unitType.ID})
	if _, err := ledger.TransitionStayStatus(ctx, &prop, nil, stay.ID, models.StayCancelled); err != nil {
		t.Fatal(err)
	}
	client.Put(path, form).AssertRedirect(base + "/units")
	if _, err := ledger.TransitionStayStatus(ctx, &prop, nil, stay.ID, models.StayConfirmed); !errors.Is(err, inventory.ErrUnitNotAvailable) {
		t.Fatalf("reinstated day use after unit became a dorm: %v", err)
	}
}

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
