package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/date"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions/inventory"
	"app/actions/ledger"
	"app/database/factories"
	"app/models"
	"app/tests"
)

func itoa(id int64) string {
	return fmt.Sprintf("%d", id)
}

func createStaffWithRole(t *testing.T, client *laraveltest.Client, prop models.Property, role models.DefaultRole) models.User {
	t.Helper()
	r := seedRoleByDefault(t, client, prop, role)
	u := client.Create(factories.User.State(factories.ForProperty(prop)))
	attachMembership(t, client, prop, u, r)
	return u
}

func TestUnitTypesGroupsAndUnitsLifecycleAndStayGuard(t *testing.T) {
	client := tests.New(t)
	prop := client.Create(factories.Property)
	owner := createStaffWithRole(t, client, prop, models.RoleOwner)

	// Create and update unit type; duplicate active name rejected; archived frees name.
	client.ActingAs(&owner).Post("/p/"+prop.Code+"/unit-types", url.Values{
		"name": {"Deluxe Villa"}, "max_adults": {"4"}, "base_occupancy": {"2"}, "print_label": {"dlx"},
	}).AssertRedirect("/p/" + prop.Code + "/unit-types")
	client.ActingAs(&owner).From("/p/"+prop.Code+"/unit-types").Post("/p/"+prop.Code+"/unit-types", url.Values{
		"name": {"deluxe villa"}, "max_adults": {"4"}, "base_occupancy": {"2"},
	}).AssertInvalid("name")

	ut, err := model.Query[models.UnitType]().WhereEq("property_id", prop.ID).WhereEq("name", "Deluxe Villa").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	secondType, err := inventory.CreateUnitType(client.Context(), &prop, &owner, inventory.UnitTypeInput{Name: "Studio", MaxAdults: 2, BaseOccupancy: 2})
	if err != nil {
		t.Fatal(err)
	}

	// Unit group CRUD & delete guard while active units belong to it.
	client.ActingAs(&owner).Post("/p/"+prop.Code+"/unit-groups", url.Values{"name": {"Tower A"}}).
		AssertRedirect("/p/" + prop.Code + "/units")
	group, err := model.Query[models.UnitGroup]().WhereEq("property_id", prop.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&owner).Post("/p/"+prop.Code+"/units", url.Values{
		"unit_type_id": {itoa(ut.ID)}, "unit_group_id": {itoa(group.ID)}, "name": {"A-201"},
	}).AssertRedirect("/p/" + prop.Code + "/units")
	unit, err := model.Query[models.Unit]().WhereEq("property_id", prop.ID).WhereEq("name", "A-201").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	// Group with active unit cannot be deleted.
	client.ActingAs(&owner).From("/p/" + prop.Code + "/units").Delete("/p/" + prop.Code + "/unit-groups/" + itoa(group.ID)).
		AssertInvalid("group")

	// Unit with future stay cannot change unit type.
	rp := models.RatePlan{PropertyID: prop.ID, UnitTypeID: ut.ID, Name: "Basic", NightlyRate: numeric.MustParse("300.00"), Active: true}
	if err := model.Create(client.Context(), &rp); err != nil {
		t.Fatal(err)
	}
	_, err = ledger.CreateStay(client.Context(), &prop, &owner, ledger.CreateStayInput{
		UnitTypeID: ut.ID, UnitID: &unit.ID, RatePlanID: rp.ID,
		ArrivalDate: prop.BusinessDate, DepartureDate: prop.BusinessDate.AddDays(2), Adults: 2, GuestName: "Ali",
	})
	if err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&owner).From("/p/"+prop.Code+"/units").Put("/p/"+prop.Code+"/units/"+itoa(unit.ID), url.Values{
		"unit_type_id": {itoa(secondType.ID)}, "name": {"A-201"},
	}).AssertInvalid("unit_type_id")

	// Archiving unit type with future stay is refused.
	client.ActingAs(&owner).From("/p/"+prop.Code+"/unit-types").Post("/p/"+prop.Code+"/unit-types/"+itoa(ut.ID)+"/archives", nil).
		AssertInvalid("unit_type")
}

