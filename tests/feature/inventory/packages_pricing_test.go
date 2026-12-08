package inventory_test

import (
	"errors"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/factory"
	"go.laravel.com/numeric"

	"app/actions/access"
	"app/actions/core"
	"app/actions/inventory"
	"app/database/factories"
	"app/models"
	"app/tests"
	"app/tests/fixtures"
)

func pkgDate(y, m, day int) date.Date {
	return date.Date{Year: y, Month: time.Month(m), Day: day}
}

func TestPackagePricingQuotesAndDivePackageSplit(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	prop := client.Create(factories.Property)
	manager := fixtures.CreateStaffWithRole(t, client, prop, models.RoleManager)
	ut := client.Create(factories.UnitType.For("property", prop).State(func(_ *factory.Faker, u *models.UnitType) {
		u.BaseOccupancy, u.MaxAdults, u.MaxChildren = 2, 4, 4
	}))
	_ = access.SeedCatalogues(ctx, &prop)
	_ = core.SeedPropertyAgeGroups(ctx, prop.ID)
	groups, _ := core.PropertyAgeGroups(ctx, prop.ID)
	pkg2n := createPackagePlanForTest(t, client, prop, &manager, ut, "2N Island", 2, models.PackageUnitPerGuest)
	_ = inventory.SavePackagePricing(ctx, &prop, &manager, pkg2n.ID, []inventory.PackagePriceInput{
		{UnitTypeID: new(ut.ID), ArrivalFrom: pkgDate(2026, 6, 1), ArrivalTo: pkgDate(2026, 6, 30), Amount: numeric.MustParse("600.00")},
	}, models.AllWeekdays())
	_ = inventory.SaveChildPrices(ctx, prop.ID, pkg2n.ID, &manager, []inventory.ChildPriceInput{
		{AgeGroupID: groups[0].ID, Pricing: models.AgePriceFree},
		{AgeGroupID: groups[1].ID, Pricing: models.AgePricePercent, Value: new(numeric.MustParse("50.00"))},
	})
	q, err := inventory.QuoteStay(ctx, pkg2n, ut, pkgDate(2026, 6, 10), pkgDate(2026, 6, 12), 2, 1, 8)
	if err != nil || q.Total.String() != "1500.00" || q.Nights[0].Amount.String() != "750.00" || q.Nights[1].Amount.String() != "750.00" {
		t.Fatalf("2N quote mismatch: %+v, err=%v", q, err)
	}

	divePkg := createPackagePlanForTest(t, client, prop, &manager, ut, "Dive 3N", 3, models.PackageUnitPerUnit)
	_ = inventory.SavePackagePricing(ctx, &prop, &manager, divePkg.ID, []inventory.PackagePriceInput{
		{UnitTypeID: new(ut.ID), ArrivalFrom: pkgDate(2026, 6, 1), ArrivalTo: pkgDate(2026, 6, 30), Amount: numeric.MustParse("1760.00")},
	}, models.AllWeekdays())
	meals, _ := access.CreateChargeItem(ctx, &prop, &manager, access.ChargeItemInput{Name: "Meals", Code: "MEAL", Category: models.CatFee, ChargingUnit: models.ChargingPerGuestNight, Active: true})
	boat, _ := access.CreateChargeItem(ctx, &prop, &manager, access.ChargeItemInput{Name: "Boat", Code: "BOAT", Category: models.CatFee, ChargingUnit: models.ChargingPerGuest, Active: true})
	dive, _ := access.CreateChargeItem(ctx, &prop, &manager, access.ChargeItemInput{Name: "Dive", Code: "DIVE", Category: models.CatFee, ChargingUnit: models.ChargingPerGuest, Active: true})
	_, _ = inventory.SaveRatePlanInclusions(ctx, &prop, &manager, divePkg.ID, []inventory.InclusionInput{
		{ChargeItemID: meals.ID, ChargingUnit: models.ChargingPerGuestNight, Quantity: 1, AllocatedAmount: numeric.MustParse("100.00"), StartsOn: models.InclusionStartArrivalDay, EndsOn: models.InclusionEndDepartureDay},
		{ChargeItemID: boat.ID, ChargingUnit: models.ChargingPerGuest, Quantity: 1, AllocatedAmount: numeric.MustParse("160.00"), StartsOn: models.InclusionStartArrivalDay, EndsOn: models.InclusionEndDepartureDay},
		{ChargeItemID: dive.ID, ChargingUnit: models.ChargingPerGuest, Quantity: 1, AllocatedAmount: numeric.MustParse("200.00"), StartsOn: models.InclusionStartArrivalDay, EndsOn: models.InclusionEndDepartureDay},
	})
	dq, err := inventory.QuoteStay(ctx, divePkg, ut, pkgDate(2026, 6, 10), pkgDate(2026, 6, 13), 2, 0)
	if err != nil || dq.Total.String() != "1760.00" ||
		dq.Nights[0].Amount.String() != "1066.67" || dq.Nights[1].Amount.String() != "346.67" || dq.Nights[2].Amount.String() != "346.66" {
		t.Fatalf("dive package fit mismatch: %+v, err=%v", dq, err)
	}
}

