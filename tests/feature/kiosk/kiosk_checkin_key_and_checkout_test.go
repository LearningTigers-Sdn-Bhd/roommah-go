package kiosk_test

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"go.laravel.com/crypt"
	"go.laravel.com/db"
	"go.laravel.com/feature"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/model"
	"go.laravel.com/queuetest"

	"app/actions/doorlocks"
	"app/actions/ledger"
	"app/database/factories"
	"app/features"
	"app/jobs"
	"app/models"
	"app/tests/fixtures"
)

func enableKioskDoorLock(t *testing.T, e kioskEnv) (models.DoorLock, *httpclienttest.Fake) {
	t.Helper()
	httpFake := httpclienttest.New(e.client).PreventStrayRequests().
		Respond("ttlock.fake.test/oauth2/token", httpclienttest.JSON(map[string]any{
			"access_token": "tok_kiosk", "refresh_token": "ref_kiosk", "expires_in": 7776000,
		}))
	ctx := e.client.Context()
	if err := feature.For(&e.f.Prop).Activate(ctx, features.DoorLocks); err != nil {
		t.Fatal(err)
	}
	if _, err := doorlocks.SaveDoorLockConnection(ctx, &e.f.Prop, &e.f.User, doorlocks.SaveDoorLockConnectionInput{
		Enabled: true, Username: "k@example.com", Password: "pw",
		PasscodeMode: models.PasscodeModeGenerated, PasscodeLength: 6, IssueTiming: models.PasscodeTimingCheckIn,
	}); err != nil {
		t.Fatal(err)
	}
	lock := models.DoorLock{PropertyID: e.f.Prop.ID, UnitID: new(e.f.UnitA.ID), Provider: models.LockProviderTTLock, TTLockLockID: new(int64(5001)), Name: "Door A", HasGateway: true}
	if err := model.Create(ctx, &lock); err != nil {
		t.Fatal(err)
	}
	httpFake.AssertSentCount(1)
	return lock, httpFake
}

func TestKioskCheckInGatesDomesticVsForeignAndTimeCheck(t *testing.T) {
	e := setupKioskEnv(t)
	e.addForeignTourismTax(t, "10.00")
	api := e.client.WithToken(e.token)

	// Before check-in time (10:00 vs 15:00) -> check_in_time_not_reached.
	loc, _ := time.LoadLocation("Asia/Kuala_Lumpur")
	biz := e.f.Prop.BusinessDate
	e.client.TravelTo(time.Date(biz.Year, time.Month(biz.Month), biz.Day, 10, 0, 0, 0, loc))

	stay, _ := e.createStay(t, biz, biz.AddDays(2), new(e.f.UnitA.ID), "John Foreign", new("SG"))
	base := fmt.Sprintf("/api/kiosk/v1/stays/%d", stay.ID)
	api.GetJSON(base+"/eligibility").AssertOK().AssertJSONPath("eligible", false).AssertJSONPath("reason", "check_in_time_not_reached")
	api.PostJSON(base+"/check-in", map[string]any{}).AssertConflict().AssertJSONPath("error.code", "check_in_time_not_reached")

	// Past check-in time (16:00): foreign owes RM 20 tourism tax; domestic Malaysian owes RM 0.
	e.client.TravelTo(e.now)
	api.GetJSON(base+"/eligibility").AssertOK().AssertJSONPath("eligible", false).AssertJSONPath("reason", "deposit_not_paid")
	api.PostJSON(base+"/check-in", map[string]any{}).AssertConflict().AssertJSONPath("error.code", "deposit_not_paid")

	localStay, _ := e.createStay(t, biz, biz.AddDays(2), new(e.f.UnitB.ID), "Siti Local", new("MY"))
	api.GetJSON(fmt.Sprintf("/api/kiosk/v1/stays/%d/eligibility", localStay.ID)).AssertOK().AssertJSONPath("eligible", true)

	// Pay RM 20 -> eligible, card unsigned -> card_required_for_check_in.
	e.recordCash(t, stay.ID, "20.00")
	api.GetJSON(base+"/eligibility").AssertOK().AssertJSONPath("eligible", true)
	api.PostJSON(base+"/check-in", map[string]any{}).AssertConflict().AssertJSONPath("error.code", "card_required_for_check_in")

	// Missing nationality with foreign-only tax -> nationality_required after signing card.
	unitC := e.client.Create(factories.Unit.For("property", e.f.Prop).For("unit_type", e.f.UnitType))
	unknownStay, _ := e.createStay(t, biz, biz.AddDays(1), new(unitC.ID), "No Nat", nil)
	uBase := fmt.Sprintf("/api/kiosk/v1/stays/%d", unknownStay.ID)
	api.PostJSON(uBase+"/registration-card/sign", map[string]any{"terms_version": 1, "signature_png": sampleSignaturePNG(t)}).AssertOK()
	api.PostJSON(uBase+"/check-in", map[string]any{}).AssertConflict().AssertJSONPath("error.code", "nationality_required").
		AssertJSONPath("error.message", "We need your nationality to work out tourism tax. Add it on the guest details screen, then check in again.")
	api.PostJSON(uBase+"/guest", map[string]any{"full_name": "No Nat", "nationality": "MY"}).AssertOK()
	api.PostJSON(uBase+"/check-in", map[string]any{}).AssertOK().AssertJSONPath("key_mode", "pin")
}

