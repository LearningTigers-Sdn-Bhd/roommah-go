package kiosk_test

import (
	"strconv"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions/kiosk"
	"app/models"
)

func seedWalkInReady(t *testing.T, e kioskEnv, nightlyRate string) {
	t.Helper()
	ctx := e.client.Context()
	if _, err := kiosk.UpdateSettings(ctx, &e.f.Prop, &e.f.User, true, 60); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(ctx, "update rate_plans set nightly_rate = ? where id = ?", nightlyRate, e.f.Plan.ID); err != nil {
		t.Fatal(err)
	}
	src := models.BookingSource{PropertyID: e.f.Prop.ID, Name: "Walk-in", Type: models.SourceWalkIn, IsSystem: true, IsActive: true}
	if err := model.Create(ctx, &src); err != nil {
		t.Fatal(err)
	}
}

func TestKioskWalkInDisabledAndValidation(t *testing.T) {
	e := setupKioskEnv(t)
	api := e.client.WithToken(e.token)
	arrival := e.f.Prop.BusinessDate.String()

	// Disabled walk-in returns empty options and refuses booking.
	api.PostJSON("/api/kiosk/v1/walk-in/quote", map[string]any{
		"arrival": arrival, "nights": 1, "adults": 2, "children": 0,
	}).AssertOK().AssertJSONPath("options", []any{})
	api.PostJSON("/api/kiosk/v1/walk-in/book", map[string]any{
		"room_type_id": strconv.FormatInt(e.f.UnitType.ID, 10), "arrival": arrival, "nights": 1, "adults": 2, "children": 0,
	}).AssertConflict().AssertJSONPath("error.code", "no_room_available")

	// Bad child_ages count, age > 17, or nights > 30 -> 422 no_room_available.
	api.PostJSON("/api/kiosk/v1/walk-in/quote", map[string]any{
		"arrival": arrival, "nights": 1, "adults": 2, "children": 2, "child_ages": []int{5},
	}).AssertUnprocessable().AssertJSONPath("error.code", "no_room_available")
	api.PostJSON("/api/kiosk/v1/walk-in/quote", map[string]any{
		"arrival": arrival, "nights": 1, "adults": 2, "children": 1, "child_ages": []int{18},
	}).AssertUnprocessable().AssertJSONPath("error.code", "no_room_available")
	api.PostJSON("/api/kiosk/v1/walk-in/quote", map[string]any{
		"arrival": arrival, "nights": 31, "adults": 1, "children": 0,
	}).AssertUnprocessable().AssertJSONPath("error.code", "no_room_available")
}

func TestKioskWalkInQuoteBookIdempotencyAndHoldExpiry(t *testing.T) {
	e := setupKioskEnv(t)
	seedWalkInReady(t, e, "155.00")
	ctx := e.client.Context()
	api := e.client.WithToken(e.token)
	arrival := e.f.Prop.BusinessDate.String()

	// Server quotes MYR 155.00 as amount_minor: 15500.
	api.PostJSON("/api/kiosk/v1/walk-in/quote", map[string]any{
		"arrival": arrival, "nights": 1, "adults": 2, "children": 0,
	}).AssertOK().
		AssertJSONPath("options.0.room_type_id", strconv.FormatInt(e.f.UnitType.ID, 10)).
		AssertJSONPath("options.0.total.amount_minor", 15500).
		AssertJSONPath("options.0.total.currency", "MYR").
		AssertJSONPath("options.0.available", true)

	// Book creates a 10-minute unpaid hold; replay with same Idempotency-Key returns original expiry.
	bookReq := struct {
		RoomTypeID string `json:"room_type_id"`
		Arrival    string `json:"arrival"`
		Nights     int    `json:"nights"`
		Adults     int    `json:"adults"`
		Children   int    `json:"children"`
	}{
		RoomTypeID: strconv.FormatInt(e.f.UnitType.ID, 10),
		Arrival:    arrival, Nights: 1, Adults: 2, Children: 0,
	}
	idem := api.WithHeader("Idempotency-Key", "walkin-1")
	first := idem.PostJSON("/api/kiosk/v1/walk-in/book", bookReq).AssertOK()
	booked := decodeBody[kiosk.WalkInBookedView](t, first.Body)
	if booked.StayID == 0 || booked.BookingRef == "" || booked.DepositDue.Currency != "MYR" {
		t.Fatalf("unexpected walk-in booking: %+v", booked)
	}

	e.client.Travel(4 * time.Minute)
	replay := idem.PostJSON("/api/kiosk/v1/walk-in/book", bookReq).AssertOK().AssertHeader("Idempotent-Replayed", "true")
	replayed := decodeBody[kiosk.WalkInBookedView](t, replay.Body)
	if replayed.HoldExpiresAt != booked.HoldExpiresAt || replayed.StayID != booked.StayID {
		t.Fatalf("replay must keep original hold expiry: got %+v want %+v", replayed, booked)
	}

	// Past 10 minutes: unpaid hold answers hold_expired and ReleaseExpiredWalkInHolds cancels it without fee.
	e.client.Travel(7 * time.Minute)
	api.PostJSON("/api/kiosk/v1/bookings/find", map[string]string{"reference": booked.BookingRef}).
		AssertConflict().AssertJSONPath("error.code", "hold_expired")
	if err := kiosk.ReleaseExpiredWalkInHolds(ctx); err != nil {
		t.Fatal(err)
	}
	e.client.AssertDatabaseHas("stays", db.Values{"id": booked.StayID, "status": "cancelled"})
	e.client.AssertDatabaseCount("folio_lines", 0)
}

func TestKioskWalkInPaidHoldIsProtectedFromExpiry(t *testing.T) {
	e := setupKioskEnv(t)
	seedWalkInReady(t, e, "155.00")
	ctx := e.client.Context()
	api := e.client.WithToken(e.token)

	res := api.PostJSON("/api/kiosk/v1/walk-in/book", map[string]any{
		"room_type_id": strconv.FormatInt(e.f.UnitType.ID, 10),
		"arrival":      e.f.Prop.BusinessDate.String(), "nights": 1, "adults": 2, "children": 0,
	}).AssertOK()
	booked := decodeBody[kiosk.WalkInBookedView](t, res.Body)

	// Partial completed payment protects the hold past 10 minutes.
	e.recordCash(t, booked.StayID, "50.00")

	e.client.Travel(15 * time.Minute)
	if err := kiosk.ReleaseExpiredWalkInHolds(ctx); err != nil {
		t.Fatal(err)
	}
	e.client.AssertDatabaseHas("stays", db.Values{"id": booked.StayID, "status": "confirmed"})
	api.PostJSON("/api/kiosk/v1/bookings/find", map[string]string{"reference": booked.BookingRef}).AssertOK()
}