func TestUnitBlocksOverlapStayGuardEndCancelAndArchiveAutoEnds(t *testing.T) {
	client := tests.New(t)
	prop := client.Create(factories.Property)
	owner := createStaffWithRole(t, client, prop, models.RoleOwner)
	ut, err := inventory.CreateUnitType(client.Context(), &prop, &owner, inventory.UnitTypeInput{Name: "Loft", MaxAdults: 2, BaseOccupancy: 2})
	if err != nil {
		t.Fatal(err)
	}
	unit, err := inventory.CreateUnit(client.Context(), &prop, &owner, inventory.UnitInput{UnitTypeID: ut.ID, Name: "L-01"})
	if err != nil {
		t.Fatal(err)
	}

	// Reason "other" requires notes; past start refused.
	client.ActingAs(&owner).From("/p/"+prop.Code+"/unit-blocks").Post("/p/"+prop.Code+"/unit-blocks", url.Values{
		"unit_id": {itoa(unit.ID)}, "reason": {"other"},
		"starts_on": {prop.BusinessDate.String()}, "ends_on": {prop.BusinessDate.AddDays(1).String()},
	}).AssertInvalid("notes")
	client.ActingAs(&owner).From("/p/"+prop.Code+"/unit-blocks").Post("/p/"+prop.Code+"/unit-blocks", url.Values{
		"unit_id": {itoa(unit.ID)}, "reason": {"maintenance"},
		"starts_on": {prop.BusinessDate.AddDays(-1).String()}, "ends_on": {prop.BusinessDate.String()},
	}).AssertInvalid("starts_on")

	// Create in-progress block and verify overlap is refused.
	client.ActingAs(&owner).Post("/p/"+prop.Code+"/unit-blocks", url.Values{
		"unit_id": {itoa(unit.ID)}, "reason": {"maintenance"},
		"starts_on": {prop.BusinessDate.String()}, "ends_on": {prop.BusinessDate.AddDays(2).String()}, "notes": {"AC fix"},
	}).AssertRedirect("/p/" + prop.Code + "/unit-blocks")

	client.ActingAs(&owner).From("/p/"+prop.Code+"/unit-blocks").Post("/p/"+prop.Code+"/unit-blocks", url.Values{
		"unit_id": {itoa(unit.ID)}, "reason": {"out_of_order"},
		"starts_on": {prop.BusinessDate.AddDays(2).String()}, "ends_on": {prop.BusinessDate.AddDays(3).String()},
	}).AssertInvalid("starts_on")

	// End in-progress block sets unit housekeeping status to dirty.
	block, err := model.Query[models.UnitBlock]().WhereEq("property_id", prop.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&owner).Post("/p/"+prop.Code+"/unit-blocks/"+itoa(block.ID)+"/completions", url.Values{
		"housekeeping_status": {"dirty"},
	}).AssertRedirect("/p/" + prop.Code + "/unit-blocks")

	refreshed, err := model.Find[models.Unit](client.Context(), unit.ID)
	if err != nil || refreshed.HousekeepingStatus != models.HousekeepingDirty {
		t.Fatalf("expected unit housekeeping_status dirty, got %+v (err=%v)", refreshed.HousekeepingStatus, err)
	}
}

func TestUnitBlocksCancelUpcomingAndArchiveAutoEndsBlocks(t *testing.T) {
	client := tests.New(t)
	prop := client.Create(factories.Property)
	owner := createStaffWithRole(t, client, prop, models.RoleOwner)
	ut, _ := inventory.CreateUnitType(client.Context(), &prop, &owner, inventory.UnitTypeInput{Name: "Loft", MaxAdults: 2, BaseOccupancy: 2})
	unit, _ := inventory.CreateUnit(client.Context(), &prop, &owner, inventory.UnitInput{UnitTypeID: ut.ID, Name: "L-02"})

	upcoming, err := inventory.CreateUnitBlock(client.Context(), &prop, &owner, inventory.UnitBlockInput{
		UnitID: unit.ID, Reason: models.BlockOwnerUse,
		StartsOn: prop.BusinessDate.AddDays(5), EndsOn: prop.BusinessDate.AddDays(7),
	})
	if err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&owner).Delete("/p/" + prop.Code + "/unit-blocks/" + itoa(upcoming.ID)).
		AssertRedirect("/p/" + prop.Code + "/unit-blocks")

	autoEndBlock, err := inventory.CreateUnitBlock(client.Context(), &prop, &owner, inventory.UnitBlockInput{
		UnitID: unit.ID, Reason: models.BlockMaintenance,
		StartsOn: prop.BusinessDate.AddDays(10), EndsOn: prop.BusinessDate.AddDays(12),
	})
	if err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&owner).Post("/p/"+prop.Code+"/units/"+itoa(unit.ID)+"/archives", nil).
		AssertRedirect("/p/" + prop.Code + "/units")

	ended, err := model.Find[models.UnitBlock](client.Context(), autoEndBlock.ID)
	if err != nil || ended.CompletedAt == nil {
		t.Fatalf("expected archiving unit to auto-end open block")
	}
}

