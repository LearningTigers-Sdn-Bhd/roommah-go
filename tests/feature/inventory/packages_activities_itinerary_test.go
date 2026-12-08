package inventory_test

import (
	"fmt"
	"net/http"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"app/actions/access"
	"app/actions/inventory"
	"app/database/factories"
	"app/models"
	"app/tests"
	"app/tests/fixtures"
)

func createPackagePlanForTest(t *testing.T, client *laraveltest.Client, prop models.Property, actor *models.User, ut models.UnitType, name string, nights int, unit models.PackageUnit) models.RatePlan {
	t.Helper()
	plan, err := inventory.CreateRatePlan(client.Context(), &prop, actor, inventory.RatePlanInput{
		Name: name, PricingBasis: models.PricingPackage, UnitTypeIDs: []int64{ut.ID},
		Package: inventory.PackageRateSettings{FixedNights: new(nights), PackageUnit: new(unit)},
	})
	if err != nil {
		t.Fatal(err)
	}
	return plan
}

func TestPackageActivitiesCRUDAndValidation(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	prop := client.Create(factories.Property)
	manager := fixtures.CreateStaffWithRole(t, client, prop, models.RoleManager)
	cleaner := fixtures.CreateStaffWithRole(t, client, prop, models.RoleCleaning)
	ut := client.Create(factories.UnitType.For("property", prop))
	nightly := client.Create(factories.RatePlan.For("property", prop).For("unit_type", ut))
	pkg := createPackagePlanForTest(t, client, prop, &manager, ut, "Dive 3N", 3, models.PackageUnitPerGuest)
	if err := access.SeedCatalogues(ctx, &prop); err != nil {
		t.Fatal(err)
	}
	dive, err := access.CreateChargeItem(ctx, &prop, &manager, access.ChargeItemInput{
		Name: "Reef Dive", Code: "DIVE", Category: models.CatFee, ChargingUnit: models.ChargingPerGuest, Active: true,
	})
	if err != nil {
		t.Fatal(err)
	}

	url := fmt.Sprintf("/p/%s/rates/plans/%d/activities", prop.Code, pkg.ID)
	client.ActingAs(&cleaner).Get(url).AssertStatus(http.StatusForbidden)
	client.ActingAs(&manager).Get(fmt.Sprintf("/p/%s/rates/plans/%d/activities", prop.Code, nightly.ID)).AssertStatus(http.StatusNotFound)
	client.ActingAs(&manager).Get(url).AssertOK()

	payload := map[string]any{
		"activities": []map[string]any{
			{"charge_item_id": dive.ID, "name": "Morning Boat Dive", "day_offset": 1, "starts_at": "08:30", "ends_at": "11:30", "is_default_selected": true},
			{"charge_item_id": dive.ID, "name": "Sunset Snorkel", "day_offset": 2, "is_default_selected": false},
		},
	}
	client.ActingAs(&manager).PutJSON(url, payload).AssertRedirect(url)
	client.AssertDatabaseCount("rate_plan_activities", 2)
	savedActs, _ := inventory.RatePlanActivities(ctx, prop.ID, pkg.ID)
	payload["activities"].([]map[string]any)[0]["id"] = savedActs[0].ID
	payload["activities"].([]map[string]any)[1]["id"] = savedActs[1].ID
	client.ActingAs(&manager).PutJSON(url, payload).AssertRedirect(url)
	logs, err := db.SelectOne[int](ctx, "select count(*) from activity_logs where property_id = ? and event = 'rate_plan.activities_updated'", prop.ID)
	if err != nil || logs != 1 {
		t.Fatalf("expected 1 activity log after no-op, got %d (err=%v)", logs, err)
	}
	badTime := map[string]any{"activities": []map[string]any{{"charge_item_id": dive.ID, "name": "Bad", "day_offset": 0, "starts_at": "14:00", "ends_at": "12:00"}}}
	client.ActingAs(&manager).PutJSON(url, badTime).AssertStatus(http.StatusUnprocessableEntity)
}

func TestPackageItineraryCRUDAndValidation(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	seller, partner, outside := client.Create(factories.Property), client.Create(factories.Property), client.Create(factories.Property)
	owner := fixtures.CreateStaffWithRole(t, client, seller, models.RoleOwner)
	grp, err := access.CreatePropertyGroup(ctx, &owner, "Borneo Group")
	if err != nil {
		t.Fatal(err)
	}
	_ = access.AddPropertyToGroup(ctx, &owner, &seller, grp.ID)
	_ = access.AddPropertyToGroup(ctx, &owner, &partner, grp.ID)
	seller.PropertyGroupID, partner.PropertyGroupID = new(grp.ID), new(grp.ID)
	_ = access.SeedDefaultRoles(ctx, &partner)
	if _, err := db.Exec(ctx, `
		insert into property_memberships (property_id, user_id, role_id, created_at, updated_at)
		select ?, ?, r.id, now(), now() from roles r where r.property_id = ? and r.default_role = 'owner'
	`, partner.ID, owner.ID, partner.ID); err != nil {
		t.Fatal(err)
	}
	sellerUT := client.Create(factories.UnitType.For("property", seller))
	partnerUT := client.Create(factories.UnitType.For("property", partner))
	pkg := createPackagePlanForTest(t, client, seller, &owner, sellerUT, "Island & Jungle", 2, models.PackageUnitPerGuest)
	dayPkg := createPackagePlanForTest(t, client, seller, &owner, sellerUT, "Day Tour", 0, models.PackageUnitPerGuest)
	compPlan, err := inventory.CreateRatePlan(ctx, &partner, &owner, inventory.RatePlanInput{
		Name: "Package Comp", PricingBasis: models.PricingPerUnit, IsComplimentary: true, UnitTypeIDs: []int64{partnerUT.ID},
	})
	if err != nil {
		t.Fatal(err)
	}
	lodges, err := inventory.PackageLodgeOptions(ctx, &seller, &owner)
	if err != nil || len(lodges) != 2 || lodges[0].ID == outside.ID || lodges[1].ID == outside.ID {
		t.Fatalf("expected 2 group lodges, got %+v, err=%v", lodges, err)
	}
	url := fmt.Sprintf("/p/%s/rates/plans/%d/itinerary", seller.Code, pkg.ID)
	payload := map[string]any{
		"legs": []map[string]any{
			{"property_id": seller.ID, "default_nights": 2},
			{"property_id": partner.ID, "partner_rate_plan_id": compPlan.ID, "default_nights": 2},
			{"property_id": nil, "third_party_name": "Shangri-La", "default_nights": 1},
		},
	}
	client.ActingAs(&owner).PutJSON(url, payload).AssertRedirect(url)
	client.AssertDatabaseCount("rate_plan_package_legs", 3)

	dayURL := fmt.Sprintf("/p/%s/rates/plans/%d/itinerary", seller.Code, dayPkg.ID)
	client.ActingAs(&owner).PutJSON(dayURL, map[string]any{
		"legs": []map[string]any{{"property_id": nil, "third_party_name": "City Hotel", "default_nights": 1}},
	}).AssertRedirect(dayURL)
	legs, err := inventory.RatePlanPackageLegs(ctx, seller.ID, dayPkg.ID)
	if err != nil || len(legs) != 1 || legs[0].LegPropertyID != nil {
		t.Fatalf("unexpected day package legs: %+v, err=%v", legs, err)
	}
}