func TestPackageSingleSupplementPaxTiersAndWeekdays(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	prop := client.Create(factories.Property)
	manager := fixtures.CreateStaffWithRole(t, client, prop, models.RoleManager)
	ut := client.Create(factories.UnitType.For("property", prop).State(func(_ *factory.Faker, u *models.UnitType) {
		u.BaseOccupancy, u.MaxAdults, u.MaxChildren = 2, 6, 4
	}))
	_ = core.SeedPropertyAgeGroups(ctx, prop.ID)
	groups, _ := core.PropertyAgeGroups(ctx, prop.ID)
	tk09, err := inventory.CreateRatePlan(ctx, &prop, &manager, inventory.RatePlanInput{
		Name: "TK09 Borneo 4N", PricingBasis: models.PricingPackage, SingleSupplement: numeric.MustParse("1455.00"),
		UnitTypeIDs: []int64{ut.ID},
		Package:     inventory.PackageRateSettings{FixedNights: new(4), PackageUnit: new(models.PackageUnitPerGuest)},
	})
	if err != nil {
		t.Fatal(err)
	}
	_ = inventory.SaveChildPrices(ctx, prop.ID, tk09.ID, &manager, []inventory.ChildPriceInput{
		{AgeGroupID: groups[0].ID, Pricing: models.AgePriceFree},
		{AgeGroupID: groups[1].ID, Pricing: models.AgePriceFixed, Value: new(numeric.MustParse("2871.00"))},
	})
	if err := inventory.SavePackagePricing(ctx, &prop, &manager, tk09.ID, []inventory.PackagePriceInput{
		{UnitTypeID: new(ut.ID), ArrivalFrom: pkgDate(2026, 6, 1), ArrivalTo: pkgDate(2026, 6, 30), MinPax: new(1), MaxPax: new(2), Amount: numeric.MustParse("3589.00")},
		{UnitTypeID: new(ut.ID), ArrivalFrom: pkgDate(2026, 6, 1), ArrivalTo: pkgDate(2026, 6, 30), MinPax: new(3), MaxPax: new(5), Amount: numeric.MustParse("3539.00"), ChildAmounts: map[int64]numeric.Decimal{groups[1].ID: numeric.MustParse("2831.00")}},
		{UnitTypeID: new(ut.ID), ArrivalFrom: pkgDate(2026, 6, 1), ArrivalTo: pkgDate(2026, 6, 30), MinPax: new(6), MaxPax: new(8), Amount: numeric.MustParse("3487.00")},
	}, []models.Weekday{models.WeekdayMonday}); err != nil {
		t.Fatal(err)
	}

	if violations, err := inventory.CheckRestrictions(ctx, tk09.ID, ut.ID, pkgDate(2026, 6, 9), pkgDate(2026, 6, 13)); err != nil || len(violations) == 0 {
		t.Fatalf("expected Tuesday arrival blocked, got %v", err)
	}
	q1, err := inventory.QuoteStay(ctx, tk09, ut, pkgDate(2026, 6, 8), pkgDate(2026, 6, 12), 1, 0)
	if err != nil || q1.Total.String() != "5044.00" {
		t.Fatalf("1A single supplement mismatch: %+v, err=%v", q1, err)
	}
	q2, err := inventory.QuoteStay(ctx, tk09, ut, pkgDate(2026, 6, 8), pkgDate(2026, 6, 12), 2, 1, 2)
	if err != nil || q2.Total.String() != "7178.00" {
		t.Fatalf("2A + free infant tier mismatch: %+v, err=%v", q2, err)
	}
	q3, err := inventory.QuoteStay(ctx, tk09, ut, pkgDate(2026, 6, 8), pkgDate(2026, 6, 12), 2, 1, 8)
	if err != nil || q3.Total.String() != "9909.00" {
		t.Fatalf("2A+1C tier mismatch: %+v, err=%v", q3, err)
	}
	q4, err := inventory.QuotePackageStayWithParty(ctx, tk09, ut, pkgDate(2026, 6, 8), pkgDate(2026, 6, 12), 2, 0, nil, &inventory.QuoteParty{Adults: 4})
	if err != nil || q4.Total.String() != "7078.00" {
		t.Fatalf("four-guest booking tier mismatch: %+v, err=%v", q4, err)
	}
	if err := inventory.SavePackagePricing(ctx, &prop, &manager, tk09.ID, []inventory.PackagePriceInput{
		{UnitTypeID: new(ut.ID), ArrivalFrom: pkgDate(2026, 6, 1), ArrivalTo: pkgDate(2026, 6, 15), MinPax: new(1), MaxPax: new(3), Amount: numeric.MustParse("100.00")},
		{UnitTypeID: new(ut.ID), ArrivalFrom: pkgDate(2026, 6, 10), ArrivalTo: pkgDate(2026, 6, 20), MinPax: new(3), MaxPax: new(5), Amount: numeric.MustParse("200.00")},
	}, models.AllWeekdays()); !errors.Is(err, inventory.ErrPackagePricingOverlap) {
		t.Fatalf("expected overlap rejection, got %v", err)
	}
}

