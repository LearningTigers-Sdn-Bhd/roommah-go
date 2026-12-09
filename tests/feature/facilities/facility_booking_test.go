package facilities_test

import (
	"testing"

	"go.laravel.com/db"

	"app/actions/ledger"
	"app/models"
)

func TestFacilityRateQuantities(t *testing.T) {
	person, item := models.FacilityByPerson, models.FacilityByItem
	cases := []struct {
		got, want int
	}{
		{models.RateBasisHour.Quantity("09:00", "11:30", 4, person, false), 3},
		{models.RateBasisEach.Quantity("09:00", "11:30", 4, person, false), 4},
		{models.RateBasisDay.Quantity("09:00", "11:30", 4, person, false), 1},
		{models.RateBasisHour.Quantity("09:00", "11:00", 3, item, false), 6},
		{models.RateBasisSession.Quantity("18:00", "22:00", 2, item, false), 2},
		{models.RateBasisDay.Quantity("09:00", "17:00", 1, item, false), 1},
		{models.RateBasisEach.Quantity("16:00", "18:00", 6, person, true), 1},
	}
	for i, c := range cases {
		if c.got != c.want {
			t.Fatalf("case %d: quantity %d, want %d", i, c.got, c.want)
		}
	}
	for got, want := range map[string]string{
		models.RateBasisHour.Breakdown("09:00", "11:30", 4, person, false): "3 hours",
		models.RateBasisHour.Breakdown("09:00", "11:00", 3, item, false):   "3 items × 2 hours",
		models.RateBasisEach.Breakdown("09:00", "11:00", 1, item, false):   "1 item",
		models.RateBasisEach.Breakdown("16:00", "18:00", 6, person, true):  "Private · 6 people",
	} {
		if got != want {
			t.Fatalf("breakdown %q, want %q", got, want)
		}
	}
}

func TestItemFacilityClashAndTouchingTimes(t *testing.T) {
	w := newWorld(t)
	hall := w.hall()
	wedding := w.weddingOn20Oct()
	meeting := w.event("Sabah Tourism meeting", models.EventConfirmed, "2026-10-20", "2026-10-20")

	first := w.mustBookEvent(wedding, input(hall))
	_, clash := w.bookEvent(meeting, input(hall, at("20:00", "22:00", 1)))
	_, before := w.bookEvent(meeting, input(hall, at("09:00", "18:00", 1)))

	if first.Status != models.FacilityBookingConfirmed || first.UnitAmount.String() != "1500.00" {
		t.Fatalf("first booking %+v", first)
	}
	w.refusal(clash, "facility_full")
	if clash.Error() != "Riverside Hall is fully booked at that time. Pick another time or fewer places." {
		t.Fatalf("message %q", clash.Error())
	}
	if before != nil {
		t.Fatalf("touching times refused: %v", before)
	}
	if n := w.count("select count(*) from activity_logs where property_id = ? and event = 'facility_bookings.booked'", w.prop.ID); n != 2 {
		t.Fatalf("booked logs = %d", n)
	}
}

func TestPersonFacilityCapacity(t *testing.T) {
	w := newWorld(t)
	kayaks := w.facility("Kayak", models.FacilityByPerson, 20, models.RateBasisEach, "40.00")
	e := w.weddingOn20Oct()
	book := func(from, to string, qty int) error {
		_, err := w.bookEvent(e, input(kayaks, at(from, to, qty)))
		return err
	}
	if err := book("09:00", "11:00", 12); err != nil {
		t.Fatal(err)
	}
	if err := book("11:00", "13:00", 20); err != nil {
		t.Fatal(err)
	}
	w.refusal(book("10:00", "12:00", 9), "facility_full")
	w.refusal(book("10:00", "12:00", 8), "facility_full")
	if err := book("10:00", "10:30", 8); err != nil {
		t.Fatal(err)
	}
}

