package owners_test

import (
	"net/url"
	"testing"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/factory"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions/owners"
	"app/database/factories"
	"app/models"
	"app/tests"
	"app/tests/fixtures"
)

func seedPostedNightForOwnerTest(
	t *testing.T,
	client *laraveltest.Client,
	prop models.Property,
	actor models.User,
	unit models.Unit,
	source *models.BookingSource,
	arrival date.Date,
	nights int,
	nightlyPrice string,
	postLedger bool,
) models.Stay {
	t.Helper()
	ctx := client.Context()
	guest := client.Create(factories.Guest.For("property", prop))
	rp := client.Create(factories.RatePlan.For("property", prop).For("unit_type", models.UnitType{ID: unit.UnitTypeID}))
	dep := arrival.AddDays(nights)
	var srcID *int64
	if source != nil {
		srcID = new(source.ID)
	}
	stay := models.Stay{
		PropertyID: prop.ID, Reference: "ST-" + fixtures.Itoa(unit.ID) + "-" + arrival.Format("20060102"),
		GuestID: guest.ID, UnitTypeID: unit.UnitTypeID, UnitID: new(unit.ID),
		RatePlanID: rp.ID, BookingSourceID: srcID, ArrivalDate: arrival, DepartureDate: dep,
		Adults: 2, Status: models.StayCheckedIn,
	}
	if err := model.Create(ctx, &stay); err != nil {
		t.Fatal(err)
	}
	price := numeric.MustParse(nightlyPrice)
	var folio models.Folio
	if postLedger {
		folio = models.Folio{PropertyID: prop.ID, StayID: &stay.ID, Number: "F-" + stay.Reference, Status: models.FolioOpen}
		if err := model.Create(ctx, &folio); err != nil {
			t.Fatal(err)
		}
	}
	for i := 0; i < nights; i++ {
		d := arrival.AddDays(i)
		sn := models.StayNight{
			StayID: stay.ID, UnitID: new(unit.ID), RatePlanID: rp.ID, Date: d,
			Amount: price, BaseAmount: price, DiscountAmount: numeric.MustParse("0.00"),
		}
		if err := model.Create(ctx, &sn); err != nil {
			t.Fatal(err)
		}
		if postLedger {
			line := models.FolioLine{
				FolioID: folio.ID, Kind: models.TransactionCharge,
				Description: "Night " + d.String(), Quantity: 1, UnitAmount: price, Amount: price,
				PostingDate: d, ServiceDate: d,
				SourceType: new("stay_night"), SourceID: new(sn.ID),
				IdempotencyKey: "test-night:" + fixtures.Itoa(sn.ID), UserID: new(actor.ID),
			}
			if err := model.Create(ctx, &line); err != nil {
				t.Fatal(err)
			}
		}
	}
	return stay
}

