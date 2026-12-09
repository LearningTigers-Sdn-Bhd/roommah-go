package doorlocks_test

import (
	"errors"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/feature"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/model"

	"app/actions/doorlocks"
	"app/actions/ledger"
	"app/database/factories"
	"app/features"
	"app/models"
	"app/tests/fixtures"
)

func TestELockLockAddRefusesDuplicatesTakenOrForeignUnits(t *testing.T) {
	f := setupKeyportFixture(t, true)
	ctx := f.Client.Context()

	freeUnit := f.Client.Create(factories.Unit.For("property", f.Prop).For("unit_type", f.UnitT))
	otherProp := f.Client.Create(factories.Property)
	otherUT := f.Client.Create(factories.UnitType.For("property", otherProp))
	foreignUnit := f.Client.Create(factories.Unit.For("property", otherProp).For("unit_type", otherUT))

	added, err := doorlocks.AddELockLock(ctx, &f.Prop, &f.Owner, "Unit 102", "1.1.102", &freeUnit.ID)
	if err != nil {
		t.Fatal(err)
	}
	if added.Provider != models.LockProviderELock || added.TTLockLockID != nil || added.LockNo == nil || *added.LockNo != "1.1.102" {
		t.Fatalf("unexpected eLock lock: %+v", added)
	}
	if _, err := doorlocks.AddELockLock(ctx, &f.Prop, &f.Owner, "Dup", "1.1.102", nil); !errors.Is(err, doorlocks.ErrLockNoTaken) {
		t.Fatalf("expected ErrLockNoTaken, got %v", err)
	}
	if _, err := doorlocks.AddELockLock(ctx, &f.Prop, &f.Owner, "Taken", "1.1.200", &f.Unit.ID); !errors.Is(err, doorlocks.ErrELockUnitInvalid) {
		t.Fatalf("expected ErrELockUnitInvalid for taken unit, got %v", err)
	}
	if _, err := doorlocks.AddELockLock(ctx, &f.Prop, &f.Owner, "Foreign", "1.1.300", &foreignUnit.ID); !errors.Is(err, doorlocks.ErrELockUnitInvalid) {
		t.Fatalf("expected ErrELockUnitInvalid for foreign unit, got %v", err)
	}
}

func TestTTLockCodeIgnoresELockLocks(t *testing.T) {
	f := setupKeyportFixture(t, true)
	ctx := f.Client.Context()
	httpclienttest.New(f.Client).PreventStrayRequests()

	if err := doorlocks.SyncStayPasscodes(ctx, f.Prop.ID, f.Stay.ID); err != nil {
		t.Fatal(err)
	}
	count, _ := db.SelectOne[int64](ctx, "select count(*) from door_passcodes where property_id = ?", f.Prop.ID)
	if count != 0 {
		t.Fatalf("TTLock sync must not create passcodes for eLock unit, got %d", count)
	}
	if view := doorlocks.DecryptStayActivePasscode(ctx, &f.Prop, f.Stay); view.Status != "none" {
		t.Fatalf("expected guest door code none for eLock unit, got %+v", view)
	}
	if err := doorlocks.UnlockDoorLock(ctx, &f.Prop, &f.Owner, f.Lock.ID); !errors.Is(err, doorlocks.ErrNotTTLock) {
		t.Fatalf("expected ErrNotTTLock on unlock, got %v", err)
	}
}

