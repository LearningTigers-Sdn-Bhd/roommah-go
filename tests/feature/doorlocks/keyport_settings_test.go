package doorlocks_test

import (
	"fmt"
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/crypt"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions/doorlocks"
	"app/database/factories"
	"app/models"
	"app/tests/fixtures"
)

func TestKeyportSettingsPagePairingCodeDevicesAndELockCRUD(t *testing.T) {
	f := setupKeyportFixture(t, true)
	ctx := f.Client.Context()
	base := "/p/" + f.Prop.Code + "/settings/door-locks"

	// Record heartbeat so device shows Online + "Card reader ready."
	_ = doorlocks.RecordKeyportHeartbeat(ctx, &f.Device, doorlocks.KeyportHeartbeatInput{
		AgentVersion:      new("0.2.0"),
		ClientCodePresent: true,
		Readers:           []doorlocks.KeyportReaderInput{{Kind: "rfrw", State: "connected"}},
	})
	_ = mustCreateJob(t, f, models.KeyportJobIssue, "settings-job-1")

	f.Client.ActingAs(&f.Owner).Get(base).AssertOK().
		AssertInertia("Settings/DoorLocks").
		AssertProp("keyport.devices.0.status.value", "online").
		AssertProp("keyport.devices.0.readerNote", "Card reader ready.").
		AssertProp("keyport.locks.data.0.lockNo", "1.1.101").
		AssertProp("keyport.lockTotal", 1).
		AssertProp("keyport.jobs.data.0.status.value", "pending")

	// Pairing code encrypted flash shown once.
	created := f.Client.ActingAs(&f.Owner).WithoutRedirects().Post(base+"/keyport/pairing-codes", nil).
		AssertRedirect(base).AssertHeader("Cache-Control", "no-store")
	var flashedCode string
	created.AssertSessionWhere[string]("keyport.pairing.code."+f.Prop.Code, func(enc string) bool {
		var err error
		flashedCode, err = crypt.DecryptString(ctx, enc)
		return err == nil && len(flashedCode) == 9
	})
	page := f.Client.ActingAs(&f.Owner).Get(base).AssertOK()
	if !strings.Contains(page.Body, flashedCode) {
		t.Fatal("expected pairing code flashed once on redirect")
	}
	second := f.Client.ActingAs(&f.Owner).Get(base).AssertOK()
	if strings.Contains(second.Body, flashedCode) {
		t.Fatal("pairing code must not reappear on reload")
	}
}