func TestPropertyCostsPermissionsCrossPropertyAndLifecycle(t *testing.T) {
	client := tests.New(t)
	propA, managerA, uA1, _ := fixtures.SeedUnitOwnerWorld(t, client)
	propB, managerB, uB1, _ := fixtures.SeedUnitOwnerWorld(t, client)
	opsA := fixtures.CreateStaffWithRole(t, client, propA, models.RoleOperations)
	financeA := fixtures.CreateStaffWithRole(t, client, propA, models.RoleFinance)

	costB, err := owners.CreatePropertyCost(client.Context(), &propB, &managerB, owners.PropertyCostInput{
		Name: "Prop B Internet", Category: models.CostCatUtilities, Amount: numeric.MustParse("120.00"),
		Recurrence: models.CostMonthly, StartsOn: date.Date{Year: 2027, Month: 1, Day: 1},
		Scope: models.CostScopeAllUnits, Allocation: models.CostAllocEqually,
	})
	if err != nil {
		t.Fatal(err)
	}

	baseA := "/p/" + propA.Code + "/finance/property-costs"
	client.ActingAs(&opsA).Get(baseA).AssertStatus(403)
	client.ActingAs(&opsA).Post(baseA, url.Values{"name": {"Blocked"}}).AssertStatus(403)

	// Finance has owner-statements.view and owner-statements.manage; verify create, filter, edit, stop, archive.
	client.ActingAs(&financeA).Get(baseA).AssertOK().AssertInertia("Finance/PropertyCosts")
	client.ActingAs(&financeA).Post(baseA, url.Values{
		"name": {"Wi-Fi"}, "category": {"utilities"}, "amount": {"200.00"}, "recurrence": {"monthly"},
		"starts_on": {"2027-01-01"}, "scope": {"all_units"}, "allocation": {"equally"},
	}).AssertRedirect(baseA)

	created, err := model.Query[models.PropertyCost]().WhereEq("property_id", propA.ID).WhereEq("name", "Wi-Fi").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&managerA).PutJSON(baseA+"/"+fixtures.Itoa(created.ID), map[string]any{
		"name": "High-speed Wi-Fi", "category": "utilities", "amount": "250.00", "recurrence": "monthly",
		"starts_on": "2027-01-01", "scope": "chosen_units", "allocation": "by_nights", "unit_ids": []int64{uA1.ID},
	}).AssertRedirect(baseA)
	updated, err := model.Find[models.PropertyCost](client.Context(), created.ID)
	if err != nil || updated.Name != "High-speed Wi-Fi" || updated.Amount.Round(2).String() != "250.00" {
		t.Fatalf("expected updated cost High-speed Wi-Fi 250.00, got %+v (err=%v)", updated, err)
	}
	client.ActingAs(&managerA).Post(baseA+"/"+fixtures.Itoa(created.ID)+"/stop", url.Values{"month": {"2027-06"}}).AssertRedirect(baseA)
	client.ActingAs(&managerA).Delete(baseA + "/" + fixtures.Itoa(created.ID)).AssertRedirect(baseA)

	// Cross-property cost IDs and chosen unit IDs must return 404.
	client.ActingAs(&managerA).PutJSON(baseA+"/"+fixtures.Itoa(costB.ID), map[string]any{
		"name": "Hijack", "category": "other", "amount": "10.00", "recurrence": "once",
		"starts_on": "2027-01-10", "scope": "all_units", "allocation": "equally",
	}).AssertStatus(404)
	client.ActingAs(&managerA).Post(baseA+"/"+fixtures.Itoa(costB.ID)+"/stop", url.Values{"month": {"2027-02"}}).AssertStatus(404)
	client.ActingAs(&managerA).Delete(baseA + "/" + fixtures.Itoa(costB.ID)).AssertStatus(404)
	client.ActingAs(&managerA).PostJSON(baseA, map[string]any{
		"name": "Cross Unit", "category": "other", "amount": "50.00", "recurrence": "once",
		"starts_on": "2027-01-10", "scope": "chosen_units", "allocation": "equally", "unit_ids": []int64{uB1.ID},
	}).AssertStatus(404)

	logs, err := db.Select[models.ActivityLog](client.Context(), "select * from activity_logs where property_id = ? and subject_type = 'property_cost'", propA.ID)
	if err != nil || len(logs) < 4 {
		t.Fatalf("expected 4+ property_cost activity logs, got %d (err=%v)", len(logs), err)
	}
}

