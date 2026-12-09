package facilities_test

import (
	"testing"

	"go.laravel.com/feature"
	"go.laravel.com/model"

	"app/actions/ledger"
	"app/features"
	"app/models"
	"app/tests/fixtures"
)

func TestStayFacilityBookingChargeToAndScheduledRow(t *testing.T) {
	w := newWorld(t)
	ctx := w.client.Context()
	hall := w.hall()
	stay := fixtures.CreateBookedStay(t, w.fx, day("2026-10-14"), day("2026-10-16"), w.client)

	w.client.ActingAs(w.owner).PostJSON("/p/"+w.prop.Code+"/facility-bookings/quote", map[string]any{
		"stay_id": stay.ID, "facility_id": hall.ID, "booking_date": "2026-10-15",
		"starts_at": "19:00", "ends_at": "22:00", "quantity": 1, "charge_to": "",
	}).AssertOK()

	w.client.ActingAs(w.owner).PostJSON("/p/"+w.prop.Code+"/facility-bookings", map[string]any{
		"stay_id": stay.ID, "facility_id": hall.ID, "booking_date": "2026-10-15",
		"starts_at": "19:00", "ends_at": "22:00", "quantity": 1, "charge_to": "",
	}).AssertRedirect("/p/" + w.prop.Code + "/stays/" + itoa(stay.ID) + "/facilities")

	booked, err := model.Query[models.FacilityBooking]().WhereEq("stay_id", stay.ID).First(ctx)
	if err != nil || booked.Status != models.FacilityBookingConfirmed || booked.UnitAmount.String() != "1500.00" {
		t.Fatalf("stay booking = %+v %v", booked, err)
	}
	stmt, err := ledger.BuildFolioStatement(ctx, w.prop, &stay)
	if err != nil {
		t.Fatal(err)
	}
	foundSched := false
	for _, r := range stmt.Rows {
		if r.ID == "sched-facility-"+itoa(booked.ID) && r.Amount == "1500.00" {
			foundSched = true
		}
	}
	if !foundSched {
		t.Fatalf("scheduled facility row missing: %+v", stmt.Rows)
	}

	otherStay, err := ledger.CreateStay(ctx, w.prop, w.owner, ledger.CreateStayInput{
		UnitTypeID: w.fx.UnitType.ID, UnitID: new(w.fx.UnitB.ID), RatePlanID: w.fx.Plan.ID,
		ArrivalDate: day("2026-10-14"), DepartureDate: day("2026-10-16"), Adults: 1, GuestName: "Other Guest",
	})
	if err != nil {
		t.Fatal(err)
	}
	otherFolio, err := ledger.FindOrCreateFolio(ctx, w.prop, &otherStay)
	if err != nil {
		t.Fatal(err)
	}
	_, err = ledger.BookFacilityForStay(ctx, w.prop, w.owner, stay.ID, input(hall, on("2026-10-16", func(in *ledger.FacilityBookingInput) {
		in.ChargeTo = "f" + itoa(otherFolio.ID)
	})))
	w.refusal(err, "folio_not_of_owner")
}

func TestStayCancelReversesFacilityBookingsAndScope(t *testing.T) {
	w := newWorld(t)
	ctx := w.client.Context()
	hall := w.hall()
	stay := fixtures.CreateBookedStay(t, w.fx, day("2026-10-14"), day("2026-10-16"), w.client)
	booked, err := ledger.BookFacilityForStay(ctx, w.prop, w.owner, stay.ID, input(hall, on("2026-10-15")))
	if err != nil {
		t.Fatal(err)
	}

	w.client.ActingAs(w.owner).Get("/p/" + w.prop.Code + "/stays/" + itoa(stay.ID) + "/facilities").AssertOK()

	if _, err := ledger.PostFacilityBooking(ctx, w.prop, w.owner, booked.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := ledger.TransitionStayStatus(ctx, w.prop, w.owner, stay.ID, models.StayCancelled); err != nil {
		t.Fatal(err)
	}
	if got := w.booking(booked.ID); got.Status != models.FacilityBookingCancelled {
		t.Fatalf("booking not cancelled when stay ended: %+v", got)
	}
	line := w.line(booked.PostingKey())
	if w.line("reverse:"+itoa(line.ID)).Amount.String() != "-1500.00" {
		t.Fatal("posted stay facility booking not reversed on stay cancel")
	}

	_, err = ledger.BookFacilityForStay(ctx, w.prop, w.owner, stay.ID, input(hall, on("2026-10-17")))
	w.refusal(err, "stay_not_live")

	otherFx := fixtures.CreateStayFixture(w.client)
	otherPropStay := fixtures.CreateBookedStay(t, otherFx, day("2026-10-14"), day("2026-10-16"), w.client)
	w.client.ActingAs(w.owner).Get("/p/" + w.prop.Code + "/stays/" + itoa(otherPropStay.ID) + "/facilities").AssertNotFound()
	if err := feature.For(w.prop).Deactivate(ctx, features.Facilities); err != nil {
		t.Fatal(err)
	}
	w.client.ActingAs(w.owner).Get("/p/" + w.prop.Code + "/stays/" + itoa(stay.ID) + "/facilities").AssertNotFound()
}
