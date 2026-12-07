package owners_test

import (
	"testing"

	"go.laravel.com/date"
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

func TestOwnerStatementMathMatchesEstatellWorkedExample(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	prop, manager, u1, _ := fixtures.SeedUnitOwnerWorld(t, client)
	// Add 8 more units so property has 10 active units total (Estatell worked example).
	for i := 3; i <= 10; i++ {
		name := "A-10" + fixtures.Itoa(int64(i))
		client.Create(factories.Unit.For("property", prop).For("unit_type", models.UnitType{ID: u1.UnitTypeID}).State(func(_ *factory.Faker, u *models.Unit) { u.Name = name }))
	}

	airbnb := models.BookingSource{PropertyID: prop.ID, Name: "Airbnb", Type: models.SourceOTA, IsActive: true, OTACommissionPercent: numeric.MustParse("15.00")}
	if err := model.Create(ctx, &airbnb); err != nil {
		t.Fatal(err)
	}
	direct := models.BookingSource{PropertyID: prop.ID, Name: "Direct", Type: models.SourceDirect, IsActive: true, OTACommissionPercent: numeric.MustParse("0.00")}
	if err := model.Create(ctx, &direct); err != nil {
		t.Fatal(err)
	}

	o1, _ := owners.CreateUnitOwner(ctx, &prop, &manager, owners.UnitOwnerInput{Kind: models.OwnerKindIndividual, Name: "Worked Owner"}, "/owner", "/login")
	p1 := mustPeriod(t, client, &prop, &manager, owners.OwnershipPeriodInput{
		UnitID: u1.ID, StartsOn: date.Date{Year: 2027, Month: 5, Day: 1}, ManagementFeePercent: numeric.MustParse("30.00"),
		Shares: []owners.OwnershipShareInput{{UnitOwnerID: o1.Owner.ID, SharePercent: numeric.MustParse("100.00")}},
	})
	mustCost(t, client, &prop, &manager, owners.PropertyCostInput{
		Name: "Monthly Shared Bills", Category: models.CostCatUtilities, Amount: numeric.MustParse("2300.00"),
		Recurrence: models.CostMonthly, StartsOn: date.Date{Year: 2027, Month: 5, Day: 1}, Scope: models.CostScopeAllUnits, Allocation: models.CostAllocEqually,
	})

	// 4 nights x 500 direct (2000) + 4 nights x 500 Airbnb 15% (2000) = 4000 gross.
	seedPostedNightForOwnerTest(t, client, prop, manager, u1, &direct, date.Date{Year: 2027, Month: 5, Day: 2}, 4, "500.00", true)
	seedPostedNightForOwnerTest(t, client, prop, manager, u1, &airbnb, date.Date{Year: 2027, Month: 5, Day: 10}, 4, "500.00", true)

	may := date.Date{Year: 2027, Month: 5, Day: 1}
	// Before OTA: 4000 / 230 / 3770 / 2639 / 1131.
	before, err := owners.CalculateOwnerStatement(ctx, &prop, o1.Owner.ID, may, nil)
	if err != nil {
		t.Fatal(err)
	}
	assertCalcTotals(t, "before_ota", before, "4000.00", "0.00", "230.00", "3770.00", "2639.00", "1131.00")

	// After OTA: 3700 / 300 OTA / 230 / 3470 / 2429 / 1041.
	_, _ = owners.UpdateUnitOwnerConfig(ctx, &prop, &manager, owners.UnitOwnerConfigInput{
		ShowAmounts: true, RevenueBase: models.RevenueBaseAfterOTA, DefaultManagementFeePct: numeric.MustParse("30.00"),
	})
	after, err := owners.CalculateOwnerStatement(ctx, &prop, o1.Owner.ID, may, nil)
	if err != nil {
		t.Fatal(err)
	}
	assertCalcTotals(t, "after_ota", after, "3700.00", "300.00", "230.00", "3470.00", "2429.00", "1041.00")

	// 90/10 split (10% management fee) before OTA: 3393.00 owner / 377.00 fee.
	_, _ = owners.UpdateUnitOwnerConfig(ctx, &prop, &manager, owners.UnitOwnerConfigInput{
		ShowAmounts: true, RevenueBase: models.RevenueBaseBeforeOTA, DefaultManagementFeePct: numeric.MustParse("10.00"),
	})
	if _, err := owners.UpdateUnitOwnershipPeriod(ctx, &prop, &manager, p1.ID, numeric.MustParse("10.00"), []owners.OwnershipShareInput{{UnitOwnerID: o1.Owner.ID, SharePercent: numeric.MustParse("100.00")}}); err != nil {
		t.Fatal(err)
	}
	split90, err := owners.CalculateOwnerStatement(ctx, &prop, o1.Owner.ID, may, nil)
	if err != nil {
		t.Fatal(err)
	}
	assertCalcTotals(t, "90_10", split90, "4000.00", "0.00", "230.00", "3770.00", "3393.00", "377.00")
}

func TestOwnerStatementOTACommissionsAndLedgerOnlyRule(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	prop, manager, u1, _ := fixtures.SeedUnitOwnerWorld(t, client)
	_, _ = owners.UpdateUnitOwnerConfig(ctx, &prop, &manager, owners.UnitOwnerConfigInput{
		ShowAmounts: true, RevenueBase: models.RevenueBaseAfterOTA, DefaultManagementFeePct: numeric.MustParse("0.00"),
	})

	o1, _ := owners.CreateUnitOwner(ctx, &prop, &manager, owners.UnitOwnerInput{Kind: models.OwnerKindIndividual, Name: "Ledger Owner"}, "/owner", "/login")
	mustPeriod(t, client, &prop, &manager, owners.OwnershipPeriodInput{
		UnitID: u1.ID, StartsOn: date.Date{Year: 2027, Month: 6, Day: 1}, ManagementFeePercent: numeric.MustParse("0.00"),
		Shares: []owners.OwnershipShareInput{{UnitOwnerID: o1.Owner.ID, SharePercent: numeric.MustParse("100.00")}},
	})

	ota0 := models.BookingSource{PropertyID: prop.ID, Name: "OTA 0", Type: models.SourceOTA, IsActive: true, OTACommissionPercent: numeric.MustParse("0.00")}
	ota1525 := models.BookingSource{PropertyID: prop.ID, Name: "OTA 15.25", Type: models.SourceOTA, IsActive: true, OTACommissionPercent: numeric.MustParse("15.25")}
	ota100 := models.BookingSource{PropertyID: prop.ID, Name: "OTA 100", Type: models.SourceOTA, IsActive: true, OTACommissionPercent: numeric.MustParse("100.00")}
	directZero := models.BookingSource{PropertyID: prop.ID, Name: "Custom Direct", Type: models.SourceDirect, IsActive: true, OTACommissionPercent: numeric.MustParse("0.00")}
	for _, s := range []*models.BookingSource{&ota0, &ota1525, &ota100, &directZero} {
		if err := model.Create(ctx, s); err != nil {
			t.Fatal(err)
		}
	}
	// Non-OTA source with non-zero OTA commission is blocked at DB constraint level.
	badDirect := models.BookingSource{PropertyID: prop.ID, Name: "Bad Direct", Type: models.SourceDirect, IsActive: true, OTACommissionPercent: numeric.MustParse("25.00")}
	if err := model.Create(ctx, &badDirect); err == nil {
		t.Fatal("expected booking_sources_ota_commission_type_check to reject non-OTA commission")
	}

	// Unposted scheduled night (500.00) MUST NOT appear in statement!
	seedPostedNightForOwnerTest(t, client, prop, manager, u1, nil, date.Date{Year: 2027, Month: 6, Day: 1}, 1, "500.00", false)
	// Posted nights: 100 @ 0% OTA (-> 100.00), 100 @ 15.25% (-> 84.75), 100 @ 100% (-> 0.00), 100 direct (-> 100.00).
	seedPostedNightForOwnerTest(t, client, prop, manager, u1, &ota0, date.Date{Year: 2027, Month: 6, Day: 2}, 1, "100.00", true)
	seedPostedNightForOwnerTest(t, client, prop, manager, u1, &ota1525, date.Date{Year: 2027, Month: 6, Day: 3}, 1, "100.00", true)
	seedPostedNightForOwnerTest(t, client, prop, manager, u1, &ota100, date.Date{Year: 2027, Month: 6, Day: 5}, 1, "100.00", true)
	stayRev := seedPostedNightForOwnerTest(t, client, prop, manager, u1, &directZero, date.Date{Year: 2027, Month: 6, Day: 7}, 1, "100.00", true)

	june := date.Date{Year: 2027, Month: 6, Day: 1}
	calc, err := owners.CalculateOwnerStatement(ctx, &prop, o1.Owner.ID, june, nil)
	if err != nil {
		t.Fatal(err)
	}
	assertCalcTotals(t, "ota_edges", calc, "284.75", "115.25", "0.00", "284.75", "284.75", "0.00")

	folio, _ := model.Query[models.Folio]().WhereEq("stay_id", stayRev.ID).First(ctx)
	origLine, _ := model.Query[models.FolioLine]().WhereEq("folio_id", folio.ID).First(ctx)

	assertDiscountKeepsOwnerRevenue(t, client, prop, o1.Owner.ID, origLine, june)

	// Reversing the posted direct night in ledger must drop revenue by 100.00 -> 184.75!
	revLine := models.FolioLine{
		FolioID: folio.ID, Kind: models.TransactionCharge, Description: "Reversal", Quantity: 1,
		UnitAmount: origLine.Amount.Neg(), Amount: origLine.Amount.Neg(), PostingDate: origLine.PostingDate, ServiceDate: origLine.ServiceDate,
		SourceType: origLine.SourceType, SourceID: origLine.SourceID, ReversalOfID: new(origLine.ID),
		IdempotencyKey: "rev:" + fixtures.Itoa(origLine.ID), UserID: new(manager.ID),
	}
	if err := model.Create(ctx, &revLine); err != nil {
		t.Fatal(err)
	}

	afterRev, err := owners.CalculateOwnerStatement(ctx, &prop, o1.Owner.ID, june, nil)
	if err != nil {
		t.Fatal(err)
	}
	assertCalcTotals(t, "after_reversal", afterRev, "184.75", "115.25", "0.00", "184.75", "184.75", "0.00")
}

func TestOwnerStatementNegativeResultsAndCoOwnerSplits(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	prop, manager, u1, u2 := fixtures.SeedUnitOwnerWorld(t, client)

	o1, _ := owners.CreateUnitOwner(ctx, &prop, &manager, owners.UnitOwnerInput{Kind: models.OwnerKindIndividual, Name: "Co A"}, "/owner", "/login")
	o2, _ := owners.CreateUnitOwner(ctx, &prop, &manager, owners.UnitOwnerInput{Kind: models.OwnerKindIndividual, Name: "Co B"}, "/owner", "/login")
	o3, _ := owners.CreateUnitOwner(ctx, &prop, &manager, owners.UnitOwnerInput{Kind: models.OwnerKindIndividual, Name: "Co C"}, "/owner", "/login")

	// Unit 1: 1 owner, -1.00 net with 37.50% fee (62.50% owner ratio) -> half-away-from-zero => -0.63 owner, -0.37 fee!
	pNeg := mustPeriod(t, client, &prop, &manager, owners.OwnershipPeriodInput{
		UnitID: u1.ID, StartsOn: date.Date{Year: 2027, Month: 7, Day: 1}, ManagementFeePercent: numeric.MustParse("37.50"),
		Shares: []owners.OwnershipShareInput{{UnitOwnerID: o1.Owner.ID, SharePercent: numeric.MustParse("100.00")}},
	})
	mustCost(t, client, &prop, &manager, owners.PropertyCostInput{
		Name: "Small Fee", Category: models.CostCatOther, Amount: numeric.MustParse("1.00"),
		Recurrence: models.CostOnce, StartsOn: date.Date{Year: 2027, Month: 7, Day: 5}, Scope: models.CostScopeChosenUnits, Allocation: models.CostAllocEqually, UnitIDs: []int64{u1.ID},
	})

	july := date.Date{Year: 2027, Month: 7, Day: 1}
	negCalc, _ := owners.CalculateOwnerStatement(ctx, &prop, o1.Owner.ID, july, nil)
	assertCalcTotals(t, "neg_62.5", negCalc, "0.00", "0.00", "1.00", "-1.00", "-0.63", "-0.37")

	// 100% fee (0% owner) -> 0.00 owner, -1.00 fee; 0% fee (100% owner) -> -1.00 owner, 0.00 fee.
	_, _ = owners.UpdateUnitOwnershipPeriod(ctx, &prop, &manager, pNeg.ID, numeric.MustParse("100.00"), []owners.OwnershipShareInput{{UnitOwnerID: o1.Owner.ID, SharePercent: numeric.MustParse("100.00")}})
	negZero, _ := owners.CalculateOwnerStatement(ctx, &prop, o1.Owner.ID, july, nil)
	assertCalcTotals(t, "neg_0", negZero, "0.00", "0.00", "1.00", "-1.00", "0.00", "-1.00")
	_, _ = owners.UpdateUnitOwnershipPeriod(ctx, &prop, &manager, pNeg.ID, numeric.MustParse("0.00"), []owners.OwnershipShareInput{{UnitOwnerID: o1.Owner.ID, SharePercent: numeric.MustParse("100.00")}})
	negFull, _ := owners.CalculateOwnerStatement(ctx, &prop, o1.Owner.ID, july, nil)
	assertCalcTotals(t, "neg_100", negFull, "0.00", "0.00", "1.00", "-1.00", "-1.00", "0.00")

	// Unit 2: 3 co-owners (33.34 / 33.33 / 33.33) on 70.00 posted revenue (0% fee) -> 23.34 + 23.33 + 23.33 == 70.00.
	mustPeriod(t, client, &prop, &manager, owners.OwnershipPeriodInput{
		UnitID: u2.ID, StartsOn: date.Date{Year: 2027, Month: 7, Day: 1}, ManagementFeePercent: numeric.MustParse("0.00"),
		Shares: []owners.OwnershipShareInput{
			{UnitOwnerID: o1.Owner.ID, SharePercent: numeric.MustParse("33.34")},
			{UnitOwnerID: o2.Owner.ID, SharePercent: numeric.MustParse("33.33")},
			{UnitOwnerID: o3.Owner.ID, SharePercent: numeric.MustParse("33.33")},
		},
	})
	seedPostedNightForOwnerTest(t, client, prop, manager, u2, nil, date.Date{Year: 2027, Month: 7, Day: 2}, 1, "70.00", true)
	c2, _ := owners.CalculateOwnerStatement(ctx, &prop, o2.Owner.ID, july, nil)
	c3, _ := owners.CalculateOwnerStatement(ctx, &prop, o3.Owner.ID, july, nil)
	c1, _ := owners.CalculateOwnerStatement(ctx, &prop, o1.Owner.ID, july, nil)
	// o1 has unit 1 (-1.00) + unit 2 (23.34) = 22.34; o2 = 23.33; o3 = 23.33.
	if c1.OwnerAmount.Round(2).String() != "22.34" || c2.OwnerAmount.Round(2).String() != "23.33" || c3.OwnerAmount.Round(2).String() != "23.33" {
		t.Fatalf("expected co-owner splits 22.34 / 23.33 / 23.33, got %s / %s / %s", c1.OwnerAmount, c2.OwnerAmount, c3.OwnerAmount)
	}
}

func assertCalcTotals(t *testing.T, label string, c owners.OwnerStatementCalculation, rev, ota, costs, net, owner, fee string) {
	t.Helper()
	if c.TotalRevenue.Round(2).String() != rev ||
		c.OTACommissionTotal.Round(2).String() != ota ||
		c.TotalCosts.Round(2).String() != costs ||
		c.TotalNet.Round(2).String() != net ||
		c.OwnerAmount.Round(2).String() != owner ||
		c.ManagementFeeAmount.Round(2).String() != fee {
		t.Fatalf("%s mismatch: got rev=%s ota=%s costs=%s net=%s owner=%s fee=%s; want rev=%s ota=%s costs=%s net=%s owner=%s fee=%s",
			label, c.TotalRevenue, c.OTACommissionTotal, c.TotalCosts, c.TotalNet, c.OwnerAmount, c.ManagementFeeAmount,
			rev, ota, costs, net, owner, fee)
	}
}

// A folio discount on a night does not change owner revenue: owners share the night's price, as in Estatell.
func assertDiscountKeepsOwnerRevenue(t *testing.T, client *laraveltest.Client, prop models.Property, ownerID int64, night models.FolioLine, month date.Date) {
	t.Helper()
	ctx := client.Context()
	discount := models.FolioLine{
		FolioID: night.FolioID, Kind: models.TransactionAdjustment, Description: "Discount", Quantity: 1,
		UnitAmount: numeric.MustParse("-30.00"), Amount: numeric.MustParse("-30.00"), PostingDate: night.PostingDate,
		ServiceDate: night.ServiceDate, ParentLineID: new(night.ID), IdempotencyKey: "discount:" + fixtures.Itoa(night.ID),
	}
	if err := model.Create(ctx, &discount); err != nil {
		t.Fatal(err)
	}
	calc, err := owners.CalculateOwnerStatement(ctx, &prop, ownerID, month, nil)
	if err != nil {
		t.Fatal(err)
	}
	assertCalcTotals(t, "after_discount", calc, "284.75", "115.25", "0.00", "284.75", "284.75", "0.00")
}
