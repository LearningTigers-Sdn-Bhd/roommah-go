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

func TestPerBedPricingChildBedAndLongStayDiscount(t *testing.T) {
	client := tests.New(t)
	prop := client.Create(factories.Property)
	owner := fixtures.CreateStaffWithRole(t, client, prop, models.RoleOwner)
	dormType, _ := seedDormUnit(t, client, prop, owner, "D1")

	plan, err := inventory.CreateRatePlan(client.Context(), &prop, &owner, inventory.RatePlanInput{
		Name: "Bed Rate", PricingBasis: models.PricingPerBed,
		NightlyRate: numeric.MustParse("40.00"), UnitTypeIDs: []int64{dormType.ID},
	})
	if err != nil {
		t.Fatal(err)
	}
	d1 := prop.BusinessDate
	d3 := d1.AddDays(2)

	// 1 bed x 2 nights x RM 40.00 = RM 80.00; 3 beds x 2 nights x RM 40.00 = RM 240.00.
	q1, err := inventory.QuoteStay(client.Context(), plan, dormType, d1, d3, 1, 0)
	if err != nil || !q1.Total.Equal(numeric.MustParse("80.00")) {
		t.Fatalf("expected 80.00 for 1 bed x 2 nights, got %s err=%v", q1.Total, err)
	}
	q3, err := inventory.QuoteBeds(client.Context(), plan, dormType, d1, d3, 3)
	if err != nil || !q3.Total.Equal(numeric.MustParse("240.00")) {
		t.Fatalf("expected 240.00 for 3 beds x 2 nights, got %s err=%v", q3.Total, err)
	}

	// Child's own bed (0 adults, 1 child) is accepted on a bed unit type at the bed rate, refused on private unit type.
	qChild, err := inventory.QuoteStay(client.Context(), plan, dormType, d1, d3, 0, 1)
	if err != nil || !qChild.Total.Equal(numeric.MustParse("80.00")) {
		t.Fatalf("expected 80.00 for child bed, got %s err=%v", qChild.Total, err)
	}
	privateType, _ := inventory.CreateUnitType(client.Context(), &prop, &owner, inventory.UnitTypeInput{Name: "Room", MaxAdults: 2, BaseOccupancy: 2})
	privatePlan, _ := inventory.CreateRatePlan(client.Context(), &prop, &owner, inventory.RatePlanInput{
		Name: "Room Rate", NightlyRate: numeric.MustParse("200.00"), UnitTypeIDs: []int64{privateType.ID},
	})
	if _, err := inventory.QuoteStay(client.Context(), privatePlan, privateType, d1, d3, 0, 1); err != inventory.ErrStayAdultsInvalid {
		t.Fatalf("expected ErrStayAdultsInvalid for 0 adults on private room, got %v", err)
	}

	// Long-stay fixed discount of RM 5.00 scales per bed (3 beds x 2 nights: 240 - 30 = 210).
	_, err = inventory.SaveStayDiscounts(client.Context(), &prop, &owner, plan.ID, []inventory.StayDiscountInput{
		{MinNights: 2, DiscountType: models.StayDiscountAmount, Value: numeric.MustParse("5.00"), FromNight: 1},
	})
	if err != nil {
		t.Fatal(err)
	}
	qDisc, err := inventory.QuoteBeds(client.Context(), plan, dormType, d1, d3, 3)
	if err != nil || !qDisc.Total.Equal(numeric.MustParse("210.00")) || !qDisc.DiscountAmount.Equal(numeric.MustParse("30.00")) {
		t.Fatalf("expected 210.00 total and 30.00 discount, got total=%s disc=%s err=%v", qDisc.Total, qDisc.DiscountAmount, err)
	}

	// Derived per-bed plan (-10%) works for whole-dorm discounts (40 - 10% = 36/bed/night).
	pct := numeric.MustParse("-10.00")
	derived, err := inventory.CreateDerivedRatePlan(client.Context(), &prop, &owner, plan.ID, "Whole dorm -10%", []int64{dormType.ID}, inventory.RateAdjustment{
		Kind: models.DeriveRatePercent, Value: &pct,
	})
	if err != nil {
		t.Fatal(err)
	}
	qDerived, err := inventory.QuoteBeds(client.Context(), derived, dormType, d1, d3, 3)
	if err != nil || !qDerived.Total.Equal(numeric.MustParse("216.00")) {
		t.Fatalf("expected 216.00 for derived -10%% x 3 beds x 2 nights, got %s err=%v", qDerived.Total, err)
	}
}

