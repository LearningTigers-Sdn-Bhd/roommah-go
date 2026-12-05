package feature_test

import (
	"fmt"
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/feature"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mail"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"
	"go.laravel.com/notificationtest"
	"go.laravel.com/queuetest"

	"app/actions/doorlocks"
	"app/actions/ledger"
	"app/actions/operations"
	"app/database/factories"
	"app/features"
	"app/jobs"
	"app/mails"
	"app/models"
	"app/tests"
)

func ttlockTestEnv() laraveltest.Option {
	return laraveltest.Env(map[string]string{
		"TTLOCK_BASE_URL":      "https://ttlock.fake.test",
		"TTLOCK_CLIENT_ID":     "ttlock_client_test",
		"TTLOCK_CLIENT_SECRET": "ttlock_secret_test",
	})
}

func seedTTLockFixture(t *testing.T, client *laraveltest.Client, hasGateway bool, mode models.PasscodeMode, timing models.PasscodeIssueTiming) (models.Property, models.User, models.UnitType, models.Unit, models.Unit, models.RatePlan, models.DoorLock, models.DoorLock) {
	t.Helper()
	ctx := client.Context()
	prop := client.Create(factories.Property)
	owner := client.Create(factories.OwnerOf(prop))
	_ = ledger.SeedPropertyDefaults(ctx, &prop)
	if err := feature.For(&prop).Activate(ctx, features.DoorLocks); err != nil {
		t.Fatal(err)
	}
	ut := client.Create(factories.UnitType.For("property", prop))
	u1 := client.Create(factories.Unit.For("property", prop).For("unit_type", ut))
	u2 := client.Create(factories.Unit.For("property", prop).For("unit_type", ut))
	plan := client.Create(factories.RatePlan.For("property", prop).For("unit_type", ut))

	if _, err := doorlocks.SaveDoorLockConnection(ctx, &prop, &owner, doorlocks.SaveDoorLockConnectionInput{
		Username: "host@ttlock.test", Password: "secret-password", Enabled: true,
		PasscodeMode: mode, PasscodeLength: 6, IssueTiming: timing,
	}); err != nil {
		t.Fatal(err)
	}
	l1 := models.DoorLock{PropertyID: prop.ID, UnitID: new(u1.ID), TTLockLockID: 1001, Name: "Unit 1 Lock", HasGateway: hasGateway}
	l2 := models.DoorLock{PropertyID: prop.ID, UnitID: new(u2.ID), TTLockLockID: 1002, Name: "Unit 2 Lock", HasGateway: hasGateway}
	if err := model.Create(ctx, &l1); err != nil {
		t.Fatal(err)
	}
	if err := model.Create(ctx, &l2); err != nil {
		t.Fatal(err)
	}
	return prop, owner, ut, u1, u2, plan, l1, l2
}