func TestKioskDeviceBoundKeyWindowAndReplayBlock(t *testing.T) {
	e := setupKioskEnv(t, fixtures.TtlockTestEnv())
	queued := queuetest.New(e.client)
	lock, httpFake := enableKioskDoorLock(t, e)
	ctx := e.client.Context()

	stay, _ := e.createStay(t, e.f.Prop.BusinessDate, e.f.Prop.BusinessDate.AddDays(2), new(e.f.UnitA.ID), "Alice Key", new("MY"))
	base := fmt.Sprintf("/api/kiosk/v1/stays/%d", stay.ID)
	api := e.client.WithToken(e.token)
	api.PostJSON(base+"/registration-card/sign", map[string]any{"terms_version": 1, "signature_png": sampleSignaturePNG(t)}).AssertOK()

	idemAPI := api.WithHeader("Idempotency-Key", "ci-stay-1")
	idemAPI.PostJSON(base+"/check-in", map[string]any{}).AssertOK().
		AssertJSONPath("room.number", "A-101").AssertJSONPath("key_mode", "pin")
	queued.AssertPushed(func(j queuetest.Job[jobs.SyncStayPasscodes]) bool { return j.Job.StayID == stay.ID })

	idemAPI.PostJSON(base+"/check-in", map[string]any{}).AssertOK().
		AssertHeader("Idempotent-Replayed", "true").AssertJSONPath("room.number", "A-101")
	api.GetJSON(base+"/key").AssertOK().AssertJSONPath("pin.status", "pending")

	enc, err := crypt.EncryptString(ctx, "482916")
	if err != nil {
		t.Fatal(err)
	}
	passcode := models.DoorPasscode{
		PropertyID: e.f.Prop.ID, DoorLockID: lock.ID, StayID: new(stay.ID),
		Kind: models.PasscodeKindGenerated, Status: models.PasscodeActive,
		CodeEncrypted: &enc, Label: "Guest PIN", StartsAt: e.now.Add(-time.Hour), EndsAt: e.now.Add(48 * time.Hour),
		IdempotencyKey: fmt.Sprintf("stay:%d:lock:%d", stay.ID, lock.ID),
	}
	if err := model.Create(ctx, &passcode); err != nil {
		t.Fatal(err)
	}
	api.GetJSON(base+"/key").AssertOK().AssertHeader("Cache-Control", "no-store").
		AssertJSONPath("pin.status", "ready").AssertJSONPath("pin.code", "482916")

	if found, err := db.SelectOne[bool](ctx, "select exists(select 1 from activity_logs where properties::text like '%482916%')"); err != nil || found {
		t.Fatalf("PIN leaked into activity_logs: found=%v err=%v", found, err)
	}
	if found, err := db.SelectOne[bool](ctx, "select exists(select 1 from api_idempotency_keys where encode(body, 'escape') like '%482916%')"); err != nil || found {
		t.Fatalf("PIN leaked into api_idempotency_keys: found=%v err=%v", found, err)
	}

	_, otherToken := e.pairSecondKiosk(t, "Second Kiosk")
	otherAPI := e.client.WithToken(otherToken)
	otherAPI.GetJSON(base+"/key").AssertNotFound().AssertJSONPath("error.code", "booking_not_found")
	otherAPI.PostJSON("/api/kiosk/v1/bookings/find", map[string]string{"reference": stay.Reference}).AssertOK().
		AssertJSONPath("key_available", false).AssertJSONPath("room_number", nil)

	e.client.Travel(31 * time.Minute)
	api.GetJSON(base+"/key").AssertNotFound().AssertJSONPath("error.code", "booking_not_found")
	idemAPI.PostJSON(base+"/check-in", map[string]any{}).AssertNotFound().AssertJSONPath("error.code", "booking_not_found")
	httpFake.AssertSentCount(1)
}