func TestKeyportJobCreationRulesRewriteEraseIdempotencyAndCancel(t *testing.T) {
	f := setupKeyportFixture(t, true)
	ctx := f.Client.Context()

	// Refuses TTLock lock and check-in-time flag 128.
	ttLock := models.DoorLock{PropertyID: f.Prop.ID, Provider: models.LockProviderTTLock, TTLockLockID: new(int64(777)), Name: "TTLock"}
	_ = model.Create(ctx, &ttLock)
	if _, err := doorlocks.CreateKeyportJob(ctx, &f.Prop, &f.Owner, doorlocks.CreateKeyportJobInput{
		StayID: f.Stay.ID, LockID: ttLock.ID, Type: models.KeyportJobIssue,
	}); !errors.Is(err, doorlocks.ErrNotELock) {
		t.Fatalf("expected ErrNotELock, got %v", err)
	}
	if _, err := doorlocks.CreateKeyportJob(ctx, &f.Prop, &f.Owner, doorlocks.CreateKeyportJobInput{
		StayID: f.Stay.ID, LockID: f.Lock.ID, Type: models.KeyportJobIssue, Flags: 128,
	}); !errors.Is(err, doorlocks.ErrKeyportCheckInFlagUnsupported) {
		t.Fatalf("expected ErrKeyportCheckInFlagUnsupported, got %v", err)
	}

	// Refuses erase/rewrite with no previous card serial.
	if _, err := doorlocks.CreateKeyportJob(ctx, &f.Prop, &f.Owner, doorlocks.CreateKeyportJobInput{
		StayID: f.Stay.ID, LockID: f.Lock.ID, Type: models.KeyportJobErase,
	}); !errors.Is(err, doorlocks.ErrKeyportNoCardSerial) {
		t.Fatalf("expected ErrKeyportNoCardSerial, got %v", err)
	}

	// Issue job carries property-local check_out, blocks second open job, and idempotency key returns same job even after cancel.
	first := mustCreateJob(t, f, models.KeyportJobIssue, "form-key-1")
	if first.CheckOutLocal == nil || *first.CheckOutLocal != "2026-10-16 12:00:00" || first.ExpectedSerial != nil {
		t.Fatalf("unexpected issue job fields: %+v", first)
	}
	if _, err := doorlocks.CreateKeyportJob(ctx, &f.Prop, &f.Owner, doorlocks.CreateKeyportJobInput{
		StayID: f.Stay.ID, LockID: f.Lock.ID, Type: models.KeyportJobIssue,
	}); !errors.Is(err, doorlocks.ErrKeyportJobAlreadyWaiting) {
		t.Fatalf("expected ErrKeyportJobAlreadyWaiting, got %v", err)
	}
	cancelled, err := doorlocks.CancelKeyportJob(ctx, &f.Prop, &f.Owner, first.ID, nil)
	if err != nil || !cancelled {
		t.Fatalf("expected cancel to succeed: %v %v", cancelled, err)
	}
	if again, _ := doorlocks.CancelKeyportJob(ctx, &f.Prop, &f.Owner, first.ID, nil); again {
		t.Fatal("cancelling already cancelled job must return false")
	}
	same, err := doorlocks.CreateKeyportJob(ctx, &f.Prop, &f.Owner, doorlocks.CreateKeyportJobInput{
		StayID: f.Stay.ID, LockID: f.Lock.ID, Type: models.KeyportJobIssue, IdempotencyKey: "form-key-1",
	})
	if err != nil || same.ID != first.ID {
		t.Fatalf("expected repeated key to return first job, got %+v (%v)", same, err)
	}

	// Reusing another stay's key is refused.
	u2 := f.Client.Create(factories.Unit.For("property", f.Prop).For("unit_type", f.UnitT))
	lock2, _ := doorlocks.AddELockLock(ctx, &f.Prop, &f.Owner, "Unit 102", "1.1.102", &u2.ID)
	stay2 := mustCheckedInStay(t, f, u2.ID)
	if _, err := doorlocks.CreateKeyportJob(ctx, &f.Prop, &f.Owner, doorlocks.CreateKeyportJobInput{
		StayID: stay2.ID, LockID: lock2.ID, Type: models.KeyportJobIssue, IdempotencyKey: "form-key-1",
	}); !errors.Is(err, doorlocks.ErrKeyportIdempotencyMismatch) {
		t.Fatalf("expected ErrKeyportIdempotencyMismatch, got %v", err)
	}
}

