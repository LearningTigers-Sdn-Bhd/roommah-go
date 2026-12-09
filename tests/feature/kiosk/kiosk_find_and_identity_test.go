package kiosk_test

import (
	"fmt"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions/core"
	"app/actions/ledger"
	"app/models"
	"app/tests/fixtures"
)

func TestKioskFindByReferenceQRAndAmbiguousGroup(t *testing.T) {
	e := setupKioskEnv(t)
	ctx := e.client.Context()
	stay, guest := e.createStay(t, e.f.Prop.BusinessDate, e.f.Prop.BusinessDate.AddDays(2), new(e.f.UnitA.ID), "Nurul Huda", new("MY"))

	// Reference is trimmed and case-insensitive.
	e.client.WithToken(e.token).PostJSON("/api/kiosk/v1/bookings/find", map[string]string{
		"reference": "  " + strings.ToLower(stay.Reference) + "  ",
	}).AssertOK().
		AssertJSONPath("stay_id", stay.ID).
		AssertJSONPath("guest_name", "Nurul Huda").
		AssertJSONPath("check_in_open", true).
		AssertJSONPath("steps_required.id", true).
		AssertJSONPath("steps_required.registration_card", true)

	// Cross-property stay is not found.
	other := fixtures.CreateStayFixture(e.client)
	otherStay := fixtures.CreateBookedStay(t, other, other.Prop.BusinessDate, other.Prop.BusinessDate.AddDays(1), e.client)
	e.client.WithToken(e.token).PostJSON("/api/kiosk/v1/bookings/find", map[string]string{
		"reference": otherStay.Reference,
	}).AssertNotFound().AssertJSONPath("error.code", "booking_not_found")
	otherBase := fmt.Sprintf("/api/kiosk/v1/stays/%d", otherStay.ID)
	e.client.WithToken(e.token).GetJSON(otherBase+"/eligibility").AssertNotFound().AssertJSONPath("error.code", "booking_not_found")
	e.client.WithToken(e.token).PostJSON(otherBase+"/check-in", map[string]any{}).AssertNotFound().AssertJSONPath("error.code", "booking_not_found")
	e.client.AssertDatabaseHas("stays", db.Values{"id": otherStay.ID, "status": string(models.StayConfirmed)})

	// Multi-stay group reference is refused; per-stay signed pre-check-in URL resolves it.
	group, err := ledger.CreateStayGroup(ctx, &e.f.Prop, &e.f.User, ledger.CreateStayGroupInput{
		BookerID: guest.ID, BillingMode: models.BillingEachPays,
		Units: []ledger.CreateStayInput{
			{UnitTypeID: e.f.UnitType.ID, UnitID: new(e.f.UnitB.ID), RatePlanID: e.f.Plan.ID, GuestID: &guest.ID, ArrivalDate: e.f.Prop.BusinessDate.AddDays(3), DepartureDate: e.f.Prop.BusinessDate.AddDays(4), Adults: 1},
			{UnitTypeID: e.f.UnitType.ID, UnitID: new(e.f.UnitA.ID), RatePlanID: e.f.Plan.ID, GuestID: &guest.ID, ArrivalDate: e.f.Prop.BusinessDate.AddDays(3), DepartureDate: e.f.Prop.BusinessDate.AddDays(4), Adults: 1},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	e.client.WithToken(e.token).PostJSON("/api/kiosk/v1/bookings/find", map[string]string{
		"reference": group.Reference,
	}).AssertConflict().AssertJSONPath("error.code", "server_error")

	groupStays, err := model.Query[models.Stay]().WhereEq("stay_group_id", group.ID).OrderBy("id").Get(ctx)
	if err != nil || len(groupStays) != 2 {
		t.Fatalf("expected 2 group stays, got %d (%v)", len(groupStays), err)
	}
	qrURL, err := core.BuildGuestPreCheckInURL(ctx, &e.f.Prop, groupStays[0].ID)
	if err != nil {
		t.Fatal(err)
	}
	e.client.WithToken(e.token).PostJSON("/api/kiosk/v1/bookings/find", map[string]string{
		"qr_token": qrURL,
	}).AssertOK().AssertJSONPath("stay_id", groupStays[0].ID).AssertJSONPath("check_in_open", false)

	// Tampered QR or another property's QR -> booking_not_found.
	otherQR, _ := core.BuildGuestPreCheckInURL(ctx, &other.Prop, otherStay.ID)
	e.client.WithToken(e.token).PostJSON("/api/kiosk/v1/bookings/find", map[string]string{"qr_token": otherQR}).AssertNotFound()
	e.client.WithToken(e.token).PostJSON("/api/kiosk/v1/bookings/find", map[string]string{"qr_token": qrURL + "x"}).AssertNotFound()
}

func TestKioskEarlyArrivalAllowsPreCheckInStepsButNotCheckIn(t *testing.T) {
	e := setupKioskEnv(t)
	e.addForeignTourismTax(t, "10.00")
	arrival := e.f.Prop.BusinessDate.AddDays(2)
	stay, _ := e.createStay(t, arrival, arrival.AddDays(2), new(e.f.UnitA.ID), "", nil)

	// Early arrival is found with check_in_open: false and check_in_opens_at set.
	found := e.client.WithToken(e.token).PostJSON("/api/kiosk/v1/bookings/find", map[string]string{
		"reference": stay.Reference,
	}).AssertOK().AssertJSONPath("check_in_open", false)
	body := decodeBody[struct {
		CheckInOpensAt *string `json:"check_in_opens_at"`
	}](t, found.Body)
	if body.CheckInOpensAt == nil || !strings.HasPrefix(*body.CheckInOpensAt, arrival.String()+"T15:00:00") {
		t.Fatalf("unexpected check_in_opens_at: %v", body.CheckInOpensAt)
	}

	// Identity, guest correction and registration card signing work before arrival.
	base := fmt.Sprintf("/api/kiosk/v1/stays/%d", stay.ID)
	e.client.WithToken(e.token).PostJSON(base+"/identity", map[string]any{
		"kind": "passport", "number": "A9988776", "full_name": "Tan Wei Ming", "nationality": "",
	}).AssertOK().AssertJSONPath("accepted", true).AssertJSONPath("nationality_required", true)

	// Duplicate identity submission updates without creating a second doc; keeps filled name.
	e.client.WithToken(e.token).PostJSON(base+"/identity", map[string]any{
		"kind": "passport", "number": "A9988776", "full_name": "Should Not Overwrite", "nationality": "MY", "expires_on": "2030-05-01",
	}).AssertOK().AssertJSONPath("accepted", true).AssertJSONPath("nationality_required", false)
	e.client.AssertDatabaseCount("guest_identity_documents", 1)
	e.client.AssertDatabaseHas("guests", db.Values{"id": stay.GuestID, "name": "Tan Wei Ming", "nationality_code": "MY"})

	// Guest correction replaces name and nationality; idempotent replay works.
	guestBody := struct {
		FullName    string `json:"full_name"`
		Nationality string `json:"nationality"`
	}{FullName: "Tan Wei Ming Jr", Nationality: "SG"}
	idem := e.client.WithToken(e.token).WithHeader("Idempotency-Key", "guest-fix-1")
	idem.PostJSON(base+"/guest", guestBody).
		AssertOK().AssertJSONPath("accepted", true)
	idem.PostJSON(base+"/guest", guestBody).
		AssertOK().AssertHeader("Idempotent-Replayed", "true")
	e.client.AssertDatabaseHas("guests", db.Values{"id": stay.GuestID, "name": "Tan Wei Ming Jr", "nationality_code": "SG"})

	// Terms and signing succeed before arrival.
	termsRes := e.client.WithToken(e.token).GetJSON(base + "/registration-card").AssertOK()
	terms := decodeBody[struct {
		Version int    `json:"terms_version"`
		Text    string `json:"terms_text"`
	}](t, termsRes.Body)
	if terms.Version != 1 || !strings.Contains(terms.Text, "- [ ] ") {
		t.Fatalf("unexpected terms: %+v", terms)
	}
	e.client.WithToken(e.token).PostJSON(base+"/registration-card/sign", map[string]any{
		"terms_version": terms.Version, "signature_png": sampleSignaturePNG(t),
	}).AssertOK().AssertJSONPath("signed", true)

	// Eligibility and check-in wait for arrival day.
	e.client.WithToken(e.token).GetJSON(base+"/eligibility").AssertOK().
		AssertJSONPath("eligible", false).AssertJSONPath("reason", "check_in_time_not_reached")
	refused := e.client.WithToken(e.token).PostJSON(base+"/check-in", map[string]any{}).AssertConflict().
		AssertJSONPath("error.code", "check_in_time_not_reached")
	if !strings.Contains(string(refused.Body), "Check-in opens at 15:00 on") {
		t.Fatalf("early check-in message should name the opening time: %s", refused.Body)
	}
	e.client.AssertDatabaseHas("stays", db.Values{"id": stay.ID, "status": string(models.StayConfirmed)})
}

func TestKioskSharedLookupLockoutDoesNotResetOnSuccess(t *testing.T) {
	e := setupKioskEnv(t)
	stay, _ := e.createStay(t, e.f.Prop.BusinessDate, e.f.Prop.BusinessDate.AddDays(2), new(e.f.UnitA.ID), "Amina", new("MY"))
	api := e.client.WithToken(e.token)

	// 5 misses on find, then 1 valid lookup (must NOT erase the 5 misses), then 5 misses by ID -> 10 misses total.
	for range 5 {
		api.PostJSON("/api/kiosk/v1/bookings/find", map[string]string{"reference": "NOPE-999"}).AssertNotFound()
	}
	api.PostJSON("/api/kiosk/v1/bookings/find", map[string]string{"reference": stay.Reference}).AssertOK()
	for range 5 {
		api.GetJSON("/api/kiosk/v1/stays/999999/eligibility").AssertNotFound()
	}

	// 11th call is rate-limited even for a valid booking.
	api.PostJSON("/api/kiosk/v1/bookings/find", map[string]string{"reference": stay.Reference}).
		AssertTooManyRequests().AssertJSONPath("error.code", "rate_limited")
}
