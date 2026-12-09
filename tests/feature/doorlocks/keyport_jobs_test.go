package doorlocks_test

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions/access/apitokens"
	"app/actions/doorlocks"
	"app/database/factories"
	"app/models"
)

func TestKeyportAuthFeatureGateHeartbeatAndValidation(t *testing.T) {
	f := setupKeyportFixture(t, true)
	ctx := f.Client.Context()

	// Missing, wrong, and wrong-ability tokens -> 401 unauthorized.
	keyportPost(f.Client, "/api/keyport/v1/jobs/claim", "", map[string]any{}).AssertUnauthorized().AssertJSONPath("error.code", "unauthorized")
	keyportPost(f.Client, "/api/keyport/v1/jobs/claim", "rmh_live_"+strings.Repeat("x", 43), map[string]any{}).AssertUnauthorized()
	kioskToken, err := apitokens.Issue(ctx, f.Prop.ID, &f.Owner, "Kiosk", models.APIAbilityKiosk)
	if err != nil {
		t.Fatal(err)
	}
	keyportPost(f.Client, "/api/keyport/v1/jobs/claim", kioskToken, map[string]any{}).AssertUnauthorized()

	// Invalid polling mode -> 422 without recording heartbeat.
	origSeen := f.Device.LastSeenAt
	f.Client.Travel(5 * time.Second)
	assertStatus(t, keyportPost(f.Client, "/api/keyport/v1/jobs/claim", f.Token, map[string]any{"long_poll": "invalid"}), http.StatusUnprocessableEntity).
		AssertJSONPath("error.code", "invalid_request")
	devAfterErr, _ := model.Find[models.KeyportDevice](ctx, f.Device.ID)
	if !devAfterErr.LastSeenAt.Equal(*origSeen) {
		t.Fatal("invalid claim must not record heartbeat")
	}

	// Valid empty claim -> 204 and records heartbeat + readers.
	keyportPost(f.Client, "/api/keyport/v1/jobs/claim", f.Token, map[string]any{
		"agent_version":       "0.2.0",
		"simulator":           false,
		"readers":             []map[string]string{{"kind": "rfrw", "state": "connected"}},
		"client_code_present": true,
		"busy":                false,
		"long_poll":           false,
	}).AssertNoContent()
	dev, _ := model.Find[models.KeyportDevice](ctx, f.Device.ID)
	if dev.AgentVersion == nil || *dev.AgentVersion != "0.2.0" || !dev.ClientCodePresent {
		t.Fatalf("heartbeat not recorded: %+v", dev)
	}
	f.Client.AssertDatabaseHas("keyport_device_readers", db.Values{"keyport_device_id": f.Device.ID, "kind": "rfrw", "state": "connected"})

	// Feature off -> 403 door_locks_disabled.
	fOff := setupKeyportFixture(t, false)
	keyportPost(fOff.Client, "/api/keyport/v1/jobs/claim", fOff.Token, map[string]any{}).
		AssertForbidden().AssertJSONPath("error.code", "door_locks_disabled")
}