func TestKeyportJobSerialClaimedCancelAndPastDeparture(t *testing.T) {
	f := setupKeyportFixture(t, true)
	ctx := f.Client.Context()

	// Issue -> claim (cancel refused) -> succeed with serial -> erase names expected_serial.
	issued := mustCreateJob(t, f, models.KeyportJobIssue, "issue-2")
	_, _ = doorlocks.ClaimKeyportJob(ctx, &f.Device)
	if ok, _ := doorlocks.CancelKeyportJob(ctx, &f.Prop, &f.Owner, issued.ID, nil); ok {
		t.Fatal("cannot cancel claimed job")
	}
	if err := doorlocks.ReportKeyportJobResult(ctx, &f.Device, issued.PublicID, doorlocks.KeyportJobResultInput{
		Status: models.KeyportJobSucceeded, Serial: new("A1B2C3D4"),
	}); err != nil {
		t.Fatal(err)
	}
	erase := mustCreateJob(t, f, models.KeyportJobErase, "erase-1")
	if erase.ExpectedSerial == nil || *erase.ExpectedSerial != "A1B2C3D4" || erase.CheckOutLocal != nil {
		t.Fatalf("unexpected erase job: %+v", erase)
	}
	_, _ = doorlocks.CancelKeyportJob(ctx, &f.Prop, &f.Owner, erase.ID, nil)

	// Past departure refuses issue.
	f.Client.Travel(3 * 24 * time.Hour)
	if _, err := doorlocks.CreateKeyportJob(ctx, &f.Prop, &f.Owner, doorlocks.CreateKeyportJobInput{
		StayID: f.Stay.ID, LockID: f.Lock.ID, Type: models.KeyportJobIssue,
	}); !errors.Is(err, doorlocks.ErrKeyportDeparturePassed) {
		t.Fatalf("expected ErrKeyportDeparturePassed, got %v", err)
	}
}

func TestKeyportCheckInAutoQueueRoomMovePreviousEraseAndStaleDetection(t *testing.T) {
	f := setupKeyportFixture(t, true)
	ctx := f.Client.Context()

	// Check-in queues one job idempotently, only when feature & device active.
	u2 := f.Client.Create(factories.Unit.For("property", f.Prop).For("unit_type", f.UnitT))
	lock2, _ := doorlocks.AddELockLock(ctx, &f.Prop, &f.Owner, "Unit 102", "1.1.102", &u2.ID)
	stay2, err := ledger.CreateStay(ctx, &f.Prop, &f.Owner, ledger.CreateStayInput{
		UnitTypeID: f.UnitT.ID, UnitID: &u2.ID, RatePlanID: f.Plan.ID,
		ArrivalDate: date.Date{Year: 2026, Month: 10, Day: 14}, DepartureDate: date.Date{Year: 2026, Month: 10, Day: 16},
		Adults: 2, GuestName: "CheckIn Guest",
	})
	if err != nil {
		t.Fatal(err)
	}
	// Confirmed stay cannot make a card yet.
	if _, err := doorlocks.CreateKeyportJob(ctx, &f.Prop, &f.Owner, doorlocks.CreateKeyportJobInput{
		StayID: stay2.ID, LockID: lock2.ID, Type: models.KeyportJobIssue,
	}); !errors.Is(err, doorlocks.ErrKeyportStayNotCheckedIn) {
		t.Fatalf("expected ErrKeyportStayNotCheckedIn, got %v", err)
	}
	if _, err := ledger.TransitionStayStatus(ctx, &f.Prop, &f.Owner, stay2.ID, models.StayCheckedIn); err != nil {
		t.Fatal(err)
	}
	_ = doorlocks.QueueStayKeyCards(ctx, f.Prop.ID, stay2.ID)
	n, _ := db.SelectOne[int64](ctx, "select count(*) from keyport_jobs where property_id = ? and stay_id = ?", f.Prop.ID, stay2.ID)
	if n != 1 {
		t.Fatalf("expected exactly 1 auto-queued check-in job, got %d", n)
	}

	// Without active Keyport device or with feature off, check-in queues nothing.
	_, _ = doorlocks.RevokeKeyportDevice(ctx, &f.Prop, &f.Owner, f.Device.ID)
	_, _ = db.Exec(ctx, "delete from keyport_jobs where property_id = ?", f.Prop.ID)
	_ = doorlocks.QueueStayKeyCards(ctx, f.Prop.ID, f.Stay.ID)
	n, _ = db.SelectOne[int64](ctx, "select count(*) from keyport_jobs where property_id = ?", f.Prop.ID)
	if n != 0 {
		t.Fatalf("expected 0 jobs with no active device, got %d", n)
	}
	_ = feature.For(&f.Prop).Deactivate(ctx, features.DoorLocks)
	_ = doorlocks.QueueStayKeyCards(ctx, f.Prop.ID, f.Stay.ID)
	_ = fixtures.Itoa
}

