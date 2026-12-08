package inventory_test

import (
	"errors"
	"fmt"
	"net/http"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/numeric"

	"app/actions/access"
	"app/actions/inventory"
	"app/database/factories"
	"app/models"
	"app/tests"
	"app/tests/fixtures"
)

func TestInclusionAllocatorRules(t *testing.T) {
	bfst := models.RatePlanInclusion{
		ID: 1, ChargeItemID: 10, ChargingUnit: models.ChargingPerGuestNight,
		Quantity: 1, AllocatedAmount: numeric.MustParse("25.00"),
	}
	res, err := inventory.AllocateInclusions(numeric.MustParse("300.00"), []models.RatePlanInclusion{bfst}, 2, true)
	if err != nil || res.Room.String() != "250.00" || len(res.Lines) != 1 || res.Lines[0].Amount.String() != "50.00" {
		t.Fatalf("basic 300/250/50 split: %+v, err=%v", res, err)
	}

	allFive := []models.RatePlanInclusion{
		{ID: 1, ChargeItemID: 10, ChargingUnit: models.ChargingPerGuestNight, Quantity: 1, AllocatedAmount: numeric.MustParse("20.00")},
		{ID: 2, ChargeItemID: 11, ChargingUnit: models.ChargingPerNight, Quantity: 1, AllocatedAmount: numeric.MustParse("30.00")},
		{ID: 3, ChargeItemID: 12, ChargingUnit: models.ChargingPerGuest, Quantity: 1, AllocatedAmount: numeric.MustParse("40.00")},
		{ID: 4, ChargeItemID: 13, ChargingUnit: models.ChargingPerStay, Quantity: 1, AllocatedAmount: numeric.MustParse("50.00")},
		{ID: 5, ChargeItemID: 14, ChargingUnit: models.ChargingPerItem, Quantity: 2, AllocatedAmount: numeric.MustParse("15.00")},
		{ID: 6, ChargeItemID: 15, ChargingUnit: models.ChargingPerItem, Quantity: 1, AllocatedAmount: numeric.MustParse("0.00")},
	}
	n1, err := inventory.AllocateInclusions(numeric.MustParse("333.33"), allFive, 2, true)
	if err != nil || len(n1.Lines) != 5 || n1.Room.String() != "103.33" {
		t.Fatalf("night 1 five units: %+v, err=%v", n1, err)
	}
	n2, err := inventory.AllocateInclusions(numeric.MustParse("333.33"), allFive, 2, false)
	if err != nil || len(n2.Lines) != 2 || n2.Room.String() != "263.33" {
		t.Fatalf("night 2 nightly units only: %+v, err=%v", n2, err)
	}
	if _, err := inventory.AllocateInclusions(numeric.MustParse("40.00"), []models.RatePlanInclusion{bfst}, 2, true); !errors.Is(err, inventory.ErrInclusionExceedsNightAmount) {
		t.Fatalf("expected exceeds error, got %v", err)
	}
	if _, err := inventory.AllocateInclusions(numeric.MustParse("300.00"), []models.RatePlanInclusion{bfst}, 0, true); !errors.Is(err, inventory.ErrInclusionGuestsRequired) {
		t.Fatalf("expected guests error, got %v", err)
	}
}

func TestRatePlanInclusionsCRUDAndValidation(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	prop, otherProp := client.Create(factories.Property), client.Create(factories.Property)
	manager := fixtures.CreateStaffWithRole(t, client, prop, models.RoleManager)
	cleaner := fixtures.CreateStaffWithRole(t, client, prop, models.RoleCleaning)
	ut := client.Create(factories.UnitType.For("property", prop))
	plan := client.Create(factories.RatePlan.For("property", prop).For("unit_type", ut))
	otherUT := client.Create(factories.UnitType.For("property", otherProp))
	otherPlan := client.Create(factories.RatePlan.For("property", otherProp).For("unit_type", otherUT))
	_ = access.SeedCatalogues(ctx, &prop)
	_ = access.SeedCatalogues(ctx, &otherProp)
	item, err := access.CreateChargeItem(ctx, &prop, &manager, access.ChargeItemInput{
		Name: "Breakfast", Code: "BFST", Category: models.CatFee, ChargingUnit: models.ChargingPerGuestNight, Active: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	foreignItem, err := access.CreateChargeItem(ctx, &otherProp, nil, access.ChargeItemInput{
		Name: "Foreign", Code: "FORN", Category: models.CatFee, ChargingUnit: models.ChargingPerItem, Active: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	mp := client.Create(factories.MealPeriod.For("property", prop))

	url := fmt.Sprintf("/p/%s/rates/plans/%d/inclusions", prop.Code, plan.ID)
	client.ActingAs(&cleaner).Get(url).AssertStatus(http.StatusForbidden)
	client.ActingAs(&manager).Get(fmt.Sprintf("/p/%s/rates/plans/%d/inclusions", prop.Code, otherPlan.ID)).AssertStatus(http.StatusNotFound)
	client.ActingAs(&manager).Get(url).AssertOK()

	payload := map[string]any{
		"inclusions": []map[string]any{{
			"charge_item_id": item.ID, "meal_period_id": mp.ID, "charging_unit": "per_guest_night",
			"quantity": 1, "allocated_amount": "25.00", "starts_on": "day_after_arrival", "ends_on": "departure_day",
		}},
	}
	client.ActingAs(&manager).PutJSON(url, payload).AssertRedirect(url)
	client.AssertDatabaseCount("rate_plan_inclusions", 1)
	saved, _ := inventory.RatePlanInclusions(ctx, prop.ID, plan.ID)
	payload["inclusions"].([]map[string]any)[0]["id"] = saved[0].ID
	// Saving identical payload (with IDs) is a no-op and does not log again.
	client.ActingAs(&manager).PutJSON(url, payload).AssertRedirect(url)
	logs, err := db.SelectOne[int](ctx, "select count(*) from activity_logs where property_id = ? and event = 'rate_plan.inclusions_updated'", prop.ID)
	if err != nil || logs != 1 {
		t.Fatalf("expected 1 log after no-op save, got %d (err=%v)", logs, err)
	}
	bad := map[string]any{"inclusions": []map[string]any{{"charge_item_id": foreignItem.ID, "charging_unit": "per_item", "quantity": 1, "allocated_amount": "10.00", "starts_on": "arrival_day", "ends_on": "departure_day"}}}
	client.ActingAs(&manager).PutJSON(url, bad).AssertStatus(http.StatusUnprocessableEntity)
	client.ActingAs(&manager).PutJSON(url, map[string]any{"inclusions": []any{}}).AssertRedirect(url)
	client.AssertDatabaseCount("rate_plan_inclusions", 0)
}
