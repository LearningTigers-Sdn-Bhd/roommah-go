package facilities_test

import (
	"testing"

	"go.laravel.com/feature"
	"go.laravel.com/model"

	"app/actions/ledger"
	"app/actions/operations"
	"app/actions/reports"
	"app/features"
	"app/models"
	"app/tests/fixtures"
)

func TestFacilityCalendarSection(t *testing.T) {
	w := newWorld(t)
	ctx := w.client.Context()
	walk := w.facility("Night Walk", models.FacilityByPerson, 20, models.RateBasisEach, "80.00")
	kayak := w.facility("Kayak", models.FacilityByItem, 3, models.RateBasisEach, "40.00")
	offBooked := w.facility("Old boat", models.FacilityByItem, 2, models.RateBasisDay, "200.00")
	w.facility("Unused", models.FacilityByItem, 1, models.RateBasisDay, "100.00", func(in *ledger.FacilityInput) { in.Active = false })

	ev := w.event("WWF lunch", models.EventConfirmed, "2026-10-20", "2026-10-21")
	held := w.event("Tentative hold", models.EventTentative, "2026-10-20", "2026-10-20")

	w.mustBookEvent(ev, input(walk, at("10:00", "12:00", 8)))
	w.mustBookEvent(ev, input(walk, at("11:00", "13:00", 5)))
	w.mustBookEvent(ev, input(walk, at("13:00", "15:00", 10)))
	w.mustBookEvent(held, input(walk, at("10:00", "11:00", 4)))
	w.mustBookEvent(ev, input(kayak, at("09:00", "11:00", 3)))
	cancelMe := w.mustBookEvent(ev, input(kayak, on("2026-10-21", at("09:00", "11:00", 2))))
	if _, err := ledger.CancelFacilityBooking(ctx, w.prop, w.owner, cancelMe.ID); err != nil {
		t.Fatal(err)
	}
	w.mustBookEvent(ev, input(offBooked, at("08:00", "10:00", 1)))
	if _, err := ledger.UpdateFacility(ctx, w.prop, w.owner, offBooked.ID, ledger.FacilityInput{
		Name: "Old boat", BookedBy: models.FacilityByItem, Capacity: 2, RateBasis: models.RateBasisDay, DefaultAmount: money("200.00"), Active: false,
	}); err != nil {
		t.Fatal(err)
	}

	cal, err := operations.BuildStayCalendar(ctx, w.prop, day("2026-10-14"), 14)
	if err != nil {
		t.Fatal(err)
	}
	if len(cal.Facilities) != 3 {
		t.Fatalf("timeline facilities = %+v, want 3 (active + inactive with live booking)", cal.Facilities)
	}
	byFac := map[int64]operations.CalendarFacilityCell{}
	for _, c := range cal.FacilityCells {
		byFac[c.FacilityID] = c
	}
	if c := byFac[walk.ID]; c.Booked != 13 || c.Full || c.Bookings != 4 || c.Tentative != 1 {
		t.Fatalf("walk cell = %+v, want booked=13 full=false bookings=4 tentative=1", c)
	}
	if c := byFac[kayak.ID]; c.Booked != 3 || !c.Full || c.Bookings != 1 {
		t.Fatalf("kayak cell = %+v, want booked=3 full=true bookings=1", c)
	}

	// Feature off hides facilities on calendar.
	if err := feature.For(w.prop).Deactivate(ctx, features.Facilities); err != nil {
		t.Fatal(err)
	}
	calOff, err := operations.BuildStayCalendar(ctx, w.prop, day("2026-10-14"), 14)
	if err != nil || calOff.Facilities != nil || len(calOff.FacilityCells) != 0 {
		t.Fatalf("calendar with feature off = %+v %v", calOff.Facilities, err)
	}
}

