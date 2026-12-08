package ledger_test

import (
	"errors"
	"fmt"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/factory"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions/access"
	"app/actions/core"
	"app/actions/inventory"
	"app/actions/ledger"
	"app/actions/operations"
	"app/database/factories"
	"app/models"
	"app/tests"
	"app/tests/fixtures"
)

func pkgDate(y, m, day int) date.Date {
	return date.Date{Year: y, Month: time.Month(m), Day: day}
}

func setupPackageLedgerWorld(t *testing.T, client *laraveltest.Client, nights int, pkgUnit models.PackageUnit) (models.Property, models.User, models.UnitType, models.Unit, models.RatePlan) {
	t.Helper()
	ctx := client.Context()
	prop := client.Create(factories.Property.State(func(_ *factory.Faker, p *models.Property) {
		p.BusinessDate = pkgDate(2026, 6, 10)
	}))
	owner := fixtures.CreateStaffWithRole(t, client, prop, models.RoleOwner)
	if err := access.SeedCatalogues(ctx, &prop); err != nil {
		t.Fatal(err)
	}
	ut := client.Create(factories.UnitType.For("property", prop).State(func(_ *factory.Faker, u *models.UnitType) {
		u.BaseOccupancy, u.MaxAdults, u.MaxChildren = 2, 4, 4
	}))
	unit := client.Create(factories.Unit.For("property", prop).For("unit_type", ut))
	plan, err := inventory.CreateRatePlan(ctx, &prop, &owner, inventory.RatePlanInput{
		Name: "Package Plan", PricingBasis: models.PricingPackage, UnitTypeIDs: []int64{ut.ID},
		Package: inventory.PackageRateSettings{FixedNights: new(nights), PackageUnit: new(pkgUnit)},
	})
	if err != nil {
		t.Fatal(err)
	}
	return prop, owner, ut, unit, plan
}

