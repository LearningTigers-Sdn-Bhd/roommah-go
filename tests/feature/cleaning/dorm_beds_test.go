package cleaning_test

import (
	"fmt"
	"net/url"
	"reflect"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/feature"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions/housekeeping"
	"app/actions/inventory"
	"app/actions/ledger"
	"app/actions/operations"
	"app/database/factories"
	"app/features"
	"app/models"
	"app/tests"
	"app/tests/fixtures"
)

type dormCleaningFixture struct {
	prop     models.Property
	owner    models.User
	cleaner  models.User
	dormType models.UnitType
	dorm     models.Unit
	beds     []models.Bed
	bedPlan  models.RatePlan
}

func seedDormCleaningFixture(t *testing.T, client *laraveltest.Client) dormCleaningFixture {
	t.Helper()
	prop := client.Create(factories.Property)
	owner := fixtures.CreateStaffWithRole(t, client, prop, models.RoleOwner)
	cleaner := fixtures.CreateStaffWithRole(t, client, prop, models.RoleCleaning)
	if err := feature.For(&prop).Activate(client.Context(), features.BedRoomTypes); err != nil {
		t.Fatal(err)
	}
	dormType, _ := inventory.CreateUnitType(client.Context(), &prop, &owner, inventory.UnitTypeInput{
		Name: "Mixed Dorm", SellUnit: models.SellUnitBed, MaxAdults: 1, BaseOccupancy: 1,
	})
	dorm, _ := inventory.CreateUnit(client.Context(), &prop, &owner, inventory.UnitInput{UnitTypeID: dormType.ID, Name: "201"})
	beds, err := inventory.GenerateBeds(client.Context(), &prop, &owner, inventory.GenerateBedsInput{Count: 3, UnitIDs: []int64{dorm.ID}})
	if err != nil {
		t.Fatal(err)
	}
	plan, _ := inventory.CreateRatePlan(client.Context(), &prop, &owner, inventory.RatePlanInput{
		Name: "Bed Rate", PricingBasis: models.PricingPerBed, NightlyRate: numeric.MustParse("45.00"), UnitTypeIDs: []int64{dormType.ID},
	})
	return dormCleaningFixture{prop: prop, owner: owner, cleaner: cleaner, dormType: dormType, dorm: dorm, beds: beds, bedPlan: plan}
}

