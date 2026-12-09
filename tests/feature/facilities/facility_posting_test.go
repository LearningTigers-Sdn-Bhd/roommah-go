package facilities_test

import (
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions/ledger"
	"app/models"
)

// postingSetup is an event on 14–15 Oct 2026 with the hall at 500.00 a day and 8% exclusive tax.
func postingSetup(t *testing.T) (world, models.Event, models.Facility) {
	w := newWorld(t)
	hall := w.taxedHall()
	e := w.event("Lim & Tan wedding dinner", models.EventConfirmed, "2026-10-14", "2026-10-15")
	return w, e, hall
}

func on(d string, mutate ...func(*ledger.FacilityBookingInput)) func(*ledger.FacilityBookingInput) {
	return func(in *ledger.FacilityBookingInput) {
		in.BookingDate = day(d)
		for _, m := range mutate {
			m(in)
		}
	}
}

func (w world) line(key string) models.FolioLine {
	w.t.Helper()
	l, err := model.Query[models.FolioLine]().WhereEq("idempotency_key", key).First(w.client.Context())
	if err != nil {
		w.t.Fatalf("line %s: %v", key, err)
	}
	return l
}

func TestPostNowAndReplay(t *testing.T) {
	w, e, hall := postingSetup(t)
	b := w.mustBookEvent(e, input(hall, on("2026-10-15")))
	folio, err := ledger.EventFolio(w.client.Context(), w.prop.ID, e.ID)
	if err != nil {
		t.Fatal(err)
	}

	w.client.ActingAs(w.owner).Post("/p/"+w.prop.Code+"/facility-bookings/"+itoa(b.ID)+"/posting", nil).AssertRedirect("/p/" + w.prop.Code + "/events/" + itoa(e.ID))
	line := w.line(b.PostingKey())
	if line.FolioID != folio.ID || line.Amount.String() != "500.00" || line.Description != "Riverside Hall · 18:00–23:00 · 15 Oct" ||
		line.PostingDate.String() != "2026-10-14" || line.ServiceDate.String() != "2026-10-14" ||
		*line.SourceType != models.FacilityBookingSource || *line.SourceID != b.ID {
		t.Fatalf("line %+v", line)
	}
	tax := w.line(b.PostingKey() + ":tax:" + itoa(*taxID(w, line.ID)))
	if tax.Amount.String() != "40.00" {
		t.Fatalf("tax %s", tax.Amount)
	}

	_, err = ledger.PostFacilityBooking(w.client.Context(), w.prop, w.owner, b.ID)
	w.refusal(err, "facility_booking_already_posted")
	if n := w.count("select count(*) from folio_lines where folio_id = ?", folio.ID); n != 2 {
		t.Fatalf("lines = %d", n)
	}
}

func taxID(w world, parentID int64) *int64 {
	id, err := db.SelectOne[int64](w.client.Context(), "select tax_id from folio_lines where parent_line_id = ?", parentID)
	if err != nil {
		w.t.Fatal(err)
	}
	return &id
}

func TestPostNowRefusesTentativeAndChargedByHand(t *testing.T) {
	w, _, hall := postingSetup(t)
	tentative := w.event("Hold", models.EventTentative, "2026-10-20", "2026-10-20")
	held := w.mustBookEvent(tentative, input(hall))
	byHand := w.facility("BBQ pit", models.FacilityByItem, 3, models.RateBasisSession, "")
	e := w.weddingOn20Oct()
	manual := w.mustBookEvent(e, input(byHand))

	_, err := ledger.PostFacilityBooking(w.client.Context(), w.prop, w.owner, held.ID)
	w.refusal(err, "facility_booking_tentative")
	_, err = ledger.PostFacilityBooking(w.client.Context(), w.prop, w.owner, manual.ID)
	w.refusal(err, "facility_charged_by_hand")
	if n := w.count("select count(*) from folio_lines l join folios f on f.id = l.folio_id where f.property_id = ?", w.prop.ID); n != 0 {
		t.Fatalf("lines = %d", n)
	}
}

