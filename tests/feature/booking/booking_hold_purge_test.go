package booking_test

import (
	"fmt"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions/booking"
	"app/commands"
	"app/models"
	"app/tests"
	"app/tests/fixtures"
)

func TestPurgeBookingHoldGuestDetailsClearsExpiredAndConfirmedOnlyAfter30Days(t *testing.T) {
	client := tests.New(t)
	now := time.Date(2026, 12, 9, 3, 50, 0, 0, time.UTC)
	client.TravelTo(now)
	f := fixtures.CreateStayFixture(client)
	ctx := client.Context()

	createHold := func(suffix string, status models.BookingHoldStatus, ageDays int) models.BookingHold {
		t.Helper()
		ts := now.AddDate(0, 0, -ageDays)
		h := models.BookingHold{
			PropertyID:          f.Prop.ID,
			UnitID:              f.UnitA.ID,
			UnitTypeID:          f.UnitType.ID,
			RatePlanID:          f.Plan.ID,
			TokenDigest:         fmt.Sprintf("digest_%s_%d", suffix, f.Prop.ID),
			GuestDetails:        new("encrypted_guest_payload"),
			GuestIPDigest:       new("hashed_ip"),
			Status:              status,
			ArrivalDate:         f.Prop.BusinessDate.AddDays(1),
			DepartureDate:       f.Prop.BusinessDate.AddDays(2),
			Adults:              1,
			Total:               numeric.MustParse("200.00"),
			DueNow:              numeric.MustParse("200.00"),
			QuoteVersion:        "v1",
			CancellationPercent: numeric.MustParse("0"),
			ExpiresAt:           ts.Add(15 * time.Minute),
		}
		if err := model.Create(ctx, &h); err != nil {
			t.Fatal(err)
		}
		_, _ = db.Exec(ctx, "update booking_holds set created_at = ?, updated_at = ? where id = ?", ts, ts, h.ID)
		return h
	}

	oldExpired := createHold("old_exp", models.BookingExpired, 35)
	oldConfirmed := createHold("old_conf", models.BookingConfirmed, 31)
	recentExpired := createHold("new_exp", models.BookingExpired, 10)
	oldHeld := createHold("old_held", models.BookingHeld, 35)

	cleared, err := booking.PurgeBookingHoldGuestDetails(ctx)
	if err != nil || cleared != 2 {
		t.Fatalf("expected 2 holds cleared, got %d err=%v", cleared, err)
	}

	assertCleared := func(id int64, wantCleared bool) {
		t.Helper()
		got, err := model.Find[models.BookingHold](ctx, id)
		if err != nil {
			t.Fatal(err)
		}
		isCleared := got.GuestDetails == nil && got.GuestIPDigest == nil
		if isCleared != wantCleared {
			t.Fatalf("hold %d: wantCleared=%v got details=%v ip=%v", id, wantCleared, got.GuestDetails, got.GuestIPDigest)
		}
	}

	assertCleared(oldExpired.ID, true)
	assertCleared(oldConfirmed.ID, true)
	assertCleared(recentExpired.ID, false)
	assertCleared(oldHeld.ID, false)

	if again, err := booking.PurgeBookingHoldGuestDetails(ctx); err != nil || again != 0 {
		t.Fatalf("expected 0 on second run, got %d err=%v", again, err)
	}
	if err := (&commands.PurgeBookingHoldGuestDetails{}).Run(ctx, nil); err != nil {
		t.Fatal(err)
	}
}
