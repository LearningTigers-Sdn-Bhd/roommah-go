package ledger_test

import (
	"fmt"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions/ledger"
	"app/database/factories"
	"app/models"
	"app/tests/fixtures"
)

type gcEnv struct {
	client *laraveltest.Client
	f      fixtures.StayFixture
	group  models.StayGroup
	master models.Folio
	stays  []models.Stay
	folios []models.Folio
	url    string
}

func setupGroupCheckOutEnv(t *testing.T, count int) gcEnv {
	t.Helper()
	client, f, guest, base := groupBookingFixture(t)
	if _, err := db.Exec(client.Context(), "delete from taxes where property_id = ?", f.Prop.ID); err != nil {
		t.Fatal(err)
	}
	arr, dep := f.Prop.BusinessDate, f.Prop.BusinessDate.AddDays(1)
	units := make([]ledger.CreateStayInput, count)
	for i := range count {
		u := client.Create(factories.Unit.For("property", f.Prop).For("unit_type", f.UnitType))
		units[i] = ledger.CreateStayInput{
			UnitTypeID: f.UnitType.ID, UnitID: &u.ID, RatePlanID: f.Plan.ID,
			GuestID: &guest.ID, ArrivalDate: arr, DepartureDate: dep, Adults: 2,
		}
	}
	group, err := ledger.CreateStayGroup(client.Context(), &f.Prop, &f.User, ledger.CreateStayGroupInput{
		BookerID: guest.ID, BillingMode: models.BillingMasterPays, Units: units,
	})
	if err != nil {
		t.Fatal(err)
	}
	master, err := model.Query[models.Folio]().WhereEq("property_id", f.Prop.ID).WhereEq("master_stay_group_id", group.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	stays, err := model.Query[models.Stay]().WhereEq("property_id", f.Prop.ID).WhereEq("stay_group_id", group.ID).OrderBy("id").Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	folios := make([]models.Folio, len(stays))
	prevDay := f.Prop.BusinessDate.AddDays(-1)
	for i := range stays {
		if _, err := db.Exec(client.Context(), "update stays set arrival_date = ?, departure_date = ?, status = 'checked_in', checked_in_at = now() where id = ?", prevDay, f.Prop.BusinessDate, stays[i].ID); err != nil {
			t.Fatal(err)
		}
		stays[i].ArrivalDate = prevDay
		stays[i].DepartureDate = f.Prop.BusinessDate
		stays[i].Status = models.StayCheckedIn
		folio, err := ledger.FindOrCreateFolio(client.Context(), &f.Prop, &stays[i])
		if err != nil {
			t.Fatal(err)
		}
		folios[i] = folio
	}
	return gcEnv{client: client, f: f, group: group, master: master, stays: stays, folios: folios, url: fmt.Sprintf("%s/%d/check-out", base, group.ID)}
}

func (e gcEnv) charge(t *testing.T, folioID int64, amount, key string) {
	t.Helper()
	line := models.FolioLine{
		FolioID: folioID, Kind: models.TransactionCharge, Description: "Extras", Quantity: 1,
		UnitAmount: numeric.MustParse(amount), Amount: numeric.MustParse(amount),
		PostingDate: e.f.Prop.BusinessDate, ServiceDate: e.f.Prop.BusinessDate, IdempotencyKey: key,
	}
	if err := model.Create(e.client.Context(), &line); err != nil {
		t.Fatal(err)
	}
}

func (e gcEnv) deposit(t *testing.T, stayID int64, amount, key string) {
	t.Helper()
	if _, err := ledger.RecordPayment(e.client.Context(), &e.f.Prop, &e.f.User, stayID, ledger.RecordPaymentInput{
		Purpose: models.PurposeSecurityDeposit, Amount: numeric.MustParse(amount), IdempotencyKey: key,
	}); err != nil {
		t.Fatal(err)
	}
}

func TestGroupCheckOutCollectRefundAndMoveToMasterInOneTransaction(t *testing.T) {
	env := setupGroupCheckOutEnv(t, 4)
	env.charge(t, env.folios[1].ID, "45.00", "gc-c1")
	env.deposit(t, env.stays[2].ID, "100.00", "gc-d2")
	env.charge(t, env.folios[3].ID, "80.00", "gc-c3")

	body := map[string]any{
		"idempotency_key": "gc-run-1",
		"rows": []map[string]any{
			{"stay_id": env.stays[0].ID, "choice": ""},
			{"stay_id": env.stays[1].ID, "choice": "collect", "amount": "45.00"},
			{"stay_id": env.stays[2].ID, "choice": "refund", "amount": "100.00"},
			{"stay_id": env.stays[3].ID, "choice": "move"},
		},
	}
	env.client.PostJSON(env.url, body).AssertRedirect(env.url)

	for _, s := range env.stays {
		env.client.AssertDatabaseHas("stays", db.Values{"id": s.ID, "status": "checked_out"})
	}
	if got := folioBalance(t, env.client, env.master.ID); got != "80.00" {
		t.Fatalf("master balance = %s, want 80.00", got)
	}
	for _, f := range env.folios {
		env.client.AssertDatabaseHas("folios", db.Values{"id": f.ID, "status": "closed"})
	}
	env.client.AssertDatabaseHas("activity_logs", db.Values{"property_id": env.f.Prop.ID, "event": "reservation.group_checked_out"})
	env.client.AssertDatabaseHas("payments", db.Values{"property_id": env.f.Prop.ID, "purpose": "settlement", "amount": "45.00"})
	env.client.AssertDatabaseHas("payments", db.Values{"property_id": env.f.Prop.ID, "amount": "100.00"})
}

func TestGroupCheckOutOnePaymentDepositMoveAndRollback(t *testing.T) {
	env := setupGroupCheckOutEnv(t, 3)
	env.charge(t, env.folios[0].ID, "30.00", "op-c0")
	env.charge(t, env.folios[1].ID, "45.00", "op-c1")

	// Wrong one-payment total refuses and rolls back everything.
	env.client.PostJSON(env.url, map[string]any{
		"idempotency_key": "op-bad",
		"rows": []map[string]any{
			{"stay_id": env.stays[0].ID, "choice": "collect", "amount": "30.00"},
			{"stay_id": env.stays[1].ID, "choice": "collect", "amount": "45.00"},
			{"stay_id": env.stays[2].ID, "choice": ""},
		},
		"one_payment": map[string]any{"payer_stay_id": env.stays[0].ID, "amount": "70.00"},
	}).AssertInvalid("check_out")
	env.client.AssertDatabaseCount("payments", 0)
	env.client.AssertDatabaseHas("stays", db.Values{"id": env.stays[1].ID, "status": "checked_in"})

	// Exact total (75.00) records ONE payment on unit 0 and checks out all 3 stays.
	env.client.PostJSON(env.url, map[string]any{
		"idempotency_key": "op-ok",
		"rows": []map[string]any{
			{"stay_id": env.stays[0].ID, "choice": "collect", "amount": "30.00"},
			{"stay_id": env.stays[1].ID, "choice": "collect", "amount": "45.00"},
			{"stay_id": env.stays[2].ID, "choice": ""},
		},
		"one_payment": map[string]any{"payer_stay_id": env.stays[0].ID, "amount": "75.00"},
	}).AssertRedirect(env.url)
	env.client.AssertDatabaseCount("payments", 1)
	env.client.AssertDatabaseHas("payments", db.Values{"folio_id": env.folios[0].ID, "amount": "75.00"})
	for _, f := range env.folios {
		env.client.AssertDatabaseHas("folios", db.Values{"id": f.ID, "status": "closed"})
	}
}

func TestGroupCheckOutMoveWithDepositAndLateChargeOnCheckedOutStay(t *testing.T) {
	env := setupGroupCheckOutEnv(t, 2)
	// Stay 0: 95.00 charge + 50.00 deposit -> Move to Master moves 95.00 and refunds 50.00 deposit.
	env.charge(t, env.folios[0].ID, "95.00", "md-c0")
	env.deposit(t, env.stays[0].ID, "50.00", "md-d0")

	// Stay 1: already checked out with a 30.00 late charge -> settles & closes without a second check-out event.
	if _, err := db.Exec(env.client.Context(), "update stays set status = 'checked_out', checked_out_at = now() where id = ?", env.stays[1].ID); err != nil {
		t.Fatal(err)
	}
	env.charge(t, env.folios[1].ID, "30.00", "md-c1")

	env.client.PostJSON(env.url, map[string]any{
		"idempotency_key": "md-run",
		"rows": []map[string]any{
			{"stay_id": env.stays[0].ID, "choice": "move"},
			{"stay_id": env.stays[1].ID, "choice": "collect", "amount": "30.00"},
		},
	}).AssertRedirect(env.url)

	if got := folioBalance(t, env.client, env.master.ID); got != "95.00" {
		t.Fatalf("master balance = %s, want 95.00", got)
	}
	if got := folioBalance(t, env.client, env.folios[0].ID); got != "0.00" {
		t.Fatalf("stay 0 balance = %s, want 0.00", got)
	}
	env.client.AssertDatabaseHas("stays", db.Values{"id": env.stays[0].ID, "status": "checked_out"})
	env.client.AssertDatabaseHas("folios", db.Values{"id": env.folios[1].ID, "status": "closed"})
	// Only stay 0 logged reservation.unit_checked_out (stay 1 was already checked out).
	count, err := db.SelectOne[int](env.client.Context(), "select count(*) from activity_logs where property_id = ? and event = 'reservation.unit_checked_out'", env.f.Prop.ID)
	if err != nil || count != 1 {
		t.Fatalf("unit_checked_out events = %d (err=%v), want 1", count, err)
	}
}