func TestKeyportClaimLeaseIdempotencyBusyAndPropertyIsolation(t *testing.T) {
	f := setupKeyportFixture(t, true)
	ctx := f.Client.Context()

	job1 := mustCreateJob(t, f, models.KeyportJobIssue, "claim-test-1")

	// Busy agent never claims.
	keyportPost(f.Client, "/api/keyport/v1/jobs/claim", f.Token, map[string]any{"busy": true, "long_poll": false}).AssertNoContent()
	reloaded, _ := model.Find[models.KeyportJob](ctx, job1.ID)
	if reloaded.Status != models.KeyportJobPending {
		t.Fatal("busy agent should not claim pending job")
	}

	// Claim returns property-local timestamps and starts 120s lease.
	claimBody := map[string]any{"long_poll": false}
	resp := keyportPost(f.Client, "/api/keyport/v1/jobs/claim", f.Token, claimBody, map[string]string{"Idempotency-Key": "claim-key-1"}).
		AssertOK().
		AssertJSONPath("id", job1.PublicID).
		AssertJSONPath("type", "guest_card.issue").
		AssertJSONPath("expires_at", "2026-10-14 20:10:00").
		AssertJSONPath("payload.lock_no", "1.1.101").
		AssertJSONPath("payload.check_out", "2026-10-16 12:00:00").
		AssertJSONPath("payload.display.room", "101")

	reloaded, _ = model.Find[models.KeyportJob](ctx, job1.ID)
	if reloaded.Status != models.KeyportJobClaimed || reloaded.DeviceID == nil || *reloaded.DeviceID != f.Device.ID {
		t.Fatalf("expected job claimed by device %d, got %+v", f.Device.ID, reloaded)
	}
	if !reloaded.LeaseUntil.Equal(reloaded.ClaimedAt.Add(120 * time.Second)) {
		t.Fatalf("expected 120s lease, got %v -> %v", reloaded.ClaimedAt, reloaded.LeaseUntil)
	}

	// Queue another job on another unit and replay the same Idempotency-Key -> replays job1 without claiming job2!
	u2 := f.Client.Create(factories.Unit.For("property", f.Prop).For("unit_type", f.UnitT))
	lock2, _ := doorlocks.AddELockLock(ctx, &f.Prop, &f.Owner, "Unit 102", "1.1.102", &u2.ID)
	stay2 := mustCheckedInStay(t, f, u2.ID)
	job2, err := doorlocks.CreateKeyportJob(ctx, &f.Prop, &f.Owner, doorlocks.CreateKeyportJobInput{
		StayID: stay2.ID, LockID: lock2.ID, Type: models.KeyportJobIssue, IdempotencyKey: "claim-test-2",
	})
	if err != nil {
		t.Fatal(err)
	}
	replay := keyportPost(f.Client, "/api/keyport/v1/jobs/claim", f.Token, claimBody, map[string]string{"Idempotency-Key": "claim-key-1"}).
		AssertOK().AssertHeader("Idempotent-Replayed", "true").AssertJSONPath("id", job1.PublicID)
	if replay.Body != resp.Body {
		t.Fatal("replayed body differs from original claim")
	}
	j2Reloaded, _ := model.Find[models.KeyportJob](ctx, job2.ID)
	if j2Reloaded.Status != models.KeyportJobPending {
		t.Fatal("idempotent replay must not claim the next pending job")
	}
	// Changed body with same Idempotency-Key -> 409 idempotency_conflict.
	assertStatus(t, keyportPost(f.Client, "/api/keyport/v1/jobs/claim", f.Token, map[string]any{"long_poll": false, "simulator": true},
		map[string]string{"Idempotency-Key": "claim-key-1"}), http.StatusConflict).AssertJSONPath("error.code", "idempotency_conflict")
}

func TestKeyportClaimMultiDeviceAndPropertyIsolation(t *testing.T) {
	f := setupKeyportFixture(t, true)
	ctx := f.Client.Context()

	job1 := mustCreateJob(t, f, models.KeyportJobIssue, "multi-1")
	code2, _, _ := doorlocks.CreateKeyportPairingCode(ctx, &f.Prop, &f.Owner)
	dev2, _ := doorlocks.PairKeyportDevice(ctx, code2, "Back desk PC", nil, nil)
	keyportPost(f.Client, "/api/keyport/v1/jobs/claim", dev2.DeviceToken, map[string]any{"long_poll": false}).
		AssertOK().AssertJSONPath("id", job1.PublicID)
	keyportPost(f.Client, "/api/keyport/v1/jobs/claim", f.Token, map[string]any{"long_poll": false}).AssertNoContent()

	// Another property's pending job is never handed out.
	other := setupKeyportFixture(t, true)
	otherJob := mustCreateJob(t, other, models.KeyportJobIssue, "other-prop-job")
	keyportPost(f.Client, "/api/keyport/v1/jobs/claim", f.Token, map[string]any{"long_poll": false}).AssertNoContent()
	ojReload, _ := model.Find[models.KeyportJob](other.Client.Context(), otherJob.ID)
	if ojReload.Status != models.KeyportJobPending {
		t.Fatal("foreign property job must stay pending")
	}
}

