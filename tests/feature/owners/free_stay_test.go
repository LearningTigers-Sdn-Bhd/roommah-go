package owners_test

import (
	"errors"
	"testing"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/numeric"

	"app/actions/ledger"
	"app/actions/owners"
	"app/database/factories"
	"app/models"
	"app/tests"
	"app/tests/fixtures"
)

func TestFreeStayExpensesChargeUsingOwnerAndComplimentaryRules(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	p, manager, unit, otherUnit := fixtures.SeedUnitOwnerWorld(t, client)
	plan := client.Create(factories.RatePlan.For("property", p).For("unit_type", models.UnitType{ID: unit.UnitTypeID}))
	first := p.BusinessDate
	ownerA, ownerB := freeStayOwners(t, client, p, manager, unit, first)
	own := createFreeStay(t, client, p, manager, unit, plan, first, models.StayOwnerUse, new(ownerA))
	comp := createFreeStay(t, client, p, manager, unit, plan, first.AddDays(2), models.StayComplimentary, nil)
	for _, s := range []models.Stay{own, comp} {
		day := s.ArrivalDate
		p.BusinessDate = day
		res, err := ledger.PostNightCharge(ctx, &p, &manager, s.ID, &day)
		if err != nil || len(res.Lines) != 1 || !res.Lines[0].Amount.IsZero() {
			t.Fatalf("expected a zero room posting, got %+v (%v)", res, err)
		}
		mustCost(t, client, &p, &manager, stayExpense(s.ID, unit.ID, day))
	}
	bad := stayExpense(own.ID, otherUnit.ID, first)
	if _, err := owners.CreatePropertyCost(ctx, &p, &manager, bad); !errors.Is(err, owners.ErrStayExpenseUnit) {
		t.Fatalf("wrong unit accepted: %v", err)
	}
	foreign, _, foreignUnit, _ := fixtures.SeedUnitOwnerWorld(t, client)
	if _, err := owners.CreatePropertyCost(ctx, &foreign, nil, stayExpense(own.ID, foreignUnit.ID, first)); !db.IsNotFound(err) {
		t.Fatalf("cross-property stay accepted: %v", err)
	}
	for _, tc := range []struct {
		owner     int64
		own, comp string
	}{{ownerA, "100.00", "60.00"}, {ownerB, "0.00", "40.00"}} {
		calc, err := owners.CalculateOwnerStatement(ctx, &p, tc.owner, first, nil)
		if err != nil {
			t.Fatal(err)
		}
		assertFreeStayStatement(t, calc, tc.own, tc.comp)
	}
	stat, err := ledger.SnapshotDailyStatistics(ctx, p.ID, first)
	if err != nil || stat.UnitsSold != 0 || stat.UnitsOccupied == nil || *stat.UnitsOccupied != 1 ||
		stat.UnitsBlockedFree == nil || *stat.UnitsBlockedFree != 1 || !stat.Occupancy.Equal(numeric.MustParse("50.00")) {
		t.Fatalf("incorrect Free Stay supply or occupancy: %+v (%v)", stat, err)
	}
	commission, err := ledger.CommissionRevenue(ctx, p.ID, []int64{own.ID, comp.ID})
	if err != nil || !commission.IsZero() {
		t.Fatalf("expected zero commissionable revenue, got %s (%v)", commission, err)
	}
}

func freeStayOwners(t *testing.T, c *laraveltest.Client, p models.Property, actor models.User, u models.Unit, day date.Date) (int64, int64) {
	t.Helper()
	a, err := owners.CreateUnitOwner(c.Context(), &p, &actor, owners.UnitOwnerInput{Kind: models.OwnerKindIndividual, Name: "Owner A"}, "/owner", "/login")
	if err != nil {
		t.Fatal(err)
	}
	b, err := owners.CreateUnitOwner(c.Context(), &p, &actor, owners.UnitOwnerInput{Kind: models.OwnerKindIndividual, Name: "Owner B"}, "/owner", "/login")
	if err != nil {
		t.Fatal(err)
	}
	mustPeriod(t, c, &p, &actor, owners.OwnershipPeriodInput{
		UnitID: u.ID, StartsOn: day, ManagementFeePercent: numeric.MustParse("30.00"),
		Shares: []owners.OwnershipShareInput{{UnitOwnerID: a.Owner.ID, SharePercent: numeric.MustParse("60")}, {UnitOwnerID: b.Owner.ID, SharePercent: numeric.MustParse("40")}},
	})
	return a.Owner.ID, b.Owner.ID
}

func createFreeStay(t *testing.T, c *laraveltest.Client, p models.Property, actor models.User, unit models.Unit, plan models.RatePlan, day date.Date, kind models.FreeStayKind, owner *int64) models.Stay {
	t.Helper()
	input := ledger.CreateStayInput{UnitTypeID: unit.UnitTypeID, UnitID: new(unit.ID), RatePlanID: plan.ID, ArrivalDate: day, DepartureDate: day.AddDays(1),
		Adults: 1, GuestName: "Test Guest", FreeStayKind: kind, OwnerUseOwnerID: owner}
	if kind == models.StayOwnerUse {
		invalid := input
		invalid.OwnerUseOwnerID = nil
		if _, err := ledger.CreateStay(c.Context(), &p, &actor, invalid); !errors.Is(err, ledger.ErrOwnerUseOwner) {
			t.Fatalf("owner use without owner accepted: %v", err)
		}
	}
	s, err := ledger.CreateStay(c.Context(), &p, &actor, input)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(c.Context(), "update stays set status='checked_in' where property_id=? and id=?", p.ID, s.ID); err != nil {
		t.Fatal(err)
	}
	return s
}

func stayExpense(stayID, unitID int64, day date.Date) owners.PropertyCostInput {
	return owners.PropertyCostInput{StayID: new(stayID), Name: "Turnover cleaning", Category: models.CostCatCleaning,
		Amount: numeric.MustParse("100.00"), Recurrence: models.CostOnce, StartsOn: day, Scope: models.CostScopeChosenUnits,
		Allocation: models.CostAllocEqually, UnitIDs: []int64{unitID}}
}

func assertFreeStayStatement(t *testing.T, calc owners.OwnerStatementCalculation, own, comp string) {
	t.Helper()
	expected := map[models.FreeStayKind]string{models.StayOwnerUse: own, models.StayComplimentary: comp}
	for _, line := range calc.Lines {
		want, ok := expected[line.FreeStayKind]
		if !ok {
			continue
		}
		if line.Nights != 1 || !line.Revenue.IsZero() || !line.GrossRevenue.IsZero() || !line.ManagementFeeAmount.IsZero() ||
			!line.OTACommission.IsZero() || line.CostsTotal.Round(2).String() != want ||
			!line.OwnerAmount.Equal(numeric.MustParse(want).Neg()) {
			t.Fatalf("incorrect Free Stay line: %+v", line)
		}
		if want != "0.00" && (len(line.Costs) != 1 || line.Costs[0].Amount != want) {
			t.Fatalf("missing itemized expense: %+v", line.Costs)
		}
		delete(expected, line.FreeStayKind)
	}
	if len(expected) != 0 {
		t.Fatalf("missing Free Stay lines: %v", expected)
	}
}
