package ledger_test

import (
	"fmt"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions/ledger"
	"app/database/factories"
	"app/models"
	"app/tests"
	"app/tests/fixtures"
)

func TestAutoAssignPrefersDoorLockThenCleanThenGroupAndUnitPosition(t *testing.T) {
	client := tests.New(t)
	f := fixtures.CreateStayFixture(client)
	client = client.ActingAs(&f.User)
	guest := client.Create(factories.Guest.For("property", f.Prop))

	// Make UnitA dirty (no lock), UnitB dirty WITH a door lock, UnitC clean (no lock).
	unitC := client.Create(factories.Unit.For("property", f.Prop).For("unit_type", f.UnitType))
	if _, err := db.Exec(client.Context(), "update units set housekeeping_status = 'dirty', position = 1 where id = ?", f.UnitA.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(client.Context(), "update units set housekeeping_status = 'dirty', position = 2 where id = ?", f.UnitB.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(client.Context(), "update units set housekeeping_status = 'clean', position = 3 where id = ?", unitC.ID); err != nil {
		t.Fatal(err)
	}
	lock := models.DoorLock{PropertyID: f.Prop.ID, UnitID: &f.UnitB.ID, Provider: models.LockProviderTTLock, TTLockLockID: new(int64(9001)), Name: "Lock B"}
	if err := model.Create(client.Context(), &lock); err != nil {
		t.Fatal(err)
	}

	// Booking 1 (no unit picked) picks UnitB (door lock beats clean!).
	in, out := f.Prop.BusinessDate, f.Prop.BusinessDate.AddDays(2)
	s1, err := ledger.CreateStay(client.Context(), &f.Prop, &f.User, ledger.CreateStayInput{
		UnitTypeID: f.UnitType.ID, RatePlanID: f.Plan.ID, GuestID: &guest.ID, ArrivalDate: in, DepartureDate: out, Adults: 2,
	})
	if err != nil {
		t.Fatal(err)
	}
	if s1.UnitID == nil || *s1.UnitID != f.UnitB.ID {
		t.Fatalf("first auto-assign = %v, want UnitB (%d) with door lock", s1.UnitID, f.UnitB.ID)
	}

	// Booking 2 picks UnitC (clean beats dirty!).
	s2, err := ledger.CreateStay(client.Context(), &f.Prop, &f.User, ledger.CreateStayInput{
		UnitTypeID: f.UnitType.ID, RatePlanID: f.Plan.ID, GuestID: &guest.ID, ArrivalDate: in, DepartureDate: out, Adults: 2,
	})
	if err != nil {
		t.Fatal(err)
	}
	if s2.UnitID == nil || *s2.UnitID != unitC.ID {
		t.Fatalf("second auto-assign = %v, want UnitC (%d) clean", s2.UnitID, unitC.ID)
	}

	// Turning auto_assign_units off saves new booking unassigned; check-in fails until assigned, or POST /auto-assign assigns UnitA.
	if _, err := db.Exec(client.Context(), `
		insert into property_settings (property_id, auto_assign_units, created_at, updated_at)
		values (?, false, now(), now())
		on conflict (property_id) do update set auto_assign_units = false
	`, f.Prop.ID); err != nil {
		t.Fatal(err)
	}
	s3, err := ledger.CreateStay(client.Context(), &f.Prop, &f.User, ledger.CreateStayInput{
		UnitTypeID: f.UnitType.ID, RatePlanID: f.Plan.ID, GuestID: &guest.ID, ArrivalDate: in, DepartureDate: out, Adults: 2,
	})
	if err != nil {
		t.Fatal(err)
	}
	if s3.UnitID != nil {
		t.Fatalf("expected unassigned stay when auto_assign_units=false, got %d", *s3.UnitID)
	}
	base3 := fmt.Sprintf("/p/%s/stays/%d", f.Prop.Code, s3.ID)
	client.PostJSON(base3+"/auto-assign", map[string]any{}).AssertRedirect(base3)
	client.AssertDatabaseHas("stays", db.Values{"id": s3.ID, "unit_id": f.UnitA.ID})
}

func TestAssignMoveFromNightCrossTypeAndCheckInLastChanceAutoAssign(t *testing.T) {
	client := tests.New(t)
	f := fixtures.CreateStayFixture(client)
	client = client.ActingAs(&f.User)
	guest := client.Create(factories.Guest.For("property", f.Prop))

	// Split availability across UnitA (night 1 booked) and UnitB (night 2 booked): a 2-night booking saves unassigned.
	in, mid, out := f.Prop.BusinessDate, f.Prop.BusinessDate.AddDays(1), f.Prop.BusinessDate.AddDays(2)
	_, err := ledger.CreateStay(client.Context(), &f.Prop, &f.User, ledger.CreateStayInput{
		UnitTypeID: f.UnitType.ID, UnitID: &f.UnitA.ID, RatePlanID: f.Plan.ID, GuestID: &guest.ID, ArrivalDate: in, DepartureDate: mid, Adults: 2,
	})
	if err != nil {
		t.Fatal(err)
	}
	_, err = ledger.CreateStay(client.Context(), &f.Prop, &f.User, ledger.CreateStayInput{
		UnitTypeID: f.UnitType.ID, UnitID: &f.UnitB.ID, RatePlanID: f.Plan.ID, GuestID: &guest.ID, ArrivalDate: mid, DepartureDate: out, Adults: 2,
	})
	if err != nil {
		t.Fatal(err)
	}
	splitStay, err := ledger.CreateStay(client.Context(), &f.Prop, &f.User, ledger.CreateStayInput{
		UnitTypeID: f.UnitType.ID, RatePlanID: f.Plan.ID, GuestID: &guest.ID, ArrivalDate: in, DepartureDate: out, Adults: 2,
	})
	if err != nil {
		t.Fatal(err)
	}
	if splitStay.UnitID != nil {
		t.Fatalf("expected unassigned stay when no single unit is free whole stay, got %d", *splitStay.UnitID)
	}

	// Regular 2-night stay on UnitA: moving from night 2 to UnitB requires a reason, keeps night 1 on UnitA and moves night 2 to UnitB.
	futureIn, futureMid, futureOut := f.Prop.BusinessDate.AddDays(5), f.Prop.BusinessDate.AddDays(6), f.Prop.BusinessDate.AddDays(7)
	stay := fixtures.CreateBookedStay(t, f, futureIn, futureOut, client)
	base := fmt.Sprintf("/p/%s/stays/%d", f.Prop.Code, stay.ID)

	// Preview JSON returns free units (UnitB).
	client.GetJSON(base + "/unit-assignment?from_night=" + futureMid.String()).AssertOK()

	// Missing reason on a move (already assigned) is refused.
	client.PostJSON(base+"/unit-assignment", map[string]any{
		"unit_id": f.UnitB.ID, "from_night": futureMid.String(), "reason": "",
	}).AssertInvalid("unit_id")

	// With reason, night 1 stays on UnitA and night 2 moves to UnitB.
	client.PostJSON(base+"/unit-assignment", map[string]any{
		"unit_id": f.UnitB.ID, "from_night": futureMid.String(), "reason": "Guest requested higher floor",
	}).AssertRedirect(base)
	client.AssertDatabaseHas("stay_nights", db.Values{"stay_id": stay.ID, "date": futureIn, "unit_id": f.UnitA.ID})
	client.AssertDatabaseHas("stay_nights", db.Values{"stay_id": stay.ID, "date": futureMid, "unit_id": f.UnitB.ID})

	// Cross-type move from night 2 is refused (whole stay required); from arrival succeeds keeping booked prices.
	otherType := client.Create(factories.UnitType.For("property", f.Prop))
	otherUnit := client.Create(factories.Unit.For("property", f.Prop).For("unit_type", otherType))
	client.PostJSON(base+"/unit-assignment", map[string]any{
		"unit_id": otherUnit.ID, "from_night": futureMid.String(), "reason": "Upgrade",
	}).AssertInvalid("unit_id")
	client.PostJSON(base+"/unit-assignment", map[string]any{
		"unit_id": otherUnit.ID, "from_night": futureIn.String(), "reason": "Complimentary upgrade",
	}).AssertRedirect(base)
	client.AssertDatabaseHas("stays", db.Values{"id": stay.ID, "unit_type_id": otherType.ID, "unit_id": otherUnit.ID})
}

func TestCheckInLastChanceAutoAssign(t *testing.T) {
	client := tests.New(t)
	f := fixtures.CreateStayFixture(client)
	client = client.ActingAs(&f.User)

	// Check-in on an unassigned stay auto-assigns as a last chance when auto_assign_units is on and a unit is free.
	unassigned := fixtures.CreateBookedStay(t, f, f.Prop.BusinessDate.AddDays(10), f.Prop.BusinessDate.AddDays(12), client)
	if _, err := db.Exec(client.Context(), "update stays set unit_id = null where id = ?", unassigned.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(client.Context(), "update stay_nights set unit_id = null where stay_id = ?", unassigned.ID); err != nil {
		t.Fatal(err)
	}
	checkedIn, err := ledger.TransitionStayStatus(client.Context(), &f.Prop, &f.User, unassigned.ID, models.StayCheckedIn)
	if err != nil {
		t.Fatal(err)
	}
	if checkedIn.UnitID == nil {
		t.Fatal("expected last-chance auto-assign on check-in to assign a unit")
	}
}