func TestChildrenAreKeptForPersonBookingsOnly(t *testing.T) {
	w := newWorld(t)
	hall := w.hall()
	kayaks := w.facility("Kayak", models.FacilityByPerson, 20, models.RateBasisEach, "40.00")
	e := w.weddingOn20Oct()
	family := w.mustBookEvent(e, input(kayaks, func(in *ledger.FacilityBookingInput) { in.Quantity, in.Children = 3, 1 }))
	room := w.mustBookEvent(e, input(hall, func(in *ledger.FacilityBookingInput) { in.Children = 1 }))
	if _, err := ledger.UpdateFacilityBooking(w.client.Context(), w.prop, w.owner, family.ID, input(kayaks, func(in *ledger.FacilityBookingInput) { in.Quantity, in.Children = 4, 2 })); err != nil {
		t.Fatal(err)
	}
	if got := w.booking(family.ID); got.Quantity != 4 || got.Children != 2 {
		t.Fatalf("family %+v", got)
	}
	if w.booking(room.ID).Children != 0 {
		t.Fatal("an item booking kept children")
	}
	_, err := w.bookEvent(e, input(kayaks, func(in *ledger.FacilityBookingInput) { in.Quantity, in.Children = 2, 3 }))
	w.refusal(err, "children_over_quantity")
}

func TestTentativeAndConfirmEvent(t *testing.T) {
	w := newWorld(t)
	hall := w.hall()
	held := w.event("Sabah Tourism meeting", models.EventTentative, "2026-10-20", "2026-10-20")
	wedding := w.weddingOn20Oct()

	hold := w.mustBookEvent(held, input(hall))
	if _, err := w.bookEvent(wedding, input(hall)); err != nil {
		t.Fatalf("a Tentative hold blocked: %v", err)
	}
	_, err := ledger.ConfirmEvent(w.client.Context(), w.prop, w.owner, held.ID)
	w.refusal(err, "facility_full")
	if hold.Status != models.FacilityBookingTentative || w.booking(hold.ID).Status != models.FacilityBookingTentative {
		t.Fatal("the hold changed")
	}
	if n := w.count("select count(*) from activity_logs where event = 'events.confirmed' and property_id = ?", w.prop.ID); n != 0 {
		t.Fatal("confirm was logged")
	}

	kayaks := w.facility("Kayak", models.FacilityByPerson, 10, models.RateBasisEach, "40.00")
	ev := w.event("WWF lunch", models.EventTentative, "2026-10-21", "2026-10-21")
	other := w.event("Borneo Trails", models.EventTentative, "2026-10-21", "2026-10-21")
	first := w.mustBookEvent(ev, input(hall, func(in *ledger.FacilityBookingInput) { in.BookingDate = day("2026-10-21") }))
	w.mustBookEvent(ev, input(kayaks, func(in *ledger.FacilityBookingInput) { in.BookingDate, in.Quantity = day("2026-10-21"), 6 }))
	w.mustBookEvent(other, input(kayaks, func(in *ledger.FacilityBookingInput) { in.BookingDate, in.Quantity = day("2026-10-21"), 6 }))
	if _, err := ledger.ConfirmEvent(w.client.Context(), w.prop, w.owner, ev.ID); err != nil {
		t.Fatal(err)
	}
	if w.booking(first.ID).Status != models.FacilityBookingConfirmed {
		t.Fatal("booking not confirmed")
	}
	_, err = ledger.ConfirmEvent(w.client.Context(), w.prop, w.owner, other.ID)
	w.refusal(err, "facility_full")
}

func TestBookingRefusals(t *testing.T) {
	w := newWorld(t)
	hall := w.hall()
	off := w.facility("Old hall", models.FacilityByItem, 1, models.RateBasisDay, "100.00", func(in *ledger.FacilityInput) { in.Active = false })
	walk := w.facility("Night Walk", models.FacilityByPerson, 20, models.RateBasisEach, "80.00")
	if _, err := ledger.AddFacilitySessions(w.client.Context(), w.prop, w.owner, walk.ID, "20:00", "22:00", 0); err != nil {
		t.Fatal(err)
	}
	e := w.weddingOn20Oct()
	cancelled := w.event("Called off", models.EventConfirmed, "2026-10-20", "2026-10-20")
	if _, err := ledger.CancelEvent(w.client.Context(), w.prop, w.owner, cancelled.ID); err != nil {
		t.Fatal(err)
	}

	_, err := w.bookEvent(e, input(off))
	w.refusal(err, "facility_inactive")
	_, err = w.bookEvent(e, input(hall, func(in *ledger.FacilityBookingInput) { in.BookingDate = day("2026-10-21") }))
	w.refusal(err, "booking_outside_event")
	_, err = w.bookEvent(cancelled, input(hall))
	w.refusal(err, "event_not_open")
	_, err = w.bookEvent(e, input(walk, at("19:00", "21:00", 1)))
	w.refusal(err, "facility_session_not_found")
	if _, err := w.bookEvent(e, input(walk, at("20:00", "22:00", 1))); err != nil {
		t.Fatal(err)
	}
	if n := w.count("select count(*) from facility_bookings where property_id = ?", w.prop.ID); n != 1 {
		t.Fatalf("bookings = %d", n)
	}
}