func TestDerivedPackageAndNightsLock(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	prop := client.Create(factories.Property)
	manager := fixtures.CreateStaffWithRole(t, client, prop, models.RoleManager)
	ut := client.Create(factories.UnitType.For("property", prop))
	parent := createPackagePlanForTest(t, client, prop, &manager, ut, "Base 2N", 2, models.PackageUnitPerUnit)
	_ = inventory.SavePackagePricing(ctx, &prop, &manager, parent.ID, []inventory.PackagePriceInput{
		{UnitTypeID: new(ut.ID), ArrivalFrom: pkgDate(2026, 6, 1), ArrivalTo: pkgDate(2026, 6, 30), Amount: numeric.MustParse("1200.00")},
	}, models.AllWeekdays())
	if _, err := inventory.CreateDerivedRatePlan(ctx, &prop, &manager, parent.ID, "Bad Amount", []int64{ut.ID}, inventory.RateAdjustment{
		Kind: models.DeriveRateAmount, Value: new(numeric.MustParse("-100.00")),
	}); err == nil {
		t.Fatalf("expected amount derivation refused for package")
	}
	child, err := inventory.CreateDerivedRatePlan(ctx, &prop, &manager, parent.ID, "Member -10%", []int64{ut.ID}, inventory.RateAdjustment{
		Kind: models.DeriveRatePercent, Value: new(numeric.MustParse("-10.00")),
	})
	if err != nil || child.FixedNights == nil || *child.FixedNights != 2 {
		t.Fatalf("derived package failed: %+v, err=%v", child, err)
	}
	dq, err := inventory.QuoteStay(ctx, child, ut, pkgDate(2026, 6, 10), pkgDate(2026, 6, 12), 2, 0)
	if err != nil || dq.Total.String() != "1080.00" || dq.Nights[0].Amount.String() != "540.00" || dq.Nights[1].Amount.String() != "540.00" {
		t.Fatalf("derived package quote mismatch: %+v, err=%v", dq, err)
	}
	if _, err := inventory.UpdateRatePlan(ctx, &prop, &manager, parent.ID, inventory.RatePlanInput{
		Name: parent.Name, PricingBasis: models.PricingPackage, UnitTypeIDs: []int64{ut.ID},
		Package: inventory.PackageRateSettings{FixedNights: new(3), PackageUnit: new(models.PackageUnitPerUnit)},
	}); !errors.Is(err, inventory.ErrPackageNightsLocked) {
		t.Fatalf("expected nights locked error, got %v", err)
	}
}