func TestKeyportSettingsELockAndDeviceLifecycle(t *testing.T) {
	f := setupKeyportFixture(t, true)
	ctx := f.Client.Context()
	base := "/p/" + f.Prop.Code + "/settings/door-locks"
	waitingJob := mustCreateJob(t, f, models.KeyportJobIssue, "settings-job-1")

	// Add eLock lock validates RF57 lock_no; edit & remove respect constraints.
	u2 := f.Client.Create(factories.Unit.For("property", f.Prop).For("unit_type", f.UnitT))
	f.Client.ActingAs(&f.Owner).From(base).Post(base+"/elocks", url.Values{
		"name": {"Unit 102"}, "lock_no": {"0102"},
	}).AssertInvalid("lock_no")
	f.Client.ActingAs(&f.Owner).From(base).Post(base+"/elocks", url.Values{
		"name": {"Unit 102"}, "lock_no": {"1.300.102"},
	}).AssertInvalid("lock_no")
	f.Client.ActingAs(&f.Owner).Post(base+"/elocks", url.Values{
		"name": {"Unit 102"}, "lock_no": {"1.1.102"}, "unit_id": {fixtures.Itoa(u2.ID)},
	}).AssertRedirect(base)

	added, err := model.Query[models.DoorLock]().WhereEq("property_id", f.Prop.ID).WhereEq("lock_no", "1.1.102").First(ctx)
	if err != nil || added.UnitID == nil || *added.UnitID != u2.ID {
		t.Fatalf("expected added eLock linked to u2, got %+v (%v)", added, err)
	}
	f.Client.ActingAs(&f.Owner).Put(fmt.Sprintf("%s/elocks/%d", base, added.ID), url.Values{
		"name": {"Unit 102 Door"}, "lock_no": {"1.1.202"},
	}).AssertRedirect(base)
	added, _ = model.Find[models.DoorLock](ctx, added.ID)
	if added.Name != "Unit 102 Door" || *added.LockNo != "1.1.202" || added.UnitID != nil {
		t.Fatalf("unexpected updated lock: %+v", added)
	}

	// Cannot remove lock with waiting job or active held card; after erase, remove succeeds & job history stays.
	f.Client.ActingAs(&f.Owner).From(base).Delete(fmt.Sprintf("%s/elocks/%d", base, f.Lock.ID)).AssertInvalid("lock")
	_, _ = doorlocks.ClaimKeyportJob(ctx, &f.Device)
	_ = doorlocks.ReportKeyportJobResult(ctx, &f.Device, waitingJob.PublicID, doorlocks.KeyportJobResultInput{
		Status: models.KeyportJobSucceeded, Serial: new("11223344"),
	})
	f.Client.ActingAs(&f.Owner).From(base).Delete(fmt.Sprintf("%s/elocks/%d", base, f.Lock.ID)).AssertInvalid("lock")
	eraseJob := mustCreateJob(t, f, models.KeyportJobErase, "settings-erase-1")
	_, _ = doorlocks.ClaimKeyportJob(ctx, &f.Device)
	_ = doorlocks.ReportKeyportJobResult(ctx, &f.Device, eraseJob.PublicID, doorlocks.KeyportJobResultInput{Status: models.KeyportJobSucceeded})
	f.Client.ActingAs(&f.Owner).Delete(fmt.Sprintf("%s/elocks/%d", base, f.Lock.ID)).AssertRedirect(base)

	if _, err := model.Find[models.DoorLock](ctx, f.Lock.ID); !db.IsNotFound(err) {
		t.Fatal("expected removed eLock lock deleted")
	}
	jobHistory, err := model.Find[models.KeyportJob](ctx, waitingJob.ID)
	if err != nil || jobHistory.DoorLockID != nil {
		t.Fatalf("expected job history kept with null door_lock_id, got %+v (%v)", jobHistory, err)
	}

	// Cannot delete live device; after revoke, delete succeeds & keeps job history with null device_id.
	f.Client.ActingAs(&f.Owner).From(base).Delete(fmt.Sprintf("%s/keyport/devices/%d", base, f.Device.ID)).AssertInvalid("device")
	f.Client.ActingAs(&f.Owner).Post(fmt.Sprintf("%s/keyport/devices/%d/revoke", base, f.Device.ID), nil).AssertRedirect(base)
	f.Client.ActingAs(&f.Owner).Delete(fmt.Sprintf("%s/keyport/devices/%d", base, f.Device.ID)).AssertRedirect(base)
	if _, err := model.Find[models.KeyportDevice](ctx, f.Device.ID); !db.IsNotFound(err) {
		t.Fatal("expected revoked device deleted")
	}
	jobHistory, _ = model.Find[models.KeyportJob](ctx, waitingJob.ID)
	if jobHistory.DeviceID != nil {
		t.Fatal("expected job history device_id cleared after device delete")
	}
}