func TestChangedPriceAndChargeByHand(t *testing.T) {
	w := newWorld(t)
	hall := w.hall()
	byHand := w.facility("BBQ pit", models.FacilityByItem, 3, models.RateBasisSession, "")
	e := w.weddingOn20Oct()

	negotiated := w.mustBookEvent(e, input(hall, func(in *ledger.FacilityBookingInput) { in.UnitAmount = money("1200.00") }))
	manual := w.mustBookEvent(e, input(byHand, func(in *ledger.FacilityBookingInput) { in.UnitAmount = money("99.00") }))
	if negotiated.UnitAmount.String() != "1200.00" || manual.UnitAmount != nil {
		t.Fatalf("prices %v %v", negotiated.UnitAmount, manual.UnitAmount)
	}
	type props struct{ ListPrice, Price string }
	got, err := db.SelectOne[props](w.client.Context(), `select properties->>'list_price' as list_price, properties->>'price' as price
		from activity_logs where property_id = ? and event = 'facility_bookings.price_changed'`, w.prop.ID)
	if err != nil || got.ListPrice != "1500.00" || got.Price != "1200.00" {
		t.Fatalf("price log %+v %v", got, err)
	}
}

func TestPrivateBookings(t *testing.T) {
	w := newWorld(t)
	safari := w.facility("River Safari", models.FacilityByPerson, 12, models.RateBasisEach, "120.00", func(in *ledger.FacilityInput) { in.PrivateAmount = money("700.00") })
	noPrivate := w.facility("Night Walk", models.FacilityByPerson, 12, models.RateBasisEach, "80.00")
	e := w.event("Charter", models.EventConfirmed, "2026-10-15", "2026-10-15")
	safariAt := func(qty int, private bool) func(*ledger.FacilityBookingInput) {
		return func(in *ledger.FacilityBookingInput) {
			in.BookingDate, in.StartsAt, in.EndsAt, in.Quantity, in.Private = day("2026-10-15"), "16:00", "18:00", qty, private
		}
	}

	quote, err := ledger.QuoteFacilityBooking(w.client.Context(), w.prop, &e.ID, nil, 0, input(safari, safariAt(6, true)))
	if err != nil || quote.Charge == nil || quote.Charge.Amount.String() != "700.00" || quote.Charge.Breakdown != "Private · 6 people" {
		t.Fatalf("quote %+v %v", quote, err)
	}
	private := w.mustBookEvent(e, input(safari, safariAt(6, true)))
	if !private.Private || private.UnitAmount.String() != "700.00" {
		t.Fatalf("private %+v", private)
	}
	_, err = w.bookEvent(e, input(safari, safariAt(1, false)))
	w.refusal(err, "facility_full")

	e2 := w.event("Shared", models.EventConfirmed, "2026-10-16", "2026-10-16")
	on16 := func(qty int, private bool) func(*ledger.FacilityBookingInput) {
		return func(in *ledger.FacilityBookingInput) { safariAt(qty, private)(in); in.BookingDate = day("2026-10-16") }
	}
	w.mustBookEvent(e2, input(safari, on16(2, false)))
	_, err = w.bookEvent(e2, input(safari, on16(4, true)))
	w.refusal(err, "facility_full")
	_, err = w.bookEvent(e2, input(noPrivate, on16(4, true)))
	w.refusal(err, "facility_private_not_offered")
}