func TestKioskCardRequestsRefusedAndCheckOutQueuesPinRemoval(t *testing.T) {
	e := setupKioskEnv(t, fixtures.TtlockTestEnv())
	queued := queuetest.New(e.client)
	httpclienttest.New(e.client).PreventStrayRequests()
	ctx := e.client.Context()

	arr := e.f.Prop.BusinessDate
	dep := arr.AddDays(1)
	stay, _ := e.createStay(t, arr, dep, new(e.f.UnitA.ID), "Departing Guest", new("MY"))
	if _, err := ledger.TransitionStayStatus(ctx, &e.f.Prop, &e.f.User, stay.ID, models.StayCheckedIn); err != nil {
		t.Fatal(err)
	}
	if _, err := ledger.PostNightCharge(ctx, &e.f.Prop, &e.f.User, stay.ID, new(arr)); err != nil {
		t.Fatal(err)
	}
	for _, q := range []string{
		"update business_dates set status = 'closed' where property_id = ? and date = ?",
		"insert into business_dates (property_id, date, status, opened_at) values (?, ?, 'open', now())",
		"update properties set business_date = ? where id = ?",
	} {
		var err error
		if strings.HasPrefix(q, "update properties") {
			_, err = db.Exec(ctx, q, dep, e.f.Prop.ID)
		} else if strings.HasPrefix(q, "update business_dates") {
			_, err = db.Exec(ctx, q, e.f.Prop.ID, arr)
		} else {
			_, err = db.Exec(ctx, q, e.f.Prop.ID, dep)
		}
		if err != nil {
			t.Fatal(err)
		}
	}
	e.f.Prop.BusinessDate = dep

	base := fmt.Sprintf("/api/kiosk/v1/stays/%d", stay.ID)
	api := e.client.WithToken(e.token)
	wantMsg := "This property issues door PINs, not key cards. Use the PIN shown on screen."
	api.PostJSON("/api/kiosk/v1/cards/lookup", map[string]string{"uid": "04AABBCC"}).
		AssertNotFound().AssertJSONPath("error.code", "card_unknown").AssertJSONPath("error.message", wantMsg)
	api.PostJSON(base+"/cards", map[string]string{"uid": "04AABBCC"}).
		AssertNotFound().AssertJSONPath("error.code", "card_unknown").AssertJSONPath("error.message", wantMsg)
	api.PostJSON(base+"/check-out", map[string]string{"uid": "04AABBCC"}).
		AssertNotFound().AssertJSONPath("error.code", "card_unknown").AssertJSONPath("error.message", wantMsg)

	api.PostJSON("/api/kiosk/v1/bookings/find", map[string]string{"reference": stay.Reference}).AssertOK().
		AssertJSONPath("check_out_open", true).AssertJSONPath("key_available", false).AssertJSONPath("room_number", nil)

	api.GetJSON(base+"/folio").AssertOK().
		AssertJSONPath("balance.amount_minor", 32400).AssertJSONPath("balance.currency", "MYR").AssertJSONPath("settled", false)
	api.PostJSON(base+"/check-out", map[string]any{}).AssertConflict().AssertJSONPath("error.code", "balance_not_settled")

	e.recordCash(t, stay.ID, "324.00")
	api.GetJSON(base+"/folio").AssertOK().AssertJSONPath("balance.amount_minor", 0).AssertJSONPath("settled", true)
	api.WithHeader("Idempotency-Key", "co-1").PostJSON(base+"/check-out", map[string]any{}).AssertOK().
		AssertJSONPath("checked_out", true).AssertJSONPath("invoice_sent", false).AssertJSONPath("pin_removal_queued", true)
	queued.AssertPushed(func(j queuetest.Job[jobs.SyncStayPasscodes]) bool { return j.Job.StayID == stay.ID })
	e.client.AssertDatabaseHas("stays", db.Values{"id": stay.ID, "status": "checked_out"})
	e.client.AssertDatabaseHas("folios", db.Values{"stay_id": stay.ID, "status": "closed"})
}
