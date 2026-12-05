package inventory_test

import (
	"testing"

	"go.laravel.com/numeric"

	"app/actions/inventory"
	"app/actions/ledger"
	"app/database/factories"
	"app/models"
	"app/tests"
	"app/tests/fixtures"
)

func TestAvailabilityServiceExcludesBookedBlockedAndArchivedUnits(t *testing.T) {
	client := tests.New(t)
	prop := client.Create(factories.Property)
	owner := fixtures.CreateStaffWithRole(t, client, prop, models.RoleOwner)
	cleaner := fixtures.CreateStaffWithRole(t, client, prop, models.RoleCleaning)

	ut, _ := inventory.CreateUnitType(client.Context(), &prop, &owner, inventory.UnitTypeInput{Name: "Suite", MaxAdults: 2, BaseOccupancy: 2})
	u1, _ := inventory.CreateUnit(client.Context(), &prop, &owner, inventory.UnitInput{UnitTypeID: ut.ID, Name: "S-1"})
	u2, _ := inventory.CreateUnit(client.Context(), &prop, &owner, inventory.UnitInput{UnitTypeID: ut.ID, Name: "S-2"})
	u3, _ := inventory.CreateUnit(client.Context(), &prop, &owner, inventory.UnitInput{UnitTypeID: ut.ID, Name: "S-3"})
	u4, _ := inventory.CreateUnit(client.Context(), &prop, &owner, inventory.UnitInput{UnitTypeID: ut.ID, Name: "S-4"})
	_, _ = inventory.ArchiveUnit(client.Context(), &prop, &owner, u4.ID)

	plan, _ := inventory.CreateRatePlan(client.Context(), &prop, &owner, inventory.RatePlanInput{
		Name: "Basic", NightlyRate: numeric.MustParse("200.00"), UnitTypeIDs: []int64{ut.ID},
	})

	d1 := prop.BusinessDate
	d3 := d1.AddDays(2)

	// Book u1 for nights d1..d2, block u2 for night d1 only.
	_, err := ledger.CreateStay(client.Context(), &prop, &owner, ledger.CreateStayInput{
		UnitTypeID: ut.ID, UnitID: &u1.ID, RatePlanID: plan.ID,
		ArrivalDate: d1, DepartureDate: d3, Adults: 2, GuestName: "Guest 1",
	})
	if err != nil {
		t.Fatal(err)
	}
	_, err = inventory.CreateUnitBlock(client.Context(), &prop, &owner, inventory.UnitBlockInput{
		UnitID: u2.ID, Reason: models.BlockMaintenance, StartsOn: d1, EndsOn: d1,
	})
	if err != nil {
		t.Fatal(err)
	}

	avail, err := inventory.UnitTypeAvailability(client.Context(), prop.ID, []int64{ut.ID}, d1, d3)
	if err != nil {
		t.Fatal(err)
	}
	nights := avail[ut.ID]
	// 3 active units (u4 archived): night 1 has 1 booked + 1 blocked -> 1 available; night 2 has 1 booked + 0 blocked -> 2 available.
	if nights[0].Total != 3 || nights[0].Booked != 1 || nights[0].Blocked != 1 || nights[0].Available != 1 {
		t.Fatalf("unexpected night 1 availability: %+v", nights[0])
	}
	if nights[1].Available != 2 || inventory.AvailableForStay(nights) != 1 {
		t.Fatalf("unexpected night 2 / stay availability: %+v", nights[1])
	}

	// FreeUnits returns only u3 for [d1, d3).
	free, err := inventory.FreeUnits(client.Context(), prop.ID, ut.ID, d1, d3)
	if err != nil || len(free) != 1 || free[0].ID != u3.ID {
		t.Fatalf("expected only u3 free, got %+v (err=%v)", free, err)
	}

	// Route requires reservations.view (cleaner gets 403, owner gets 200 JSON).
	urlPath := "/p/" + prop.Code + "/availability?arrival=" + d1.String() + "&departure=" + d3.String()
	client.ActingAs(&cleaner).Get(urlPath).AssertStatus(403)
	client.ActingAs(&owner).Get(urlPath).AssertOK()
}
