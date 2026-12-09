package doorlocks_test

import (
	"fmt"
	"net/http"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/feature"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/actions/doorlocks"
	"app/actions/ledger"
	"app/database/factories"
	"app/features"
	"app/models"
	"app/tests"
)

type keyportFixture struct {
	Client *laraveltest.Client
	Prop   models.Property
	Owner  models.User
	UnitT  models.UnitType
	Unit   models.Unit
	Plan   models.RatePlan
	Lock   models.DoorLock
	Stay   models.Stay
	Device models.KeyportDevice
	Token  string
}

func setupKeyportFixture(t *testing.T, activateFeature bool) keyportFixture {
	t.Helper()
	client := tests.New(t)
	client.TravelTo(time.Date(2026, 10, 14, 12, 0, 0, 0, time.UTC))
	ctx := client.Context()

	prop := client.Create(factories.Property)
	owner := client.Create(factories.OwnerOf(prop))
	_ = ledger.SeedPropertyDefaults(ctx, &prop)
	_, _ = db.Exec(ctx, "update properties set business_date = '2026-10-14' where id = ?", prop.ID)
	prop.BusinessDate = date.Date{Year: 2026, Month: 10, Day: 14}
	_, _ = db.Exec(ctx, "update property_settings set time_zone = 'Asia/Kuala_Lumpur', check_in_time = '15:00', check_out_time = '12:00' where property_id = ?", prop.ID)

	if err := feature.For(&prop).Activate(ctx, features.DoorLocks); err != nil {
		t.Fatal(err)
	}
	ut := client.Create(factories.UnitType.For("property", prop))
	u1 := client.Create(factories.Unit.For("property", prop).For("unit_type", ut), func(u *models.Unit) { u.Name = "101" })
	plan := client.Create(factories.RatePlan.For("property", prop).For("unit_type", ut))

	lock, err := doorlocks.AddELockLock(ctx, &prop, &owner, "Unit 101 Lock", "1.1.101", &u1.ID)
	if err != nil {
		t.Fatal(err)
	}

	code, _, err := doorlocks.CreateKeyportPairingCode(ctx, &prop, &owner)
	if err != nil {
		t.Fatal(err)
	}
	paired, err := doorlocks.PairKeyportDevice(ctx, code, "Front desk PC", new("windows-amd64"), new("0.1.0"))
	if err != nil {
		t.Fatal(err)
	}
	device, err := model.Query[models.KeyportDevice]().WhereEq("public_id", paired.DeviceID).First(ctx)
	if err != nil {
		t.Fatal(err)
	}

	stay, err := ledger.CreateStay(ctx, &prop, &owner, ledger.CreateStayInput{
		UnitTypeID: ut.ID, UnitID: &u1.ID, RatePlanID: plan.ID,
		ArrivalDate: date.Date{Year: 2026, Month: 10, Day: 14}, DepartureDate: date.Date{Year: 2026, Month: 10, Day: 16},
		Adults: 2, GuestName: "A. Tan",
	})
	if err != nil {
		t.Fatal(err)
	}
	stay, err = ledger.TransitionStayStatus(ctx, &prop, &owner, stay.ID, models.StayCheckedIn)
	if err != nil {
		t.Fatal(err)
	}
	// Clear auto-queued check-in job so individual tests start with a clean queue unless testing check-in itself.
	_, _ = db.Exec(ctx, "delete from keyport_jobs where property_id = ?", prop.ID)

	if !activateFeature {
		_ = feature.For(&prop).Deactivate(ctx, features.DoorLocks)
	}

	return keyportFixture{
		Client: client, Prop: prop, Owner: owner, UnitT: ut, Unit: u1, Plan: plan,
		Lock: lock, Stay: stay, Device: device, Token: paired.DeviceToken,
	}
}

func keyportPost(client *laraveltest.Client, path, token string, body any, extraHeaders ...map[string]string) *webtest.Response {
	req := client.WithHeader("X-Keyport-Version", "1")
	if token != "" {
		req = req.WithToken(token)
	}
	for _, h := range extraHeaders {
		for k, v := range h {
			req = req.WithHeader(k, v)
		}
	}
	return req.PostJSON(path, body)
}

func mustCreateJob(t *testing.T, f keyportFixture, jobType models.KeyportJobType, key string) models.KeyportJob {
	t.Helper()
	job, err := doorlocks.CreateKeyportJob(f.Client.Context(), &f.Prop, &f.Owner, doorlocks.CreateKeyportJobInput{
		StayID: f.Stay.ID, LockID: f.Lock.ID, Type: jobType, IdempotencyKey: key,
	})
	if err != nil {
		t.Fatalf("CreateKeyportJob(%s): %v", jobType, err)
	}
	return job
}

func mustCheckedInStay(t *testing.T, f keyportFixture, unitID int64) models.Stay {
	t.Helper()
	ctx := f.Client.Context()
	stay, err := ledger.CreateStay(ctx, &f.Prop, &f.Owner, ledger.CreateStayInput{
		UnitTypeID: f.UnitT.ID, UnitID: &unitID, RatePlanID: f.Plan.ID,
		ArrivalDate: date.Date{Year: 2026, Month: 10, Day: 14}, DepartureDate: date.Date{Year: 2026, Month: 10, Day: 16},
		Adults: 2, GuestName: "B. Lim",
	})
	if err != nil {
		t.Fatal(err)
	}
	stay, err = ledger.TransitionStayStatus(ctx, &f.Prop, &f.Owner, stay.ID, models.StayCheckedIn)
	if err != nil {
		t.Fatal(err)
	}
	_, _ = db.Exec(ctx, "delete from keyport_jobs where property_id = ? and stay_id = ?", f.Prop.ID, stay.ID)
	return stay
}

func assertStatus(t *testing.T, resp *webtest.Response, want int) *webtest.Response {
	t.Helper()
	if resp.Status != want {
		t.Fatalf("expected status %d, got %d; body=%s", want, resp.Status, resp.Body)
	}
	return resp
}

var _ = fmt.Sprint
var _ = http.StatusOK