func TestNightChargesPostInclusionsAndCorrect(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	prop := client.Create(factories.Property.State(func(_ *factory.Faker, p *models.Property) { p.BusinessDate = pkgDate(2026, 6, 10) }))
	owner := fixtures.CreateStaffWithRole(t, client, prop, models.RoleOwner)
	_ = access.SeedCatalogues(ctx, &prop)
	ut := client.Create(factories.UnitType.For("property", prop))
	unit := client.Create(factories.Unit.For("property", prop).For("unit_type", ut))
	plan := client.Create(factories.RatePlan.For("property", prop).For("unit_type", ut).State(func(_ *factory.Faker, p *models.RatePlan) {
		p.NightlyRate = numeric.MustParse("300.00")
	}))
	bfst, err := access.CreateChargeItem(ctx, &prop, &owner, access.ChargeItemInput{
		Name: "Breakfast", Code: "BFST", Category: models.CatFee, ChargingUnit: models.ChargingPerGuestNight, Active: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	_, _ = inventory.SaveRatePlanInclusions(ctx, &prop, &owner, plan.ID, []inventory.InclusionInput{{
		ChargeItemID: bfst.ID, ChargingUnit: models.ChargingPerGuestNight, Quantity: 1,
		AllocatedAmount: numeric.MustParse("25.00"), StartsOn: models.InclusionStartArrivalDay, EndsOn: models.InclusionEndDepartureDay,
	}})
	stay, err := ledger.CreateStay(ctx, &prop, &owner, ledger.CreateStayInput{
		UnitTypeID: ut.ID, UnitID: &unit.ID, RatePlanID: plan.ID,
		ArrivalDate: pkgDate(2026, 6, 10), DepartureDate: pkgDate(2026, 6, 11), Adults: 2, GuestName: "Guest A",
	})
	if err != nil {
		t.Fatal(err)
	}
	_, _ = ledger.TransitionStayStatus(ctx, &prop, &owner, stay.ID, models.StayCheckedIn)
	if _, err := ledger.PostNightCharge(ctx, &prop, &owner, stay.ID, nil); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseHas("folio_lines", db.Values{"source_type": "stay_night", "amount": "250.00"})
	client.AssertDatabaseHas("folio_lines", db.Values{"source_type": "stay_night_inclusion", "amount": "50.00", "charge_item_id": bfst.ID})
	stat, err := ledger.SnapshotDailyStatistics(ctx, prop.ID, pkgDate(2026, 6, 10))
	if err != nil || stat.RoomRevenue.String() != "250.00" {
		t.Fatalf("expected room revenue 250.00, got %+v, err=%v", stat, err)
	}
	night, _ := model.Query[models.StayNight]().WhereEq("stay_id", stay.ID).First(ctx)
	if _, err := ledger.ChangeNightPrice(ctx, &prop, &owner, stay.ID, []int64{night.ID}, numeric.MustParse("350.00"), "Rate fix"); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseHas("folio_lines", db.Values{"source_type": "stay_night", "amount": "300.00"})
}

func TestFixPackageNightPriceUnchargedRespread(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	prop, owner, ut, unit, plan := setupPackageLedgerWorld(t, client, 3, models.PackageUnitPerUnit)
	_ = inventory.SavePackagePricing(ctx, &prop, &owner, plan.ID, []inventory.PackagePriceInput{
		{UnitTypeID: new(ut.ID), ArrivalFrom: pkgDate(2026, 6, 1), ArrivalTo: pkgDate(2026, 6, 30), Amount: numeric.MustParse("1760.00")},
	}, models.AllWeekdays())
	stay, err := ledger.CreateStay(ctx, &prop, &owner, ledger.CreateStayInput{
		UnitTypeID: ut.ID, UnitID: &unit.ID, RatePlanID: plan.ID,
		ArrivalDate: pkgDate(2026, 6, 10), DepartureDate: pkgDate(2026, 6, 13), Adults: 2, GuestName: "Diver",
	})
	if err != nil {
		t.Fatal(err)
	}
	_, _ = ledger.TransitionStayStatus(ctx, &prop, &owner, stay.ID, models.StayCheckedIn)
	prop.BusinessDate = pkgDate(2026, 6, 11)
	_, _ = db.Exec(ctx, "update properties set business_date = ? where id = ?", prop.BusinessDate, prop.ID)
	nights, _ := model.Query[models.StayNight]().WhereEq("stay_id", stay.ID).OrderBy("date").Get(ctx)
	if _, err := ledger.PostNightCharge(ctx, &prop, &owner, stay.ID, &nights[1].Date); err != nil {
		t.Fatal(err)
	}
	meals, _ := access.CreateChargeItem(ctx, &prop, &owner, access.ChargeItemInput{Name: "Meals", Code: "MEAL", Category: models.CatFee, ChargingUnit: models.ChargingPerGuestNight, Active: true})
	boat, _ := access.CreateChargeItem(ctx, &prop, &owner, access.ChargeItemInput{Name: "Boat", Code: "BOAT", Category: models.CatFee, ChargingUnit: models.ChargingPerGuest, Active: true})
	dive, _ := access.CreateChargeItem(ctx, &prop, &owner, access.ChargeItemInput{Name: "Dive", Code: "DIVE", Category: models.CatFee, ChargingUnit: models.ChargingPerGuest, Active: true})
	_, _ = inventory.SaveRatePlanInclusions(ctx, &prop, &owner, plan.ID, []inventory.InclusionInput{
		{ChargeItemID: meals.ID, ChargingUnit: models.ChargingPerGuestNight, Quantity: 1, AllocatedAmount: numeric.MustParse("100.00"), StartsOn: models.InclusionStartArrivalDay, EndsOn: models.InclusionEndDepartureDay},
		{ChargeItemID: boat.ID, ChargingUnit: models.ChargingPerGuest, Quantity: 1, AllocatedAmount: numeric.MustParse("160.00"), StartsOn: models.InclusionStartArrivalDay, EndsOn: models.InclusionEndDepartureDay},
		{ChargeItemID: dive.ID, ChargingUnit: models.ChargingPerGuest, Quantity: 1, AllocatedAmount: numeric.MustParse("200.00"), StartsOn: models.InclusionStartArrivalDay, EndsOn: models.InclusionEndDepartureDay},
	})
	bd := models.BusinessDate{PropertyID: prop.ID, Date: pkgDate(2026, 6, 10), Status: models.BusinessDateOpen}
	_ = model.Create(ctx, &bd)
	audit := models.NightAudit{PropertyID: prop.ID, BusinessDateID: bd.ID, Trigger: models.AuditTriggerManual, Status: models.AuditStatusCompleted}
	_ = model.Create(ctx, &audit)
	ex := models.NightAuditException{PropertyID: prop.ID, NightAuditID: audit.ID, Step: "post_room_charges", StayID: new(stay.ID), Type: "room_charge", Message: inventory.ErrInclusionExceedsNightAmount.Error()}
	_ = model.Create(ctx, &ex)

	prev, err := ledger.PreviewFixPackageNightPrice(ctx, &prop, ex.ID, false)
	if err != nil || prev.WholeStay || len(prev.Nights) != 2 || prev.Nights[0].NewAmount != "946.67" || prev.Nights[1].NewAmount != "226.66" {
		t.Fatalf("unexpected fix-price preview: %+v, err=%v", prev, err)
	}
	if err := ledger.FixPackageNightPrice(ctx, &prop, &owner, ex.ID, false); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseHas("folio_lines", db.Values{"source_type": "stay_night", "source_id": nights[0].ID, "amount": "26.67"})
	client.AssertDatabaseHas("activity_logs", db.Values{"event": "reservation.package_nights_respread", "subject_id": stay.ID})
}

func TestPackageTimelineDatesAndPartyChange(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	prop, owner, ut, unit, plan := setupPackageLedgerWorld(t, client, 2, models.PackageUnitPerGuest)
	extra := client.Create(factories.RatePlan.For("property", prop).For("unit_type", ut).State(func(_ *factory.Faker, p *models.RatePlan) {
		p.NightlyRate = numeric.MustParse("200.00")
	}))
	_ = inventory.SavePackagePricing(ctx, &prop, &owner, plan.ID, []inventory.PackagePriceInput{
		{UnitTypeID: new(ut.ID), ArrivalFrom: pkgDate(2026, 6, 1), ArrivalTo: pkgDate(2026, 6, 30), Amount: numeric.MustParse("600.00")},
	}, models.AllWeekdays())
	stay, err := ledger.CreateStay(ctx, &prop, &owner, ledger.CreateStayInput{
		UnitTypeID: ut.ID, UnitID: &unit.ID, RatePlanID: plan.ID,
		ArrivalDate: pkgDate(2026, 6, 10), DepartureDate: pkgDate(2026, 6, 12), Adults: 2, GuestName: "Pkg Guest",
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := operations.UpdateStayTimeline(ctx, &prop, &owner, stay.ID, operations.TimelineEditInput{
		ArrivalDate: pkgDate(2026, 6, 10), DepartureDate: pkgDate(2026, 6, 13), UnitID: unit.ID,
	}); !errors.Is(err, ledger.ErrPackageExtraPlanMissing) {
		t.Fatalf("expected extra plan missing error, got %v", err)
	}
	_, _ = inventory.UpdateRatePlan(ctx, &prop, &owner, plan.ID, inventory.RatePlanInput{
		Name: plan.Name, PricingBasis: models.PricingPackage, UnitTypeIDs: []int64{ut.ID},
		Package: inventory.PackageRateSettings{
			FixedNights: new(2), PackageUnit: new(models.PackageUnitPerGuest),
			ExtraNightRatePlanID: new(extra.ID), DropOutPricing: new(models.PackageDropOutKeepPrice),
		},
	})
	if _, err := operations.UpdateStayTimeline(ctx, &prop, &owner, stay.ID, operations.TimelineEditInput{
		ArrivalDate: pkgDate(2026, 6, 10), DepartureDate: pkgDate(2026, 6, 13), UnitID: unit.ID,
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := ledger.ChangeStayParty(ctx, &prop, &owner, stay.ID, 3, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := ledger.ChangeStayParty(ctx, &prop, &owner, stay.ID, 2, nil); err != nil {
		t.Fatal(err)
	}
	nights, _ := model.Query[models.StayNight]().WhereEq("stay_id", stay.ID).OrderBy("date").Get(ctx)
	if len(nights) != 3 || nights[0].Amount.String() != "900.00" || nights[1].Amount.String() != "900.00" || nights[2].Amount.String() != "200.00" {
		t.Fatalf("unexpected package nights after party change: %+v", nights)
	}
}

func TestDayPackageDayUsePathAndPackageActivities(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	prop, owner, ut, unit, dayPkg := setupPackageLedgerWorld(t, client, 0, models.PackageUnitPerGuest)
	if err := core.SeedPropertyAgeGroups(ctx, prop.ID); err != nil {
		t.Fatal(err)
	}
	if err := core.SeedPlanChildPrices(ctx, prop.ID, dayPkg.ID); err != nil {
		t.Fatal(err)
	}
	lunch, _ := access.CreateChargeItem(ctx, &prop, &owner, access.ChargeItemInput{Name: "Lunch", Code: "LNCH", Category: models.CatFee, ChargingUnit: models.ChargingPerGuest, Active: true})
	_, _ = inventory.SaveRatePlanInclusions(ctx, &prop, &owner, dayPkg.ID, []inventory.InclusionInput{{
		ChargeItemID: lunch.ID, ChargingUnit: models.ChargingPerGuest, Quantity: 1,
		AllocatedAmount: numeric.MustParse("50.00"), StartsOn: models.InclusionStartArrivalDay, EndsOn: models.InclusionEndDepartureDay,
	}})
	_ = inventory.SavePackagePricing(ctx, &prop, &owner, dayPkg.ID, []inventory.PackagePriceInput{
		{ArrivalFrom: pkgDate(2026, 6, 1), ArrivalTo: pkgDate(2026, 6, 30), MinPax: new(1), MaxPax: new(4), Amount: numeric.MustParse("343.00")},
	}, models.AllWeekdays())
	offersURL := fmt.Sprintf("/p/%s/stays/day-use-offers?unit_type_id=%d&rate_plan_id=%d&date=2026-06-10&start_time=09:00&hours=6&adults=2&child_ages%%5B0%%5D=2", prop.Code, ut.ID, dayPkg.ID)
	client.ActingAs(&owner).Get(offersURL).AssertOK().AssertJSONPath("dayPackageQuote.total", "686.00")
	client.ActingAs(&owner).Get(fmt.Sprintf("/p/%s/stays/create", prop.Code)).AssertOK().AssertInertia("Stays/Create")
	dayStay, err := ledger.CreateStay(ctx, &prop, &owner, ledger.CreateStayInput{
		StayType: models.StayDayUse, UnitTypeID: ut.ID, UnitID: &unit.ID, RatePlanID: dayPkg.ID,
		ArrivalDate: pkgDate(2026, 6, 10), StartTime: "09:00", Hours: 6, Adults: 2, GuestName: "Day Tour Guest",
	})
	if err != nil || dayStay.DayUseAmount.String() != "686.00" {
		t.Fatalf("day package stay failed: %+v, err=%v", dayStay, err)
	}
	if _, err := ledger.TransitionStayStatus(ctx, &prop, &owner, dayStay.ID, models.StayCheckedIn); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseHas("folio_lines", db.Values{"idempotency_key": fmt.Sprintf("dayuse:%d", dayStay.ID), "amount": "586.00"})
	client.AssertDatabaseHas("folio_lines", db.Values{"source_type": "stay_day_use_inclusion", "amount": "100.00", "charge_item_id": lunch.ID})

	pkg2n, _ := inventory.CreateRatePlan(ctx, &prop, &owner, inventory.RatePlanInput{
		Name: "Activity 2N", PricingBasis: models.PricingPackage, UnitTypeIDs: []int64{ut.ID},
		Package: inventory.PackageRateSettings{FixedNights: new(2), PackageUnit: new(models.PackageUnitPerUnit)},
	})
	_ = inventory.SavePackagePricing(ctx, &prop, &owner, pkg2n.ID, []inventory.PackagePriceInput{
		{UnitTypeID: new(ut.ID), ArrivalFrom: pkgDate(2026, 6, 1), ArrivalTo: pkgDate(2026, 6, 30), Amount: numeric.MustParse("800.00")},
	}, models.AllWeekdays())
	acts, _ := inventory.SaveRatePlanActivities(ctx, &prop, &owner, pkg2n.ID, []inventory.PackageActivityInput{
		{ChargeItemID: lunch.ID, Name: "Reef Tour", DayOffset: 1, StartsAt: new("09:00"), EndsAt: new("12:00"), IsDefaultSelected: true},
	})
	actStay, err := ledger.CreateStay(ctx, &prop, &owner, ledger.CreateStayInput{
		UnitTypeID: ut.ID, RatePlanID: pkg2n.ID, ArrivalDate: pkgDate(2026, 6, 11), DepartureDate: pkgDate(2026, 6, 13),
		Adults: 2, GuestName: "Activity Guest",
		PackageActivities: []ledger.StayPackageActivityInput{{RatePlanActivityID: acts[0].ID, ActivityDate: pkgDate(2026, 6, 12), Quantity: 2}},
	})
	if err != nil {
		t.Fatal(err)
	}
	savedActs, _ := ledger.StayPackageActivities(ctx, prop.ID, actStay.ID)
	if len(savedActs) != 1 || !savedActs[0].IncludedInPackage || savedActs[0].Name != "Reef Tour" {
		t.Fatalf("unexpected stay package activities: %+v", savedActs)
	}
	remaining, err := inventory.SaveRatePlanActivities(ctx, &prop, &owner, pkg2n.ID, nil)
	if err != nil || len(remaining) != 0 {
		t.Fatalf("removed suggestion must be hidden: %+v, err=%v", remaining, err)
	}
	client.AssertDatabaseHas("rate_plan_activities", db.Values{"id": acts[0].ID, "active": false})
	client.AssertDatabaseHas("stay_package_activities", db.Values{"stay_id": actStay.ID, "rate_plan_activity_id": acts[0].ID})

}