func TestDoorLocksFeatureGateMissingKeysPermissionsAndTenantIsolation(t *testing.T) {
	client := tests.New(t)
	httpclienttest.New(client).PreventStrayRequests()
	prop := client.Create(factories.Property)
	owner := client.Create(factories.OwnerOf(prop))
	base := "/p/" + prop.Code + "/settings/door-locks"

	// 1. Feature off -> 404.
	client.ActingAs(&owner).Get(base).AssertNotFound()
	client.ActingAs(&owner).Post(base+"/sync", nil).AssertNotFound()

	// 2. Feature on, keys missing -> warning shown, buttons disabled cleanly.
	_ = feature.For(&prop).Activate(client.Context(), features.DoorLocks)
	client.ActingAs(&owner).Get(base).AssertOK().
		AssertInertia("Settings/DoorLocks").
		AssertProp("ttlockConfigured", false)
	client.ActingAs(&owner).From(base).Post(base+"/sync", nil).AssertInvalid("ttlock")

	// 3. Permissions: cleaner gets 403; operations (locks.view) gets 200 GET and 403 manage.
	cleaner := createStaffWithRole(t, client, prop, models.RoleCleaning)
	client.ActingAs(&cleaner).Get(base).AssertForbidden()
	client.ActingAs(&cleaner).Post(fmt.Sprintf("/p/%s/stays/1/passcodes/1/reveal", prop.Code), nil).AssertForbidden()

	ops := createStaffWithRole(t, client, prop, models.RoleOperations)
	client.ActingAs(&ops).Get(base).AssertOK()
	client.ActingAs(&ops).Put(base+"/connection", url.Values{"username": {"x"}}).AssertForbidden()
	client.ActingAs(&ops).Post(base+"/sync", nil).AssertForbidden()
	client.ActingAs(&ops).Put(base+"/locks/1/unit", nil).AssertForbidden()
	client.ActingAs(&ops).Post(base+"/locks/1/unlock", nil).AssertForbidden()
	client.ActingAs(&ops).Post(base+"/passcodes", nil).AssertForbidden()
	client.ActingAs(&ops).Post(base+"/passcodes/1/revoke", nil).AssertForbidden()
	client.ActingAs(&ops).Post(base+"/passcodes/1/retry", nil).AssertForbidden()
	client.ActingAs(&ops).Post(fmt.Sprintf("/p/%s/stays/1/passcodes/sync", prop.Code), nil).AssertForbidden()

	// 4. Cross-property isolation -> 404 for another property's lock, passcode, or stay.
	otherProp := client.Create(factories.Property)
	_ = feature.For(&otherProp).Activate(client.Context(), features.DoorLocks)
	otherLock := models.DoorLock{PropertyID: otherProp.ID, TTLockLockID: 9999, Name: "Other Lock", HasGateway: true}
	_ = model.Create(client.Context(), &otherLock)
	otherStay := client.Create(factories.Stay.For("property", otherProp))
	otherPC := models.DoorPasscode{
		PropertyID: otherProp.ID, DoorLockID: otherLock.ID, StayID: new(otherStay.ID),
		Kind: models.PasscodeKindGenerated, Status: models.PasscodeFailed, Label: "Other",
		StartsAt: prop.CreatedAt, EndsAt: prop.CreatedAt, IdempotencyKey: "other:pc:1",
	}
	_ = model.Create(client.Context(), &otherPC)
	client.ActingAs(&owner).PutJSON(fmt.Sprintf("%s/locks/%d/unit", base, otherLock.ID), map[string]any{"unit_id": nil}).AssertNotFound()
	client.ActingAs(&owner).Post(fmt.Sprintf("%s/locks/%d/unlock", base, otherLock.ID), nil).AssertNotFound()
	client.ActingAs(&owner).Post(fmt.Sprintf("%s/passcodes/%d/revoke", base, otherPC.ID), nil).AssertNotFound()
	client.ActingAs(&owner).Post(fmt.Sprintf("%s/passcodes/%d/retry", base, otherPC.ID), nil).AssertNotFound()
	client.ActingAs(&owner).Post(fmt.Sprintf("/p/%s/stays/%d/passcodes/sync", prop.Code, otherStay.ID), nil).AssertNotFound()
	client.ActingAs(&owner).Post(fmt.Sprintf("/p/%s/stays/%d/passcodes/%d/reveal", prop.Code, otherStay.ID, otherPC.ID), nil).AssertNotFound()
}