func TestFacilityBookingsReportSectionsAndFilters(t *testing.T) {
	w := newWorld(t)
	ctx := w.client.Context()
	walk := w.facility("Night Walk", models.FacilityByPerson, 20, models.RateBasisEach, "80.00", func(in *ledger.FacilityInput) {
		in.Kind = models.FacilityKindActivity
	})
	hall := w.facility("Riverside Hall", models.FacilityByItem, 1, models.RateBasisDay, "500.00", func(in *ledger.FacilityInput) {
		in.Kind = models.FacilityKindFacility
	})
	stay := fixtures.CreateBookedStay(t, w.fx, day("2026-10-14"), day("2026-10-16"), w.client)
	if err := model.Create(ctx, &models.StayRemark{PropertyID: w.prop.ID, StayID: stay.ID, Kind: models.RemarkDietary, Body: "Vegetarian, no nuts"}); err != nil {
		t.Fatal(err)
	}
	ev := w.event("Borneo Trails group", models.EventConfirmed, "2026-10-14", "2026-10-15")
	held := w.event("Tentative group", models.EventTentative, "2026-10-15", "2026-10-15")

	if _, err := ledger.BookFacilityForStay(ctx, w.prop, w.owner, stay.ID, input(walk, on("2026-10-14", at("20:00", "22:00", 1)))); err != nil {
		t.Fatal(err)
	}
	if _, err := ledger.BookFacilityForStay(ctx, w.prop, w.owner, stay.ID, input(walk, on("2026-10-15", at("20:00", "22:00", 2)), func(in *ledger.FacilityBookingInput) {
		in.Notes = new("Bring torches")
	})); err != nil {
		t.Fatal(err)
	}
	w.mustBookEvent(held, input(walk, on("2026-10-15", at("20:00", "22:00", 15))))
	cancelled := w.mustBookEvent(ev, input(walk, on("2026-10-15", at("20:00", "22:00", 5))))
	if _, err := ledger.CancelFacilityBooking(ctx, w.prop, w.owner, cancelled.ID); err != nil {
		t.Fatal(err)
	}
	w.mustBookEvent(ev, input(hall, on("2026-10-15", at("18:00", "23:00", 1))))

	rep, _ := reports.Find(reports.FacilityBookingsKey)
	res, err := reports.Build(ctx, w.prop, rep, reports.Filters{From: day("2026-10-14"), To: day("2026-10-15"), FacilityTab: "all"})
	if err != nil || len(res.Sections) != 3 {
		t.Fatalf("sections = %+v %v", res.Sections, err)
	}
	if res.Sections[0].Note != "1 / 20 people" || res.Sections[1].Note != "17 / 20 people" || res.Sections[2].Note != "1 / 1 item" {
		t.Fatalf("subtotals = %q, %q, %q", res.Sections[0].Note, res.Sections[1].Note, res.Sections[2].Note)
	}
	// Dietary remark shows on stay booking, blank on event booking.
	if res.Sections[1].Rows[0][7] != "Vegetarian, no nuts" || res.Sections[1].Rows[1][7] != "" {
		t.Fatalf("dietary cells = %q, %q", res.Sections[1].Rows[0][7], res.Sections[1].Rows[1][7])
	}

	// Tab & statuses filter (cancelled included in rows, excluded from subtotal).
	resAct, err := reports.Build(ctx, w.prop, rep, reports.Filters{
		From: day("2026-10-15"), To: day("2026-10-15"), FacilityTab: "activities",
		FacilityIDs: []int64{walk.ID}, FacilityStatuses: []string{"confirmed", "cancelled"},
	})
	if err != nil || len(resAct.Sections) != 1 || len(resAct.Sections[0].Rows) != 2 || resAct.Sections[0].Note != "2 / 20 people" {
		t.Fatalf("filtered activities = %+v %v", resAct.Sections, err)
	}

	// HTTP route works when feature on, 404 when feature off.
	url := "/p/" + w.prop.Code + "/reports/facility-bookings?from=2026-10-15&to=2026-10-15"
	w.client.ActingAs(w.owner).Get(url).AssertOK()
	if err := feature.For(w.prop).Deactivate(ctx, features.Facilities); err != nil {
		t.Fatal(err)
	}
	w.client.ActingAs(w.owner).Get(url).AssertNotFound()
}