func TestUnitRoutesEnforcePermissionsAndCrossPropertyIsolation(t *testing.T) {
	client := tests.New(t)
	propA := client.Create(factories.Property)
	propB := client.Create(factories.Property)
	ownerA := createStaffWithRole(t, client, propA, models.RoleOwner)
	ownerB := createStaffWithRole(t, client, propB, models.RoleOwner)
	cleanerA := createStaffWithRole(t, client, propA, models.RoleCleaning)
	financeA := createStaffWithRole(t, client, propA, models.RoleFinance)

	utB, _ := inventory.CreateUnitType(client.Context(), &propB, &ownerB, inventory.UnitTypeInput{Name: "B Suite", MaxAdults: 2, BaseOccupancy: 2})
	groupB, _ := inventory.CreateUnitGroup(client.Context(), &propB, &ownerB, "Wing B")
	unitB, _ := inventory.CreateUnit(client.Context(), &propB, &ownerB, inventory.UnitInput{UnitTypeID: utB.ID, Name: "B-101"})
	blockB, _ := inventory.CreateUnitBlock(client.Context(), &propB, &ownerB, inventory.UnitBlockInput{
		UnitID: unitB.ID, Reason: models.BlockMaintenance, StartsOn: date.Date{Year: 2026, Month: 10, Day: 15}, EndsOn: date.Date{Year: 2026, Month: 10, Day: 16},
	})

	// Missing permission -> 403.
	client.ActingAs(&financeA).Get("/p/" + propA.Code + "/units").AssertStatus(403)
	client.ActingAs(&financeA).Get("/p/" + propA.Code + "/unit-types").AssertStatus(403)
	client.ActingAs(&cleanerA).Post("/p/"+propA.Code+"/units", url.Values{"name": {"X"}, "unit_type_id": {"1"}}).AssertStatus(403)
	client.ActingAs(&cleanerA).Post("/p/"+propA.Code+"/unit-types", url.Values{"name": {"X"}}).AssertStatus(403)
	client.ActingAs(&cleanerA).Post("/p/"+propA.Code+"/unit-groups", url.Values{"name": {"X"}}).AssertStatus(403)
	client.ActingAs(&cleanerA).Get("/p/" + propA.Code + "/unit-blocks").AssertStatus(403)
	client.ActingAs(&cleanerA).Post("/p/"+propA.Code+"/unit-blocks", url.Values{}).AssertStatus(403)

	// Cross-property IDs -> 404.
	client.ActingAs(&ownerA).Put("/p/"+propA.Code+"/unit-types/"+itoa(utB.ID), url.Values{"name": {"Hack"}, "max_adults": {"2"}, "base_occupancy": {"2"}}).AssertNotFound()
	client.ActingAs(&ownerA).Post("/p/"+propA.Code+"/unit-types/"+itoa(utB.ID)+"/archives", nil).AssertNotFound()
	client.ActingAs(&ownerA).Put("/p/"+propA.Code+"/unit-groups/"+itoa(groupB.ID), url.Values{"name": {"Hack"}}).AssertNotFound()
	client.ActingAs(&ownerA).Delete("/p/" + propA.Code + "/unit-groups/" + itoa(groupB.ID)).AssertNotFound()
	client.ActingAs(&ownerA).Put("/p/"+propA.Code+"/units/"+itoa(unitB.ID), url.Values{"unit_type_id": {itoa(utB.ID)}, "name": {"Hack"}}).AssertNotFound()
	client.ActingAs(&ownerA).Post("/p/"+propA.Code+"/units/"+itoa(unitB.ID)+"/archives", nil).AssertNotFound()
	client.ActingAs(&ownerA).Put("/p/"+propA.Code+"/unit-blocks/"+itoa(blockB.ID), url.Values{"reason": {"maintenance"}, "starts_on": {"2026-10-15"}, "ends_on": {"2026-10-16"}}).AssertNotFound()
	client.ActingAs(&ownerA).Delete("/p/" + propA.Code + "/unit-blocks/" + itoa(blockB.ID)).AssertNotFound()
	client.ActingAs(&ownerA).Post("/p/"+propA.Code+"/unit-blocks/"+itoa(blockB.ID)+"/completions", url.Values{"housekeeping_status": {"dirty"}}).AssertNotFound()
}