func TestKeyportPaginationSearchStayEndpointAndCrossProperty404(t *testing.T) {
	f := setupKeyportFixture(t, true)
	ctx := f.Client.Context()
	base := "/p/" + f.Prop.Code + "/settings/door-locks"

	for n := 1; n <= 14; n++ {
		if _, err := doorlocks.AddELockLock(ctx, &f.Prop, &f.Owner, fmt.Sprintf("Annex %d", n), fmt.Sprintf("2.1.%d", n), nil); err != nil {
			t.Fatal(err)
		}
	}
	f.Client.ActingAs(&f.Owner).Get(base).AssertOK().
		AssertProp("keyport.lockTotal", 15).
		AssertProp("keyport.locks.meta.last_page", 2)
	f.Client.ActingAs(&f.Owner).Get(base+"?lock_search=2.1.7").AssertOK().
		AssertProp("keyport.lockSearch", "2.1.7").
		AssertProp("keyport.locks.data.0.lockNo", "2.1.7").
		AssertProp("keyport.lockTotal", 15)

	// Stay key-card endpoint: operations can request issue, refuses guest_card.read, stay show exposes keyCards & lockProviders.
	ops := fixtures.CreateStaffWithRole(t, f.Client, f.Prop, models.RoleOperations)
	stayURL := fmt.Sprintf("/p/%s/stays/%d", f.Prop.Code, f.Stay.ID)
	f.Client.ActingAs(&ops).From(stayURL).Post(stayURL+"/key-cards", url.Values{
		"door_lock_id": {fixtures.Itoa(f.Lock.ID)}, "type": {"guest_card.read"},
	}).AssertInvalid("type")
	f.Client.ActingAs(&ops).Post(stayURL+"/key-cards", url.Values{
		"door_lock_id": {fixtures.Itoa(f.Lock.ID)}, "type": {"guest_card.issue"},
	}).AssertRedirect(stayURL)

	f.Client.ActingAs(&ops).Get(stayURL).AssertOK().
		AssertProp("lockProviders.0", "eLock").
		AssertProp("keyCards.locks.0.name", f.Lock.Name).
		AssertProp("keyCards.canMake", true).
		AssertProp("keyCards.syncing", true).
		AssertProp("keyCards.jobs.0.status.value", "pending")

	// Permissions: cleaner gets 403; operations gets 403 on manage routes.
	cleaner := fixtures.CreateStaffWithRole(t, f.Client, f.Prop, models.RoleCleaning)
	f.Client.ActingAs(&cleaner).Post(stayURL+"/key-cards", url.Values{
		"door_lock_id": {fixtures.Itoa(f.Lock.ID)}, "type": {"guest_card.issue"},
	}).AssertForbidden()
	f.Client.ActingAs(&ops).Post(base+"/keyport/pairing-codes", nil).AssertForbidden()

	// Cross-property isolation -> 404.
	other := setupKeyportFixture(t, true)
	otherJob := mustCreateJob(t, other, models.KeyportJobIssue, "foreign-cancel")
	f.Client.ActingAs(&f.Owner).Put(fmt.Sprintf("%s/elocks/%d", base, other.Lock.ID), url.Values{
		"name": {"X"}, "lock_no": {"1.1.150"},
	}).AssertNotFound()
	f.Client.ActingAs(&f.Owner).Delete(fmt.Sprintf("%s/elocks/%d", base, other.Lock.ID)).AssertNotFound()
	f.Client.ActingAs(&f.Owner).Post(fmt.Sprintf("%s/keyport/devices/%d/revoke", base, other.Device.ID), nil).AssertNotFound()
	f.Client.ActingAs(&f.Owner).Post(fmt.Sprintf("%s/keyport/jobs/%d/cancel", base, otherJob.ID), nil).AssertNotFound()
}

func TestDoorLockPerProviderGatingForTTLockOnlyAndELockOnly(t *testing.T) {
	f := setupKeyportFixture(t, true)
	ctx := f.Client.Context()
	base := "/p/" + f.Prop.Code + "/settings/door-locks"
	admin := f.Client.Create(factories.User.State(factories.Admin))

	featuresURL := "/admin/properties/" + f.Prop.Code + "/features"
	// Refuses disabling both providers.
	f.Client.ActingAs(&admin).From(featuresURL).
		PutJSON("/admin/properties/"+f.Prop.Code+"/door-lock-providers", map[string]bool{"ttlock": false, "elock": false}).
		AssertInvalid("providers")

	// TTLock-only: eLock routes 404, Keyport API 403 door_locks_disabled, check-in queues nothing.
	f.Client.ActingAs(&admin).From(featuresURL).PutJSON("/admin/properties/"+f.Prop.Code+"/door-lock-providers", map[string]bool{"ttlock": true, "elock": false}).AssertRedirect(featuresURL)
	f.Client.ActingAs(&f.Owner).Post(base+"/keyport/pairing-codes", nil).AssertNotFound()
	f.Client.ActingAs(&f.Owner).Get(base).AssertOK().AssertProp("providers.0", "ttlock").AssertProp("keyport", nil)
	keyportPost(f.Client, "/api/keyport/v1/jobs/claim", f.Token, map[string]any{}).
		AssertForbidden().AssertJSONPath("error.code", "door_locks_disabled")
	_ = doorlocks.QueueStayKeyCards(ctx, f.Prop.ID, f.Stay.ID)
	n, _ := db.SelectOne[int64](ctx, "select count(*) from keyport_jobs where property_id = ?", f.Prop.ID)
	if n != 0 {
		t.Fatalf("expected 0 jobs when eLock provider disabled, got %d", n)
	}

	// eLock-only: TTLock routes 404, eLock routes work.
	f.Client.ActingAs(&admin).From(featuresURL).PutJSON("/admin/properties/"+f.Prop.Code+"/door-lock-providers", map[string]bool{"ttlock": false, "elock": true}).AssertRedirect(featuresURL)
	f.Client.ActingAs(&f.Owner).Post(base+"/sync", nil).AssertNotFound()
	f.Client.ActingAs(&f.Owner).Post(base+"/passcodes", nil).AssertNotFound()
	f.Client.ActingAs(&f.Owner).Get(base).AssertOK().AssertProp("providers.0", "elock")
	f.Client.ActingAs(&f.Owner).Post(base+"/keyport/pairing-codes", nil).AssertRedirect(base)
}
