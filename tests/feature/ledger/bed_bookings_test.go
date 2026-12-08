package ledger_test

import (
	"errors"
	"fmt"
	"reflect"
	"testing"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/feature"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions/inventory"
	"app/actions/ledger"
	"app/database/factories"
	"app/features"
	"app/models"
	"app/tests"
	"app/tests/fixtures"
)

func TestChildBedBookingPersistsZeroAdults(t *testing.T) {
	client := tests.New(t)
	f := seedDormBookingFixture(t, client)
	day := f.prop.BusinessDate
	path := "/p/" + f.prop.Code + "/stays"
	client.ActingAs(&f.owner).PostJSON(path, map[string]any{
		"unit_type_id": f.dormType.ID, "bed_id": f.beds[0].ID,
		"rate_plan_id": f.bedPlan.ID, "arrival_date": day.String(),
		"departure_date": day.AddDays(1).String(), "adults": 0, "children": 1,
		"child_ages": []int{10}, "guest_name": "Child guest",
	}).AssertRedirectContains(path + "/")
	client.AssertDatabaseHas("stays", db.Values{
		"property_id": f.prop.ID, "bed_id": f.beds[0].ID, "adults": 0, "children": 1,
	})
}

type dormBookingFixture struct {
	prop        models.Property
	owner       models.User
	guest       models.Guest
	dormType    models.UnitType
	dorm        models.Unit
	beds        []models.Bed
	bedPlan     models.RatePlan
	privateType models.UnitType
	privateUnit models.Unit
}