func TestBedAvailabilityBlocksAndNoWholeUnitOverlap(t *testing.T) {
	client := tests.New(t)
	prop := client.Create(factories.Property)
	owner := fixtures.CreateStaffWithRole(t, client, prop, models.RoleOwner)
	dormType, d1 := seedDormUnit(t, client, prop, owner, "D1")
	d2, err := inventory.CreateUnit(client.Context(), &prop, &owner, inventory.UnitInput{UnitTypeID: dormType.ID, Name: "D2"})
	if err != nil {
		t.Fatal(err)
	}
	b1, _ := inventory.CreateBed(client.Context(), &prop, &owner, d1.ID, "A1")
	b2, _ := inventory.CreateBed(client.Context(), &prop, &owner, d1.ID, "A2")
	b3, _ := inventory.CreateBed(client.Context(), &prop, &owner, d1.ID, "A3")
	_, _ = inventory.ArchiveBed(client.Context(), &prop, &owner, d1.ID, b3.ID)
	_, _ = inventory.CreateBed(client.Context(), &prop, &owner, d2.ID, "B1")
	_, _ = inventory.CreateBed(client.Context(), &prop, &owner, d2.ID, "B2")

	plan, _ := inventory.CreateRatePlan(client.Context(), &prop, &owner, inventory.RatePlanInput{
		Name: "Bed Rate", PricingBasis: models.PricingPerBed, NightlyRate: numeric.MustParse("40.00"), UnitTypeIDs: []int64{dormType.ID},
	})

	start := prop.BusinessDate
	end := start.AddDays(2)

	// Active beds: D1 has 2 active (b3 archived), D2 has 2 active -> total 4.
	// Book b1 for both nights, block b2 for night 1, whole-unit block D2 for night 2.
	_, err = ledger.CreateStay(client.Context(), &prop, &owner, ledger.CreateStayInput{
		UnitTypeID: dormType.ID, BedID: &b1.ID, RatePlanID: plan.ID,
		ArrivalDate: start, DepartureDate: end, Adults: 1, GuestName: "Backpacker 1",
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := inventory.CreateUnitBlock(client.Context(), &prop, &owner, inventory.UnitBlockInput{
		UnitID: d1.ID, BedID: &b2.ID, Reason: models.BlockMaintenance, StartsOn: start, EndsOn: start,
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := inventory.CreateUnitBlock(client.Context(), &prop, &owner, inventory.UnitBlockInput{
		UnitID: d2.ID, Reason: models.BlockOutOfOrder, StartsOn: start.AddDays(1), EndsOn: start.AddDays(1),
	}); err != nil {
		t.Fatal(err)
	}

	avail, err := inventory.UnitTypeAvailability(client.Context(), prop.ID, []int64{dormType.ID}, start, end)
	if err != nil {
		t.Fatal(err)
	}
	nights := avail[dormType.ID]
	// Night 1: total 4, booked 1 (b1), blocked 1 (b2) -> 2 available.
	// Night 2: total 4, booked 1 (b1), blocked 2 (all active beds of D2) -> 1 available.
	if nights[0].Total != 4 || nights[0].Booked != 1 || nights[0].Blocked != 1 || nights[0].Available != 2 {
		t.Fatalf("unexpected night 1 availability: %+v", nights[0])
	}
	if nights[1].Total != 4 || nights[1].Booked != 1 || nights[1].Blocked != 2 || nights[1].Available != 1 {
		t.Fatalf("unexpected night 2 availability: %+v", nights[1])
	}

	// Whole-unit availability for D1 must be FALSE while b1 has an active bed stay (whole-unit and bed never overlap).
	unitFree, err := inventory.IsUnitFree(client.Context(), prop.ID, d1.ID, start, end)
	if err != nil || unitFree {
		t.Fatalf("expected D1 not free for whole-unit booking while bed A1 is booked, free=%v err=%v", unitFree, err)
	}
	// Whole-unit block on D1 is refused while bed A1 has an active stay.
	if _, err := inventory.CreateUnitBlock(client.Context(), &prop, &owner, inventory.UnitBlockInput{
		UnitID: d1.ID, Reason: models.BlockMaintenance, StartsOn: start, EndsOn: start,
	}); err != inventory.ErrBlockHasStay && err != inventory.ErrBlockOverlap {
		t.Fatalf("expected block clash on D1, got %v", err)
	}
}