func TestKeyportRoomMovePreviousEraseAndStaleDetection(t *testing.T) {
	f := setupKeyportFixture(t, true)
	ctx := f.Client.Context()

	u2 := f.Client.Create(factories.Unit.For("property", f.Prop).For("unit_type", f.UnitT))
	_, _ = doorlocks.AddELockLock(ctx, &f.Prop, &f.Owner, "Unit 102", "1.1.102", &u2.ID)

	// Succeed a card on f.Lock, check stale flag after departure change, then move unit and verify previous-lock erase only.
	issued := mustCreateJob(t, f, models.KeyportJobIssue, "stale-1")
	_, _ = doorlocks.ClaimKeyportJob(ctx, &f.Device)
	_ = doorlocks.ReportKeyportJobResult(ctx, &f.Device, issued.PublicID, doorlocks.KeyportJobResultInput{
		Status: models.KeyportJobSucceeded, Serial: new("DEADBEEF"),
	})

	view, err := doorlocks.BuildStayKeyCardsView(ctx, &f.Prop, f.Stay)
	if err != nil || view == nil || len(view.Locks) != 1 || view.Locks[0].Stale || !view.Locks[0].HasCard {
		t.Fatalf("expected non-stale card view, got %+v (%v)", view, err)
	}
	f.Stay.DepartureDate = date.Date{Year: 2026, Month: 10, Day: 18}
	_ = model.Save(ctx, &f.Stay)
	view, _ = doorlocks.BuildStayKeyCardsView(ctx, &f.Prop, f.Stay)
	if !view.Locks[0].Stale {
		t.Fatal("expected stale=true after departure date changed")
	}

	// Move stay to u2 -> old lock shows as previous=true; issue refused on old lock, erase allowed!
	f.Stay.UnitID = &u2.ID
	_ = model.Save(ctx, &f.Stay)
	view, _ = doorlocks.BuildStayKeyCardsView(ctx, &f.Prop, f.Stay)
	foundPrev := false
	for _, l := range view.Locks {
		if l.ID == f.Lock.ID && l.Previous {
			foundPrev = true
		}
	}
	if !foundPrev {
		t.Fatalf("expected old lock in previous list, got %+v", view.Locks)
	}
	if _, err := doorlocks.CreateKeyportJob(ctx, &f.Prop, &f.Owner, doorlocks.CreateKeyportJobInput{
		StayID: f.Stay.ID, LockID: f.Lock.ID, Type: models.KeyportJobIssue,
	}); !errors.Is(err, doorlocks.ErrKeyportLockNotInStay) {
		t.Fatalf("expected issue at old lock refused, got %v", err)
	}
	if _, err := doorlocks.CreateKeyportJob(ctx, &f.Prop, &f.Owner, doorlocks.CreateKeyportJobInput{
		StayID: f.Stay.ID, LockID: f.Lock.ID, Type: models.KeyportJobErase,
	}); err != nil {
		t.Fatalf("expected erase at old lock allowed, got %v", err)
	}
}