func TestKeyportSweepExpiryLapsedLeasesAndResultReporting(t *testing.T) {
	f := setupKeyportFixture(t, true)
	ctx := f.Client.Context()

	// 1. Expired pending job -> expired, never offered.
	expJob := mustCreateJob(t, f, models.KeyportJobIssue, "exp-1")
	f.Client.Travel(11 * time.Minute)
	keyportPost(f.Client, "/api/keyport/v1/jobs/claim", f.Token, map[string]any{"long_poll": false}).AssertNoContent()
	expReload, _ := model.Find[models.KeyportJob](ctx, expJob.ID)
	if expReload.Status != models.KeyportJobExpired || expReload.ErrorCode == nil || *expReload.ErrorCode != "job_expired" {
		t.Fatalf("expected expired job, got %+v", expReload)
	}

	// 2. Claimed write past lease -> uncertain, never offered again; late success -> 409.
	writeJob := mustCreateJob(t, f, models.KeyportJobIssue, "write-lease-1")
	keyportPost(f.Client, "/api/keyport/v1/jobs/claim", f.Token, map[string]any{"long_poll": false}).AssertOK()
	f.Client.Travel(121 * time.Second)
	keyportPost(f.Client, "/api/keyport/v1/jobs/claim", f.Token, map[string]any{"long_poll": false}).AssertNoContent()
	wReload, _ := model.Find[models.KeyportJob](ctx, writeJob.ID)
	if wReload.Status != models.KeyportJobUncertain || wReload.ErrorCode == nil || *wReload.ErrorCode != "lease_expired" {
		t.Fatalf("expected uncertain job after write lease lapse, got %+v", wReload)
	}
	assertStatus(t, keyportPost(f.Client, "/api/keyport/v1/jobs/"+writeJob.PublicID+"/result", f.Token, map[string]any{
		"status": "succeeded", "serial": "A1B2C3D4",
	}), http.StatusConflict).AssertJSONPath("error.code", "job_already_finished")

	// 3. Claimed read past lease -> failed.
	readJob := mustCreateJob(t, f, models.KeyportJobRead, "read-lease-1")
	keyportPost(f.Client, "/api/keyport/v1/jobs/claim", f.Token, map[string]any{"long_poll": false}).AssertOK()
	f.Client.Travel(121 * time.Second)
	keyportPost(f.Client, "/api/keyport/v1/jobs/claim", f.Token, map[string]any{"long_poll": false}).AssertNoContent()
	rReload, _ := model.Find[models.KeyportJob](ctx, readJob.ID)
	if rReload.Status != models.KeyportJobFailed {
		t.Fatalf("expected failed read job after lease lapse, got %+v", rReload)
	}

	// 4. Result idempotent repeat, conflict on different result, 404 for unknown/other device, 422 for unreportable status.
	okJob := mustCreateJob(t, f, models.KeyportJobIssue, "ok-res-1")
	keyportPost(f.Client, "/api/keyport/v1/jobs/claim", f.Token, map[string]any{"long_poll": false}).AssertOK()

	assertStatus(t, keyportPost(f.Client, "/api/keyport/v1/jobs/"+okJob.PublicID+"/result", f.Token, map[string]any{
		"status": "pending",
	}), http.StatusUnprocessableEntity).AssertJSONPath("error.code", "invalid_request")

	resBody := map[string]any{
		"status": "succeeded", "serial": "A1B2C3D4",
		"card": map[string]any{"lock_no": "1.1.101", "check_out": "2026-10-16 12:00:00", "flags": 0},
	}
	keyportPost(f.Client, "/api/keyport/v1/jobs/"+okJob.PublicID+"/result", f.Token, resBody).AssertNoContent()
	keyportPost(f.Client, "/api/keyport/v1/jobs/"+okJob.PublicID+"/result", f.Token, resBody).AssertNoContent()

	okReload, _ := model.Find[models.KeyportJob](ctx, okJob.ID)
	if okReload.Status != models.KeyportJobSucceeded || okReload.Serial == nil || *okReload.Serial != "A1B2C3D4" ||
		okReload.ResultCardLockNo == nil || *okReload.ResultCardLockNo != "1.1.101" {
		t.Fatalf("unexpected finished job: %+v", okReload)
	}
	assertStatus(t, keyportPost(f.Client, "/api/keyport/v1/jobs/"+okJob.PublicID+"/result", f.Token, map[string]any{
		"status": "failed", "error_code": "write_failed",
	}), http.StatusConflict).AssertJSONPath("error.code", "job_already_finished")

	code2, _, _ := doorlocks.CreateKeyportPairingCode(ctx, &f.Prop, &f.Owner)
	dev2, _ := doorlocks.PairKeyportDevice(ctx, code2, "Other PC", nil, nil)
	keyportPost(f.Client, "/api/keyport/v1/jobs/"+okJob.PublicID+"/result", dev2.DeviceToken, resBody).
		AssertNotFound().AssertJSONPath("error.code", "job_not_found")
	keyportPost(f.Client, "/api/keyport/v1/jobs/job_unknown/result", f.Token, resBody).
		AssertNotFound().AssertJSONPath("error.code", "job_not_found")
}