func TestNightAuditPostsFacilityCharges(t *testing.T) {
	w, e, hall := postingSetup(t)
	today := w.mustBookEvent(e, input(hall, on("2026-10-14")))
	tomorrow := w.mustBookEvent(e, input(hall, on("2026-10-15")))
	held := w.event("Hold", models.EventTentative, "2026-10-15", "2026-10-15")
	if _, err := db.Exec(w.client.Context(), "update events set starts_on = '2026-10-13' where id = ?", held.ID); err != nil {
		t.Fatal(err)
	}
	tentative := w.mustBookEvent(held, input(hall, on("2026-10-13", at("08:00", "10:00", 1))))

	w.client.ActingAs(w.owner).Post("/p/"+w.prop.Code+"/night-audit", nil).AssertRedirect("/p/" + w.prop.Code + "/night-audit")

	if w.line(today.PostingKey()).ServiceDate.String() != "2026-10-14" {
		t.Fatal("today's booking not posted on its date")
	}
	if n := w.count("select count(*) from folio_lines where idempotency_key in (?, ?)", tomorrow.PostingKey(), tentative.PostingKey()); n != 0 {
		t.Fatalf("posted early or Tentative: %d", n)
	}
	type ex struct {
		Type              string
		FacilityBookingID *int64
	}
	got, err := db.SelectOne[ex](w.client.Context(), "select type, facility_booking_id from night_audit_exceptions where property_id = ?", w.prop.ID)
	if err != nil || got.Type != "facility" || got.FacilityBookingID == nil || *got.FacilityBookingID != tentative.ID {
		t.Fatalf("exception %+v %v", got, err)
	}
}

func TestNightAuditCatchesUpMissedBookings(t *testing.T) {
	w, e, hall := postingSetup(t)
	if _, err := db.Exec(w.client.Context(), "update events set starts_on = '2026-10-13' where id = ?", e.ID); err != nil {
		t.Fatal(err)
	}
	missed := w.mustBookEvent(e, input(hall, on("2026-10-13")))
	w.client.ActingAs(w.owner).Post("/p/"+w.prop.Code+"/night-audit", nil).AssertRedirect("/p/" + w.prop.Code + "/night-audit")
	line := w.line(missed.PostingKey())
	if line.PostingDate.String() != "2026-10-14" || line.ServiceDate.String() != "2026-10-13" {
		t.Fatalf("catch-up line %+v", line)
	}
}

func TestPostedBookingLocksAndCancelReverses(t *testing.T) {
	w, e, hall := postingSetup(t)
	b := w.mustBookEvent(e, input(hall, on("2026-10-14")))
	morning := w.mustBookEvent(e, input(hall, on("2026-10-14", at("08:00", "10:00", 1))))
	ctx := w.client.Context()
	for _, id := range []int64{b.ID, morning.ID} {
		if _, err := ledger.PostFacilityBooking(ctx, w.prop, w.owner, id); err != nil {
			t.Fatal(err)
		}
	}

	_, err := ledger.UpdateFacilityBooking(ctx, w.prop, w.owner, b.ID, input(hall, on("2026-10-14", at("19:00", "23:00", 1))))
	w.refusal(err, "facility_booking_posted")
	if _, err := ledger.UpdateFacilityBooking(ctx, w.prop, w.owner, b.ID, input(hall, on("2026-10-14"), func(in *ledger.FacilityBookingInput) { in.Notes = new("Stage on the left") })); err != nil {
		t.Fatal(err)
	}
	if got := w.booking(b.ID); got.StartsAt != "18:00" || *got.Notes != "Stage on the left" {
		t.Fatalf("booking %+v", got)
	}

	if _, err := ledger.CancelFacilityBooking(ctx, w.prop, w.owner, b.ID); err != nil {
		t.Fatal(err)
	}
	line := w.line(b.PostingKey())
	if w.line("reverse:"+itoa(line.ID)).Amount.String() != "-500.00" {
		t.Fatal("reversal amount")
	}
	if n := w.count("select count(*) from folio_lines where reversal_of_id in (select id from folio_lines where id = ? or parent_line_id = ?)", line.ID, line.ID); n != 2 {
		t.Fatalf("reversals = %d", n)
	}

	if _, err := db.Exec(ctx, "update folios set status = 'closed' where event_id = ?", e.ID); err != nil {
		t.Fatal(err)
	}
	_, err = ledger.CancelFacilityBooking(ctx, w.prop, w.owner, morning.ID)
	w.refusal(err, "folio_not_open")
	if w.booking(morning.ID).Status != models.FacilityBookingConfirmed {
		t.Fatal("cancelled on a closed folio")
	}
}