func TestDormBedStatusesSyncDormSummaryWholeDormUpdateAndBlocks(t *testing.T) {
	client := tests.New(t)
	f := seedDormCleaningFixture(t, client)
	a1, a2, a3 := f.beds[0], f.beds[1], f.beds[2]

	// New bed inherits dorm unit's current status.
	_, _ = db.Exec(client.Context(), "update units set housekeeping_status = 'dirty' where id = ?", f.dorm.ID)
	a4, err := inventory.CreateBed(client.Context(), &f.prop, &f.owner, f.dorm.ID, "A4")
	if err != nil {
		t.Fatal(err)
	}
	if a4.HousekeepingStatus != models.HousekeepingDirty {
		t.Fatalf("expected new bed to start dirty, got %s", a4.HousekeepingStatus)
	}
	_, _ = inventory.ArchiveBed(client.Context(), &f.prop, &f.owner, f.dorm.ID, a4.ID)
	_, _ = db.Exec(client.Context(), "update units set housekeeping_status = 'clean' where id = ?", f.dorm.ID)

	// Dirty if any active bed is dirty; Clean when none is; Inspected when all active beds are inspected.
	if _, err := housekeeping.UpdateBedHousekeepingStatus(client.Context(), &f.prop, &f.owner, f.dorm.ID, a1.ID, models.HousekeepingDirty, true); err != nil {
		t.Fatal(err)
	}
	assertDormStatus(t, client, f.dorm.ID, models.HousekeepingDirty)

	if _, err := housekeeping.UpdateBedHousekeepingStatus(client.Context(), &f.prop, &f.owner, f.dorm.ID, a1.ID, models.HousekeepingClean, true); err != nil {
		t.Fatal(err)
	}
	assertDormStatus(t, client, f.dorm.ID, models.HousekeepingClean)

	_, _ = housekeeping.UpdateBedHousekeepingStatus(client.Context(), &f.prop, &f.owner, f.dorm.ID, a1.ID, models.HousekeepingInspected, true)
	_, _ = housekeeping.UpdateBedHousekeepingStatus(client.Context(), &f.prop, &f.owner, f.dorm.ID, a2.ID, models.HousekeepingInspected, true)
	assertDormStatus(t, client, f.dorm.ID, models.HousekeepingClean)

	_, _ = housekeeping.UpdateBedHousekeepingStatus(client.Context(), &f.prop, &f.owner, f.dorm.ID, a3.ID, models.HousekeepingInspected, true)
	assertDormStatus(t, client, f.dorm.ID, models.HousekeepingInspected)

	// Invalid transition (Inspected -> Clean directly) is refused.
	if _, err := housekeeping.UpdateBedHousekeepingStatus(client.Context(), &f.prop, &f.owner, f.dorm.ID, a3.ID, models.HousekeepingClean, true); err != housekeeping.ErrBedStatusTransitionInvalid {
		t.Fatalf("expected ErrBedStatusTransitionInvalid, got %v", err)
	}

	// Setting whole dorm sets every active bed, leaving archived bed a4 untouched.
	_, _ = housekeeping.UpdateUnitHousekeepingStatus(client.Context(), &f.prop, &f.owner, f.dorm.ID, models.HousekeepingClean, true)
	b1, _ := model.Find[models.Bed](client.Context(), a1.ID)
	b4, _ := model.Find[models.Bed](client.Context(), a4.ID)
	if b1.HousekeepingStatus != models.HousekeepingClean || b4.HousekeepingStatus != models.HousekeepingDirty {
		t.Fatalf("expected active bed clean and archived bed still dirty, got %s and %s", b1.HousekeepingStatus, b4.HousekeepingStatus)
	}

	// Blocked bed refuses status change.
	_, err = inventory.CreateUnitBlock(client.Context(), &f.prop, &f.owner, inventory.UnitBlockInput{
		UnitID: f.dorm.ID, BedID: &a1.ID, Reason: models.BlockMaintenance, StartsOn: f.prop.BusinessDate, EndsOn: f.prop.BusinessDate.AddDays(1),
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := housekeeping.UpdateBedHousekeepingStatus(client.Context(), &f.prop, &f.owner, f.dorm.ID, a1.ID, models.HousekeepingDirty, true); err != housekeeping.ErrBedBlockedForCleaning {
		t.Fatalf("expected ErrBedBlockedForCleaning, got %v", err)
	}

	// HTTP route: cleaner can mark dirty, cannot mark inspected (403), wrong unit gets 404.
	otherUnit, _ := inventory.CreateUnit(client.Context(), &f.prop, &f.owner, inventory.UnitInput{UnitTypeID: f.dormType.ID, Name: "202"})
	client.ActingAs(&f.cleaner).Put(fmt.Sprintf("/p/%s/cleaning/units/%d/beds/%d/status", f.prop.Code, f.dorm.ID, a2.ID), url.Values{"status": {"dirty"}}).
		AssertRedirect("/p/" + f.prop.Code + "/cleaning")
	client.ActingAs(&f.cleaner).Put(fmt.Sprintf("/p/%s/cleaning/units/%d/beds/%d/status", f.prop.Code, f.dorm.ID, a3.ID), url.Values{"status": {"inspected"}}).
		AssertForbidden()
	client.ActingAs(&f.cleaner).Put(fmt.Sprintf("/p/%s/cleaning/units/%d/beds/%d/status", f.prop.Code, otherUnit.ID, a2.ID), url.Values{"status": {"dirty"}}).
		AssertNotFound()
}

func TestDormCheckoutNightAuditAndCleaningBoardCountsAndRemarks(t *testing.T) {
	client := tests.New(t)
	f := seedDormCleaningFixture(t, client)
	a1, a2, a3 := f.beds[0], f.beds[1], f.beds[2]
	s1 := seedDormBoardStays(t, client, f)

	board, err := operations.BuildCleaningBoard(client.Context(), &f.prop, &f.owner, false, true, true)
	if err != nil || len(board.DormUnits) != 1 {
		t.Fatalf("expected 1 dorm unit on board, got %d err=%v", len(board.DormUnits), err)
	}
	du := board.DormUnits[0]
	if du.Dorm.Occupancy != "2 of 3 beds tonight" {
		t.Fatalf("expected '2 of 3 beds tonight', got %q", du.Dorm.Occupancy)
	}
	if !reflect.DeepEqual(du.Dorm.Movements, []string{"1 Due out", "1 Arriving", "1 In house"}) {
		t.Fatalf("movements = %v", du.Dorm.Movements)
	}
	if du.Beds[1].GuestRemark == nil || *du.Beds[1].GuestRemark != "Lower bunk please" {
		t.Fatalf("expected housekeeping remark on A2, got %v", du.Beds[1].GuestRemark)
	}

	if _, err := ledger.TransitionStayStatus(client.Context(), &f.prop, &f.owner, s1.ID, models.StayCheckedOut); err != nil {
		t.Fatal(err)
	}
	b1, _ := model.Find[models.Bed](client.Context(), a1.ID)
	b2, _ := model.Find[models.Bed](client.Context(), a2.ID)
	b3, _ := model.Find[models.Bed](client.Context(), a3.ID)
	if b1.HousekeepingStatus != models.HousekeepingDirty || b2.HousekeepingStatus != models.HousekeepingClean || b3.HousekeepingStatus != models.HousekeepingClean {
		t.Fatalf("expected only a1 dirty after checkout, got a1=%s a2=%s a3=%s", b1.HousekeepingStatus, b2.HousekeepingStatus, b3.HousekeepingStatus)
	}
	assertDormStatus(t, client, f.dorm.ID, models.HousekeepingDirty)

	client.Travel(26 * time.Hour)
	if _, err := ledger.RunNightAudit(client.Context(), &f.prop, &f.owner, models.AuditTriggerManual, false, ""); err != nil {
		t.Fatal(err)
	}
	b2, _ = model.Find[models.Bed](client.Context(), a2.ID)
	b3, _ = model.Find[models.Bed](client.Context(), a3.ID)
	if b3.HousekeepingStatus != models.HousekeepingDirty || b2.HousekeepingStatus != models.HousekeepingClean {
		t.Fatalf("expected a3 dirty and a2 clean after audit, got a3=%s a2=%s", b3.HousekeepingStatus, b2.HousekeepingStatus)
	}
}

func seedDormBoardStays(t *testing.T, client *laraveltest.Client, f dormCleaningFixture) models.Stay {
	t.Helper()
	biz := f.prop.BusinessDate
	a1, a2, a3 := f.beds[0], f.beds[1], f.beds[2]
	s1, err := ledger.CreateStay(client.Context(), &f.prop, &f.owner, ledger.CreateStayInput{
		UnitTypeID: f.dormType.ID, BedID: &a1.ID, RatePlanID: f.bedPlan.ID,
		ArrivalDate: biz.AddDays(-2), DepartureDate: biz, Adults: 1, GuestName: "Due Out Guest",
	})
	if err != nil {
		t.Fatal(err)
	}
	_, _ = ledger.TransitionStayStatus(client.Context(), &f.prop, &f.owner, s1.ID, models.StayCheckedIn)
	if _, err := ledger.CreateStay(client.Context(), &f.prop, &f.owner, ledger.CreateStayInput{
		UnitTypeID: f.dormType.ID, BedID: &a2.ID, RatePlanID: f.bedPlan.ID,
		ArrivalDate: biz, DepartureDate: biz.AddDays(2), Adults: 1, GuestName: "Arriving Guest",
		Remarks: map[models.RemarkKind]string{models.RemarkHousekeeping: "Lower bunk please"},
	}); err != nil {
		t.Fatal(err)
	}
	s3, err := ledger.CreateStay(client.Context(), &f.prop, &f.owner, ledger.CreateStayInput{
		UnitTypeID: f.dormType.ID, BedID: &a3.ID, RatePlanID: f.bedPlan.ID,
		ArrivalDate: biz.AddDays(-1), DepartureDate: biz.AddDays(2), Adults: 1, GuestName: "Stay Over Guest",
	})
	if err != nil {
		t.Fatal(err)
	}
	_, _ = ledger.TransitionStayStatus(client.Context(), &f.prop, &f.owner, s3.ID, models.StayCheckedIn)
	return s1
}

func assertDormStatus(t *testing.T, client *laraveltest.Client, unitID int64, want models.HousekeepingStatus) {
	t.Helper()
	unit, err := model.Find[models.Unit](client.Context(), unitID)
	if err != nil {
		t.Fatal(err)
	}
	if unit.HousekeepingStatus != want {
		t.Fatalf("dorm unit %d housekeeping_status = %s, want %s", unitID, unit.HousekeepingStatus, want)
	}
}