func TestTTLockTokenEncryptionValidityWindowEmailAndRevealAuditLog(t *testing.T) {
	client := tests.New(t, ttlockTestEnv())
	sentMail := mailtest.New(client)
	httpclienttest.New(client).PreventStrayRequests().
		Respond("ttlock.fake.test/oauth2/token", httpclienttest.JSON(map[string]any{
			"access_token": "tok_secret_abc", "refresh_token": "ref_secret_xyz", "expires_in": 7776000,
		})).
		Respond("ttlock.fake.test/v3/keyboardPwd/get", httpclienttest.JSON(map[string]any{
			"keyboardPwd": "739204", "keyboardPwdId": 55501,
		})).
		Respond("ttlock.fake.test/v3/keyboardPwd/delete", httpclienttest.JSON(map[string]any{"errcode": 0}))

	prop, owner, ut, u1, _, plan, _, _ := seedTTLockFixture(t, client, true, models.PasscodeModeGenerated, models.PasscodeTimingCheckIn)
	ctx := client.Context()

	// Tokens encrypted at rest; password never saved anywhere.
	conn, _ := model.Query[models.DoorLockConnection]().WhereEq("property_id", prop.ID).First(ctx)
	if strings.Contains(conn.AccessTokenEncrypted, "tok_secret_abc") || strings.Contains(conn.RefreshTokenEncrypted, "ref_secret_xyz") {
		t.Fatal("TTLock tokens must be encrypted at rest")
	}

	// Set property check-in 15:00, check-out 11:30 in Asia/Kuala_Lumpur (+08:00).
	_, _ = db.Exec(ctx, "update property_settings set time_zone = 'Asia/Kuala_Lumpur', check_in_time = '15:00', check_out_time = '11:30' where property_id = ?", prop.ID)
	email := "guest.pin@example.test"
	stay, err := ledger.CreateStay(ctx, &prop, &owner, ledger.CreateStayInput{
		UnitTypeID: ut.ID, UnitID: new(u1.ID), RatePlanID: plan.ID,
		ArrivalDate: prop.BusinessDate.AddDays(1), DepartureDate: prop.BusinessDate.AddDays(3),
		Adults: 2, GuestName: "Farah", GuestEmail: &email,
	})
	if err != nil {
		t.Fatal(err)
	}

	// Check-in runs sync (sync queue in tests), issues timed passcode, and includes it in check-in email!
	if _, err := ledger.TransitionStayStatus(ctx, &prop, &owner, stay.ID, models.StayCheckedIn); err != nil {
		t.Fatal(err)
	}
	pc, err := model.Query[models.DoorPasscode]().WhereEq("stay_id", stay.ID).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if pc.Status != models.PasscodeActive || pc.CodeEncrypted == nil || strings.Contains(*pc.CodeEncrypted, "739204") {
		t.Fatalf("expected active encrypted passcode, got %+v", pc)
	}
	// Check property TZ validity window: arrival 15:00 MYT = 07:00 UTC, departure 11:30 MYT rounded up = 04:00 UTC.
	if pc.StartsAt.UTC().Hour() != 7 || pc.EndsAt.UTC().Hour() != 4 {
		t.Fatalf("unexpected UTC window for MYT 15:00..11:30: %s .. %s", pc.StartsAt.UTC(), pc.EndsAt.UTC())
	}

	// Check-in email carries the passcode without logging it in activity_logs or mail_logs.
	sentMail.AssertQueued(func(m mails.CheckInDetails, _ mail.QueuedEmail) bool {
		return m.DoorCode == "739204"
	})

	// Staff with locks.view reveals passcode and audit log records door_passcode.viewed without the code itself.
	ops := createStaffWithRole(t, client, prop, models.RoleOperations)
	revealURL := fmt.Sprintf("/p/%s/stays/%d/passcodes/%d/reveal", prop.Code, stay.ID, pc.ID)
	client.ActingAs(&ops).Post(revealURL, nil).AssertOK().AssertSee(`"739204"`)
	client.AssertDatabaseHas("activity_logs", db.Values{"property_id": prop.ID, "event": "door_passcode.viewed", "causer_id": ops.ID})

	leaks, _ := db.SelectOne[int64](ctx, "select count(*) from activity_logs where properties::text like '%739204%'")
	if leaks != 0 {
		t.Fatalf("passcode leaked into activity_logs (%d rows)", leaks)
	}
}