func mustPeriod(t *testing.T, client *laraveltest.Client, prop *models.Property, actor *models.User, in owners.OwnershipPeriodInput) models.UnitOwnershipPeriod {
	t.Helper()
	p, err := owners.CreateUnitOwnershipPeriod(client.Context(), prop, actor, in)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func mustCost(t *testing.T, client *laraveltest.Client, prop *models.Property, actor *models.User, in owners.PropertyCostInput) models.PropertyCost {
	t.Helper()
	c, err := owners.CreatePropertyCost(client.Context(), prop, actor, in)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestCostAllocationDeterministicSplitsByNightsFallbackAndHandover(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	prop, manager, u1, u2 := fixtures.SeedUnitOwnerWorld(t, client)
	_ = client.Create(factories.Unit.For("property", prop).For("unit_type", models.UnitType{ID: u1.UnitTypeID}).State(func(_ *factory.Faker, u *models.Unit) { u.Name = "A-103" }))
	now := date.Now(ctx)
	client.Create(factories.Unit.For("property", prop).For("unit_type", models.UnitType{ID: u1.UnitTypeID}).State(func(_ *factory.Faker, u *models.Unit) {
		u.Name, u.ArchivedAt = "A-ARCH", &now
	}))

	o1, _ := owners.CreateUnitOwner(ctx, &prop, &manager, owners.UnitOwnerInput{Kind: models.OwnerKindIndividual, Name: "Owner One"}, "/owner", "/login")
	o2, _ := owners.CreateUnitOwner(ctx, &prop, &manager, owners.UnitOwnerInput{Kind: models.OwnerKindIndividual, Name: "Owner Two"}, "/owner", "/login")

	p1A := mustPeriod(t, client, &prop, &manager, owners.OwnershipPeriodInput{
		UnitID: u1.ID, StartsOn: date.Date{Year: 2027, Month: 5, Day: 1}, EndsOn: new(date.Date{Year: 2027, Month: 5, Day: 14}),
		ManagementFeePercent: numeric.MustParse("30.00"), Shares: []owners.OwnershipShareInput{{UnitOwnerID: o1.Owner.ID, SharePercent: numeric.MustParse("100.00")}},
	})
	p1B := mustPeriod(t, client, &prop, &manager, owners.OwnershipPeriodInput{
		UnitID: u1.ID, StartsOn: date.Date{Year: 2027, Month: 5, Day: 15},
		ManagementFeePercent: numeric.MustParse("30.00"), Shares: []owners.OwnershipShareInput{{UnitOwnerID: o2.Owner.ID, SharePercent: numeric.MustParse("100.00")}},
	})
	p2 := mustPeriod(t, client, &prop, &manager, owners.OwnershipPeriodInput{
		UnitID: u2.ID, StartsOn: date.Date{Year: 2027, Month: 5, Day: 1},
		ManagementFeePercent: numeric.MustParse("30.00"), Shares: []owners.OwnershipShareInput{{UnitOwnerID: o1.Owner.ID, SharePercent: numeric.MustParse("100.00")}},
	})

	cAll := mustCost(t, client, &prop, &manager, owners.PropertyCostInput{
		Name: "All-Units Split", Category: models.CostCatUtilities, Amount: numeric.MustParse("100.00"),
		Recurrence: models.CostMonthly, StartsOn: date.Date{Year: 2027, Month: 5, Day: 1}, Scope: models.CostScopeAllUnits, Allocation: models.CostAllocEqually,
	})
	cHandover := mustCost(t, client, &prop, &manager, owners.PropertyCostInput{
		Name: "Unit 1 Repair", Category: models.CostCatMaintenance, Amount: numeric.MustParse("230.00"),
		Recurrence: models.CostOnce, StartsOn: date.Date{Year: 2027, Month: 5, Day: 10}, Scope: models.CostScopeChosenUnits, Allocation: models.CostAllocEqually, UnitIDs: []int64{u1.ID},
	})
	cPenny := mustCost(t, client, &prop, &manager, owners.PropertyCostInput{
		Name: "Penny By Nights Fallback", Category: models.CostCatOther, Amount: numeric.MustParse("0.01"),
		Recurrence: models.CostOnce, StartsOn: date.Date{Year: 2027, Month: 5, Day: 12}, Scope: models.CostScopeChosenUnits, Allocation: models.CostAllocByNights, UnitIDs: []int64{u1.ID, u2.ID},
	})

	mctx, err := owners.PrepareCostMonthContext(ctx, prop.ID, date.Date{Year: 2027, Month: 5, Day: 1}, models.RevenueBaseBeforeOTA, false)
	if err != nil {
		t.Fatal(err)
	}
	alloc := owners.AllocateCostsToPeriods(mctx, map[int64][]owners.PeriodDayWindow{
		u1.ID: {{PeriodID: p1A.ID, UnitID: u1.ID, HeldDays: 14}, {PeriodID: p1B.ID, UnitID: u1.ID, HeldDays: 17}},
		u2.ID: {{PeriodID: p2.ID, UnitID: u2.ID, HeldDays: 31}},
	})

	costAmt := func(periodID, costID int64) int64 {
		for _, line := range alloc[periodID] {
			if line.CostID == costID {
				return line.Cents
			}
		}
		return -1
	}

	if gotA, gotB := costAmt(p1A.ID, cHandover.ID), costAmt(p1B.ID, cHandover.ID); gotA != 10387 || gotB != 12613 {
		t.Fatalf("expected handover 10387 & 12613 cents, got %d & %d", gotA, gotB)
	}
	if gotU1, gotU2 := costAmt(p1A.ID, cAll.ID)+costAmt(p1B.ID, cAll.ID), costAmt(p2.ID, cAll.ID); gotU1 != 3334 || gotU2 != 3333 {
		t.Fatalf("expected all-units split u1=3334 u2=3333, got u1=%d u2=%d", gotU1, gotU2)
	}
	if gotU1, gotU2 := costAmt(p1A.ID, cPenny.ID)+costAmt(p1B.ID, cPenny.ID), costAmt(p2.ID, cPenny.ID); gotU1 != 1 || gotU2 != 0 {
		t.Fatalf("expected penny fallback u1=1 u2=0, got u1=%d u2=%d", gotU1, gotU2)
	}
}

func TestTwelveMonthForecastRecurringOneOffAndOwnershipEnd(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	prop, manager, u1, _ := fixtures.SeedUnitOwnerWorld(t, client)
	o1, _ := owners.CreateUnitOwner(ctx, &prop, &manager, owners.UnitOwnerInput{Kind: models.OwnerKindIndividual, Name: "Forecast Owner"}, "/owner", "/login")

	mustPeriod(t, client, &prop, &manager, owners.OwnershipPeriodInput{
		UnitID: u1.ID, StartsOn: date.Date{Year: 2027, Month: 1, Day: 1}, EndsOn: new(date.Date{Year: 2027, Month: 8, Day: 15}),
		ManagementFeePercent: numeric.MustParse("30.00"), Shares: []owners.OwnershipShareInput{{UnitOwnerID: o1.Owner.ID, SharePercent: numeric.MustParse("100.00")}},
	})
	mustCost(t, client, &prop, &manager, owners.PropertyCostInput{
		Name: "Building Wi-Fi", Category: models.CostCatUtilities, Amount: numeric.MustParse("100.00"),
		Recurrence: models.CostMonthly, StartsOn: date.Date{Year: 2027, Month: 1, Day: 1}, Scope: models.CostScopeAllUnits, Allocation: models.CostAllocEqually,
	})
	mustCost(t, client, &prop, &manager, owners.PropertyCostInput{
		Name: "Pool Service", Category: models.CostCatMaintenance, Amount: numeric.MustParse("60.00"),
		Recurrence: models.CostMonthly, StartsOn: date.Date{Year: 2027, Month: 1, Day: 1}, EndsOn: new(date.Date{Year: 2027, Month: 6, Day: 30}),
		Scope: models.CostScopeAllUnits, Allocation: models.CostAllocEqually,
	})
	mustCost(t, client, &prop, &manager, owners.PropertyCostInput{
		Name: "AC Overhaul", Category: models.CostCatMaintenance, Amount: numeric.MustParse("200.00"),
		Recurrence: models.CostOnce, StartsOn: date.Date{Year: 2027, Month: 3, Day: 15},
		Scope: models.CostScopeChosenUnits, Allocation: models.CostAllocEqually, UnitIDs: []int64{u1.ID},
	})

	seedPostedNightForOwnerTest(t, client, prop, manager, u1, nil, date.Date{Year: 2027, Month: 2, Day: 10}, 2, "300.00", false)
	seedPostedNightForOwnerTest(t, client, prop, manager, u1, nil, date.Date{Year: 2027, Month: 5, Day: 5}, 3, "200.00", false)

	rows, err := owners.CalculateOwnerForecast(ctx, &prop, o1.Owner.ID, date.Date{Year: 2027, Month: 1, Day: 1}, 12)
	if err != nil || len(rows) != 12 {
		t.Fatalf("expected 12 forecast months, got %d (err=%v)", len(rows), err)
	}

	want := []struct {
		month, rev, costs, net, owner string
		nights                        int
	}{
		{"2027-01", "0.00", "80.00", "-80.00", "-56.00", 0},
		{"2027-02", "600.00", "80.00", "520.00", "364.00", 2},
		{"2027-03", "0.00", "280.00", "-280.00", "-196.00", 0},
		{"2027-04", "0.00", "80.00", "-80.00", "-56.00", 0},
		{"2027-05", "600.00", "80.00", "520.00", "364.00", 3},
		{"2027-06", "0.00", "80.00", "-80.00", "-56.00", 0},
		{"2027-07", "0.00", "50.00", "-50.00", "-35.00", 0},
		{"2027-08", "0.00", "24.19", "-24.19", "-16.93", 0},
		{"2027-09", "0.00", "0.00", "0.00", "0.00", 0},
		{"2027-10", "0.00", "0.00", "0.00", "0.00", 0},
		{"2027-11", "0.00", "0.00", "0.00", "0.00", 0},
		{"2027-12", "0.00", "0.00", "0.00", "0.00", 0},
	}

	for i, w := range want {
		got := rows[i]
		if got.Month != w.month || got.Revenue != w.rev || got.Costs != w.costs || got.Net != w.net || got.OwnerAmount != w.owner || got.Nights != w.nights {
			t.Errorf("month[%d] %s: got rev=%s costs=%s net=%s owner=%s nights=%d; want rev=%s costs=%s net=%s owner=%s nights=%d",
				i, got.Month, got.Revenue, got.Costs, got.Net, got.OwnerAmount, got.Nights, w.rev, w.costs, w.net, w.owner, w.nights)
		}
	}
}