func TestDayPackageTK07Quote(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	prop := client.Create(factories.Property)
	manager := fixtures.CreateStaffWithRole(t, client, prop, models.RoleManager)
	ut := client.Create(factories.UnitType.For("property", prop))
	_ = core.SeedPropertyAgeGroups(ctx, prop.ID)
	groups, _ := core.PropertyAgeGroups(ctx, prop.ID)
	tk07, err := inventory.CreateRatePlan(ctx, &prop, &manager, inventory.RatePlanInput{
		Name: "TK07 Day Tour", PricingBasis: models.PricingPackage, SingleSupplement: numeric.MustParse("288.00"),
		UnitTypeIDs: []int64{ut.ID},
		Package:     inventory.PackageRateSettings{FixedNights: new(0), PackageUnit: new(models.PackageUnitPerGuest)},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := inventory.SaveChildPrices(ctx, prop.ID, tk07.ID, &manager, []inventory.ChildPriceInput{
		{AgeGroupID: groups[0].ID, Pricing: models.AgePriceFree},
		{AgeGroupID: groups[1].ID, Pricing: models.AgePriceFixed, Value: new(numeric.MustParse("318.00"))},
	}); err != nil {
		t.Fatal(err)
	}
	from, to := pkgDate(2026, 6, 1), pkgDate(2026, 6, 30)
	if err := inventory.SavePackagePricing(ctx, &prop, &manager, tk07.ID, []inventory.PackagePriceInput{
		{ArrivalFrom: from, ArrivalTo: to, MaxPax: new(2), Amount: numeric.MustParse("398.00"), ChildAmounts: map[int64]numeric.Decimal{groups[1].ID: numeric.MustParse("318.00")}},
		{ArrivalFrom: from, ArrivalTo: to, MinPax: new(3), MaxPax: new(5), Amount: numeric.MustParse("344.00"), ChildAmounts: map[int64]numeric.Decimal{groups[1].ID: numeric.MustParse("275.00")}},
		{ArrivalFrom: from, ArrivalTo: to, MinPax: new(6), MaxPax: new(8), Amount: numeric.MustParse("290.00"), ChildAmounts: map[int64]numeric.Decimal{groups[1].ID: numeric.MustParse("232.00")}},
	}, models.AllWeekdays()); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		adults int
		ages   []int
		want   string
		paying int
	}{
		{2, nil, "796.00", 2},
		{1, nil, "686.00", 1},
		{1, []int{6}, "716.00", 2},
		{2, []int{8, 2}, "963.00", 3},
		{6, nil, "1740.00", 6},
	} {
		b, err := inventory.QuoteDayPackage(ctx, tk07, pkgDate(2026, 6, 10), tc.adults, tc.ages)
		if err != nil || b.Total.String() != tc.want || b.PayingPax != tc.paying {
			t.Fatalf("TK07 %dA %v: got %s for %d paying guests (err=%v), want %s for %d", tc.adults, tc.ages, b.Total, b.PayingPax, err, tc.want, tc.paying)
		}
	}
	if _, err := inventory.QuoteDayPackage(ctx, tk07, pkgDate(2026, 6, 10), 9, nil); !errors.Is(err, inventory.ErrPackagePriceMissing) {
		t.Fatalf("9 pax should be rejected, got %v", err)
	}
}

func TestPackageDormPricesOneBedPerPayingGuest(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	prop := client.Create(factories.Property)
	manager := fixtures.CreateStaffWithRole(t, client, prop, models.RoleManager)
	dorm := client.Create(factories.UnitType.For("property", prop).State(func(_ *factory.Faker, ut *models.UnitType) {
		ut.SellUnit, ut.MaxAdults, ut.BaseOccupancy = models.SellUnitBed, 1, 1
	}))
	if err := core.SeedPropertyAgeGroups(ctx, prop.ID); err != nil {
		t.Fatal(err)
	}
	plan, err := inventory.CreateRatePlan(ctx, &prop, &manager, inventory.RatePlanInput{
		Name: "Dorm package", PricingBasis: models.PricingPackage, SingleSupplement: numeric.MustParse("1455.00"),
		UnitTypeIDs: []int64{dorm.ID},
		Package:     inventory.PackageRateSettings{FixedNights: new(2), PackageUnit: new(models.PackageUnitPerGuest)},
	})
	if err != nil {
		t.Fatal(err)
	}
	from := pkgDate(2026, 6, 10)
	if err := inventory.SavePackagePricing(ctx, &prop, &manager, plan.ID, []inventory.PackagePriceInput{
		{UnitTypeID: &dorm.ID, ArrivalFrom: from, ArrivalTo: from, MinPax: new(3), MaxPax: new(3), Amount: numeric.MustParse("600.00")},
	}, models.AllWeekdays()); err != nil {
		t.Fatal(err)
	}
	lines, err := inventory.ExpandPackageBedLines(ctx, prop.ID, plan, []inventory.PackageLineInput{
		{UnitTypeID: dorm.ID, Adults: 2, ChildAges: []int{2, 8}},
	})
	if err != nil || len(lines) != 3 || len(lines[0].ChildAges) != 1 || lines[0].ChildAges[0] != 2 {
		t.Fatalf("expected two adult beds, one sharing an infant, and a child bed: %+v, err=%v", lines, err)
	}
	quote, err := inventory.QuotePackageLines(ctx, plan, from, lines)
	if err != nil || quote.Total.String() != "1500.00" || quote.PayingPax != 3 {
		t.Fatalf("unexpected dorm package quote: %+v, err=%v", quote, err)
	}
}