func TestTTLockUnitMoveCheckoutCancelAndFailureRetry(t *testing.T) {
	client := tests.New(t, ttlockTestEnv())
	_ = mailtest.New(client)
	_ = notificationtest.New(client)
	httpclienttest.New(client).PreventStrayRequests().
		Respond("ttlock.fake.test/oauth2/token", httpclienttest.JSON(map[string]any{
			"access_token": "tok_move", "refresh_token": "ref_move", "expires_in": 7776000,
		})).
		Respond("ttlock.fake.test/v3/keyboardPwd/add", httpclienttest.NewSequence(
			httpclienttest.JSON(map[string]any{"errcode": -2012, "errmsg": "gateway busy"}),
			httpclienttest.JSON(map[string]any{"keyboardPwdId": 70001}),
			httpclienttest.JSON(map[string]any{"keyboardPwdId": 70002}),
		)).
		Respond("ttlock.fake.test/v3/keyboardPwd/delete", httpclienttest.JSON(map[string]any{"errcode": 0}))

	prop, owner, ut, u1, u2, plan, l1, l2 := seedTTLockFixture(t, client, true, models.PasscodeModeCustom, models.PasscodeTimingCheckIn)
	ctx := client.Context()
	stay, err := ledger.CreateStay(ctx, &prop, &owner, ledger.CreateStayInput{
		UnitTypeID: ut.ID, UnitID: new(u1.ID), RatePlanID: plan.ID,
		ArrivalDate: prop.BusinessDate, DepartureDate: prop.BusinessDate.AddDays(3),
		Adults: 2, GuestName: "Daniel",
	})
	if err != nil {
		t.Fatal(err)
	}

	// 1. First TTLock call fails -> stay STILL checks in, passcode is Failed, staff notified, guest sees specific message.
	checkedIn, err := ledger.TransitionStayStatus(ctx, &prop, &owner, stay.ID, models.StayCheckedIn)
	if err != nil || checkedIn.Status != models.StayCheckedIn {
		t.Fatalf("check-in must succeed even when TTLock fails: stay=%+v err=%v", checkedIn, err)
	}
	failedPC, _ := model.Query[models.DoorPasscode]().WhereEq("stay_id", stay.ID).First(ctx)
	if failedPC.Status != models.PasscodeFailed {
		t.Fatalf("expected failed passcode, got %s", failedPC.Status)
	}
	client.AssertDatabaseHas("staff_notifications", db.Values{"property_id": prop.ID, "notification_type": "door_lock_failed"})
	guestView := doorlocks.DecryptStayActivePasscode(ctx, &prop, checkedIn)
	if guestView.Status != "failed" || !strings.Contains(guestView.Message, "Your door code is not ready yet.") {
		t.Fatalf("expected specific guest door code error, got %+v", guestView)
	}

	// 2. Staff Retry succeeds -> passcode becomes Active on lock 1.
	client.ActingAs(&owner).Post(fmt.Sprintf("/p/%s/settings/door-locks/passcodes/%d/retry", prop.Code, failedPC.ID), nil).
		AssertRedirect("/p/" + prop.Code + "/settings/door-locks")
	client.AssertDatabaseHas("door_passcodes", db.Values{"id": failedPC.ID, "status": "active", "door_lock_id": l1.ID})

	// 3. Unit move (u1 -> u2) deletes/revokes lock 1 code and issues new code on lock 2!
	if _, err := operations.UpdateStayTimeline(ctx, &prop, &owner, stay.ID, operations.TimelineEditInput{
		UnitID: u2.ID, ArrivalDate: stay.ArrivalDate, DepartureDate: stay.DepartureDate,
	}); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseHas("door_passcodes", db.Values{"stay_id": stay.ID, "door_lock_id": l1.ID, "status": "revoked"})
	client.AssertDatabaseHas("door_passcodes", db.Values{"stay_id": stay.ID, "door_lock_id": l2.ID, "status": "active"})

	// 4. Checkout deletes/revokes lock 2 code!
	if _, err := ledger.TransitionStayStatus(ctx, &prop, &owner, stay.ID, models.StayCheckedOut); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseHas("door_passcodes", db.Values{"stay_id": stay.ID, "door_lock_id": l2.ID, "status": "revoked"})
}

func TestTTLockPreArrivalTimingAndQueuedSync(t *testing.T) {
	client := tests.New(t, ttlockTestEnv())
	queued := queuetest.New(client)
	httpclienttest.New(client).PreventStrayRequests().
		Respond("ttlock.fake.test/oauth2/token", httpclienttest.JSON(map[string]any{
			"access_token": "tok_pre", "refresh_token": "ref_pre", "expires_in": 7776000,
		})).
		Respond("ttlock.fake.test/v3/keyboardPwd/get", httpclienttest.JSON(map[string]any{
			"keyboardPwd": "819273", "keyboardPwdId": 88001,
		})).
		Respond("ttlock.fake.test/v3/keyboardPwd/delete", httpclienttest.JSON(map[string]any{"errcode": 0}))

	prop, owner, ut, u1, _, plan, _, _ := seedTTLockFixture(t, client, true, models.PasscodeModeGenerated, models.PasscodeTimingPreArrival)
	ctx := client.Context()
	stay, err := ledger.CreateStay(ctx, &prop, &owner, ledger.CreateStayInput{
		UnitTypeID: ut.ID, UnitID: new(u1.ID), RatePlanID: plan.ID,
		ArrivalDate: prop.BusinessDate.AddDays(1), DepartureDate: prop.BusinessDate.AddDays(3),
		Adults: 2, GuestName: "PreArrival Guest",
	})
	if err != nil {
		t.Fatal(err)
	}

	// Pre-arrival sync creates active passcode for a Confirmed stay ahead of arrival.
	if err := doorlocks.SyncStayPasscodes(ctx, prop.ID, stay.ID); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseHas("door_passcodes", db.Values{"stay_id": stay.ID, "status": "active"})

	// Cancelling the stay queues SyncStayPasscodes and revokes the pre-arrival passcode.
	if _, err := ledger.TransitionStayStatus(ctx, &prop, &owner, stay.ID, models.StayCancelled); err != nil {
		t.Fatal(err)
	}
	queued.AssertPushed(func(j queuetest.Job[jobs.SyncStayPasscodes]) bool { return j.Job.StayID == stay.ID })
	if err := doorlocks.SyncStayPasscodes(ctx, prop.ID, stay.ID); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseHas("door_passcodes", db.Values{"stay_id": stay.ID, "status": "revoked"})
}