func seedDormBookingFixture(t *testing.T, client *laraveltest.Client) dormBookingFixture {
	t.Helper()
	prop := client.Create(factories.Property)
	owner := fixtures.CreateStaffWithRole(t, client, prop, models.RoleOwner)
	if err := feature.For(&prop).Activate(client.Context(), features.BedRoomTypes); err != nil {
		t.Fatal(err)
	}
	dormType, err := inventory.CreateUnitType(client.Context(), &prop, &owner, inventory.UnitTypeInput{
		Name: "3-Bed Dorm", SellUnit: models.SellUnitBed, MaxAdults: 1, BaseOccupancy: 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	dorm, err := inventory.CreateUnit(client.Context(), &prop, &owner, inventory.UnitInput{UnitTypeID: dormType.ID, Name: "D1"})
	if err != nil {
		t.Fatal(err)
	}
	beds, err := inventory.GenerateBeds(client.Context(), &prop, &owner, inventory.GenerateBedsInput{Count: 3, UnitIDs: []int64{dorm.ID}})
	if err != nil {
		t.Fatal(err)
	}
	bedPlan, err := inventory.CreateRatePlan(client.Context(), &prop, &owner, inventory.RatePlanInput{
		Name: "Bed Rate", PricingBasis: models.PricingPerBed,
		NightlyRate: numeric.MustParse("40.00"), UnitTypeIDs: []int64{dormType.ID},
	})
	if err != nil {
		t.Fatal(err)
	}
	privateType, _ := inventory.CreateUnitType(client.Context(), &prop, &owner, inventory.UnitTypeInput{Name: "Double", MaxAdults: 2, BaseOccupancy: 2})
	privateUnit, _ := inventory.CreateUnit(client.Context(), &prop, &owner, inventory.UnitInput{UnitTypeID: privateType.ID, Name: "101"})
	guest, err := ledger.FindOrCreateGuest(client.Context(), prop.ID, "Aina Booker", nil, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	return dormBookingFixture{
		prop: prop, owner: owner, guest: guest, dormType: dormType, dorm: dorm, beds: beds,
		bedPlan: bedPlan, privateType: privateType, privateUnit: privateUnit,
	}
}

func TestWholeDormBuyoutSplitsOverrideAndBlocksAvailability(t *testing.T) {
	client := tests.New(t)
	f := seedDormBookingFixture(t, client)
	arr, dep := f.prop.BusinessDate, f.prop.BusinessDate.AddDays(2)

	// Whole-dorm buyout with RM 200.00 override across 3 beds -> 66.67, 66.67, 66.66 (matching Estatell WholeDormBookingTest).
	override := numeric.MustParse("200.00")
	reason := "Whole dorm price"
	group, err := ledger.CreateStayGroup(client.Context(), &f.prop, &f.owner, ledger.CreateStayGroupInput{
		BookerID: f.guest.ID, BillingMode: models.BillingMasterPays,
		Units: []ledger.CreateStayInput{{
			UnitTypeID: f.dormType.ID, RatePlanID: f.bedPlan.ID, WholeUnitID: &f.dorm.ID,
			ArrivalDate: arr, DepartureDate: dep, Adults: 1, OverrideTotal: &override, OverrideReason: &reason,
		}},
	})
	if err != nil {
		t.Fatal(err)
	}

	stays, err := model.Query[models.Stay]().WhereEq("stay_group_id", group.ID).OrderBy("id").Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(stays) != 3 {
		t.Fatalf("expected 3 bed stays, got %d", len(stays))
	}
	var gotBedIDs []int64
	var gotTotals []string
	for _, s := range stays {
		if s.WholeUnitID == nil || *s.WholeUnitID != f.dorm.ID {
			t.Fatalf("expected whole_unit_id=%d, got %v", f.dorm.ID, s.WholeUnitID)
		}
		if s.BedID == nil {
			t.Fatalf("expected bed_id assigned on stay %d", s.ID)
		}
		gotBedIDs = append(gotBedIDs, *s.BedID)
		sum, _ := db.SelectOne[numeric.Decimal](client.Context(), "select sum(amount) from stay_nights where stay_id = ?", s.ID)
		gotTotals = append(gotTotals, sum.Round(2).String())
	}
	wantBedIDs := []int64{f.beds[0].ID, f.beds[1].ID, f.beds[2].ID}
	if !reflect.DeepEqual(gotBedIDs, wantBedIDs) {
		t.Fatalf("assigned beds = %v, want %v", gotBedIDs, wantBedIDs)
	}
	if !reflect.DeepEqual(gotTotals, []string{"66.67", "66.67", "66.66"}) {
		t.Fatalf("bed totals = %v, want [66.67 66.67 66.66]", gotTotals)
	}

	avail, _ := inventory.UnitTypeAvailability(client.Context(), f.prop.ID, []int64{f.dormType.ID}, arr, dep)
	if inventory.AvailableForStay(avail[f.dormType.ID]) != 0 {
		t.Fatalf("expected 0 beds available after whole-dorm buyout, got %d", inventory.AvailableForStay(avail[f.dormType.ID]))
	}
}

func TestWholeDormWithoutOverrideRefusalsFreeUnitsAndQuoteEndpoint(t *testing.T) {
	client := tests.New(t)
	f := seedDormBookingFixture(t, client)
	arr, dep := f.prop.BusinessDate, f.prop.BusinessDate.AddDays(2)

	// Quote endpoint with whole_unit override RM 200.00 over 3 beds -> lineTotal 200.00, unitTotal 66.67.
	res := client.ActingAs(&f.owner).PostJSON("/p/"+f.prop.Code+"/stays/quote", map[string]any{
		"unit_type_id": f.dormType.ID, "rate_plan_id": f.bedPlan.ID,
		"arrival_date": arr.String(), "departure_date": dep.String(),
		"adults": 1, "beds": 3, "whole_unit": true, "override_total": "200.00",
	}).AssertOK()
	res.AssertJSONPath("lineTotal", "200.00").AssertJSONPath("unitTotal", "66.67")

	// Whole-dorm must belong to the line's bed unit type.
	if _, err := ledger.CreateStayGroup(client.Context(), &f.prop, &f.owner, ledger.CreateStayGroupInput{
		BookerID: f.guest.ID, BillingMode: models.BillingMasterPays,
		Units: []ledger.CreateStayInput{{
			UnitTypeID: f.dormType.ID, RatePlanID: f.bedPlan.ID, WholeUnitID: &f.privateUnit.ID,
			ArrivalDate: arr, DepartureDate: dep, Adults: 1,
		}},
	}); err == nil {
		t.Fatalf("expected error when picking a private unit for whole dorm")
	}

	// Add a second dorm D2 with 1 bed, book 1 bed in D1 -> D1 cannot be bought out, only D2 appears in free-units wholeUnits.
	d2, _ := inventory.CreateUnit(client.Context(), &f.prop, &f.owner, inventory.UnitInput{UnitTypeID: f.dormType.ID, Name: "D2"})
	d2Bed, _ := inventory.CreateBed(client.Context(), &f.prop, &f.owner, d2.ID, "Bed 1")

	_, err := ledger.CreateStay(client.Context(), &f.prop, &f.owner, ledger.CreateStayInput{
		UnitTypeID: f.dormType.ID, BedID: &f.beds[1].ID, RatePlanID: f.bedPlan.ID,
		ArrivalDate: arr.AddDays(1), DepartureDate: dep.AddDays(1), Adults: 1, GuestName: "Solo Guest",
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ledger.CreateStayGroup(client.Context(), &f.prop, &f.owner, ledger.CreateStayGroupInput{
		BookerID: f.guest.ID, BillingMode: models.BillingMasterPays,
		Units: []ledger.CreateStayInput{{
			UnitTypeID: f.dormType.ID, RatePlanID: f.bedPlan.ID, WholeUnitID: &f.dorm.ID,
			ArrivalDate: arr, DepartureDate: dep, Adults: 1,
		}},
	}); err == nil {
		t.Fatalf("expected whole dorm buyout refused while one bed is booked")
	}

	// Free-units returns only D2 in wholeUnits.
	freeURL := fmt.Sprintf("/p/%s/availability/free-units?unit_type_id=%d&arrival_date=%s&departure_date=%s",
		f.prop.Code, f.dormType.ID, arr.String(), dep.String())
	client.ActingAs(&f.owner).GetJSON(freeURL).AssertOK().
		AssertJSONPath("wholeUnits.0.id", d2.ID).
		AssertJSONPath("wholeUnits.0.label", "D2").
		AssertJSONPath("wholeUnits.0.bedIds.0", d2Bed.ID)

	// Whole-dorm without override on D1 on free dates (3 beds x 2 nights x RM 40 = RM 240).
	assertWholeDormPerBedPrice(t, client, f, dep.AddDays(5), dep.AddDays(7))
}

func assertWholeDormPerBedPrice(t *testing.T, client *laraveltest.Client, f dormBookingFixture, arr, dep date.Date) {
	t.Helper()
	group, err := ledger.CreateStayGroup(client.Context(), &f.prop, &f.owner, ledger.CreateStayGroupInput{
		BookerID: f.guest.ID, BillingMode: models.BillingMasterPays,
		Units: []ledger.CreateStayInput{{
			UnitTypeID: f.dormType.ID, RatePlanID: f.bedPlan.ID, WholeUnitID: &f.dorm.ID,
			ArrivalDate: arr, DepartureDate: dep, Adults: 1,
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	total, _ := db.SelectOne[numeric.Decimal](client.Context(), `
		select sum(sn.amount) from stay_nights sn join stays s on s.id = sn.stay_id where s.stay_group_id = ?
	`, group.ID)
	if !total.Equal(numeric.MustParse("240.00")) {
		t.Fatalf("expected 240.00 for whole dorm without override, got %s", total)
	}
}

func TestBedStaySingleGuestLimitAndBedAssignmentMove(t *testing.T) {
	client := tests.New(t)
	f := seedDormBookingFixture(t, client)
	arr, dep := f.prop.BusinessDate, f.prop.BusinessDate.AddDays(2)

	stay, err := ledger.CreateStay(client.Context(), &f.prop, &f.owner, ledger.CreateStayInput{
		UnitTypeID: f.dormType.ID, BedID: &f.beds[0].ID, RatePlanID: f.bedPlan.ID,
		ArrivalDate: arr, DepartureDate: dep, Adults: 1, GuestID: &f.guest.ID,
	})
	if err != nil {
		t.Fatal(err)
	}

	// Attaching a second guest to a bed stay is refused (ErrBedUnitFull).
	g2, _ := ledger.FindOrCreateGuest(client.Context(), f.prop.ID, "Second Guest", nil, nil, nil)
	if _, err := ledger.ChangeStayGuests(client.Context(), &f.prop, &f.owner, stay.ID, f.guest.ID, []int64{f.guest.ID, g2.ID}); err != ledger.ErrBedUnitFull {
		t.Fatalf("expected ErrBedUnitFull, got %v", err)
	}

	// Move bed from night 2 requires reason; with reason updates night 2 only.
	n2 := arr.AddDays(1)
	if _, err := ledger.AssignStayBed(client.Context(), &f.prop, &f.owner, stay.ID, f.beds[2].ID, &n2, ""); err != ledger.ErrReasonRequired {
		t.Fatalf("expected ErrReasonRequired moving assigned bed, got %v", err)
	}
	if _, err := ledger.AssignStayBed(client.Context(), &f.prop, &f.owner, stay.ID, f.beds[2].ID, &n2, "Guest wants lower bunk"); err != nil {
		t.Fatal(err)
	}
	nights, _ := model.Query[models.StayNight]().WhereEq("stay_id", stay.ID).OrderBy("date").Get(client.Context())
	if *nights[0].BedID != f.beds[0].ID || *nights[1].BedID != f.beds[2].ID {
		t.Fatalf("expected night 1 on bed %d and night 2 on bed %d, got %v and %v", f.beds[0].ID, f.beds[2].ID, nights[0].BedID, nights[1].BedID)
	}
}

func TestBedCountLimitAndAddUnitRejectsWholeDorm(t *testing.T) {
	client := tests.New(t)
	f := seedDormBookingFixture(t, client)
	arr, dep := f.prop.BusinessDate, f.prop.BusinessDate.AddDays(2)

	_, err := ledger.CreateStayGroup(client.Context(), &f.prop, &f.owner, ledger.CreateStayGroupInput{
		BookerID: f.guest.ID, BillingMode: models.BillingMasterPays,
		Units: []ledger.CreateStayInput{{
			UnitTypeID: f.dormType.ID, RatePlanID: f.bedPlan.ID, Beds: 1_000_000,
			ArrivalDate: arr, DepartureDate: dep, Adults: 1,
		}},
	})
	if !errors.Is(err, ledger.ErrBedCountInvalid) {
		t.Fatalf("expected ErrBedCountInvalid, got %v", err)
	}
	if _, err := ledger.QuoteBookingLine(client.Context(), &f.prop, ledger.BookingLineQuoteInput{
		UnitTypeID: f.dormType.ID, RatePlanID: f.bedPlan.ID, ArrivalDate: arr, DepartureDate: dep, Beds: 1_000_000,
	}); !errors.Is(err, ledger.ErrBedCountInvalid) {
		t.Fatalf("expected quote ErrBedCountInvalid, got %v", err)
	}

	group, err := ledger.CreateStayGroup(client.Context(), &f.prop, &f.owner, ledger.CreateStayGroupInput{
		BookerID: f.guest.ID, BillingMode: models.BillingMasterPays,
		Units: []ledger.CreateStayInput{{
			UnitTypeID: f.dormType.ID, RatePlanID: f.bedPlan.ID, ArrivalDate: arr, DepartureDate: dep, Adults: 1,
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ledger.AddStayGroupUnit(client.Context(), &f.prop, &f.owner, group.ID, ledger.CreateStayInput{
		UnitTypeID: f.dormType.ID, RatePlanID: f.bedPlan.ID, WholeUnitID: &f.dorm.ID,
		ArrivalDate: arr, DepartureDate: dep, Adults: 1,
	}); !errors.Is(err, ledger.ErrGroupAddOneLine) {
		t.Fatalf("expected ErrGroupAddOneLine, got %v", err)
	}
}
