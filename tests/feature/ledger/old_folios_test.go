package ledger_test

import (
	"fmt"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions/ledger"
	"app/models"
	"app/tests"
	"app/tests/fixtures"
)

type oldFolioEnv struct {
	client  *laraveltest.Client
	f       fixtures.StayFixture
	stay    models.Stay
	minibar models.ChargeItem
	sst     models.Tax
	url     string
	base    string
}

func setupOldFolioEnv(t *testing.T) oldFolioEnv {
	t.Helper()
	client := tests.New(t)
	f := fixtures.CreateStayFixture(client)
	client = client.ActingAs(&f.User)
	goLive := f.Prop.BusinessDate.AddDays(-4)
	if _, err := db.Exec(client.Context(), "insert into business_dates(property_id, date, status) values (?, ?, 'closed') on conflict do nothing", f.Prop.ID, goLive); err != nil {
		t.Fatal(err)
	}
	stay := fixtures.CreateBookedStay(t, f, f.Prop.BusinessDate, f.Prop.BusinessDate.AddDays(2), client)
	minibar := addOnTestItem(t, client, f, "MINIBAR", "6.00", models.ChargingPerItem, false)
	sst, err := model.Query[models.Tax]().WhereEq("property_id", f.Prop.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	base := fmt.Sprintf("/p/%s/stays/%d", f.Prop.Code, stay.ID)
	return oldFolioEnv{client: client, f: f, stay: stay, minibar: minibar, sst: sst, url: base + "/old-folio", base: base}
}

func (e oldFolioEnv) sampleRows() []map[string]any {
	d1 := e.f.Prop.BusinessDate.AddDays(-6).String()
	d2 := e.f.Prop.BusinessDate.AddDays(-5).String()
	return []map[string]any{
		{"key": "n1", "kind": "room", "service_date": d1, "quantity": 1, "amount": "100.00"},
		{"key": "n2", "kind": "room", "service_date": d2, "quantity": 1, "amount": "120.00"},
		{"key": "c1", "kind": "charge", "service_date": d1, "charge_item_id": e.minibar.ID, "description": "2 x Coke", "quantity": 2, "amount": "6.00"},
		{"key": "t1", "kind": "tax", "service_date": d2, "tax_id": e.sst.ID, "description": "SST 8%", "quantity": 1, "amount": "17.76"},
		{"key": "p1", "kind": "payment", "service_date": d2, "description": "OR-1203", "quantity": 1, "amount": "150.00"},
	}
}

func TestOldFolioLineByLineSaveReplayEditAndPaymentRefund(t *testing.T) {
	env := setupOldFolioEnv(t)
	rows := env.sampleRows()
	env.client.PutJSON(env.url, map[string]any{"legacy_number": "F1203", "rows": rows}).AssertRedirect(env.base + "/folio")

	folio, err := model.Query[models.Folio]().WhereEq("property_id", env.f.Prop.ID).WhereEq("stay_id", env.stay.ID).First(env.client.Context())
	if err != nil {
		t.Fatal(err)
	}
	// 100 + 120 + 12 + 17.76 - 150.00 = 99.76
	if got := folioBalance(t, env.client, folio.ID); got != "99.76" {
		t.Fatalf("balance after save = %s, want 99.76", got)
	}
	env.client.AssertDatabaseHas("folios", db.Values{"id": folio.ID, "legacy_number": "F1203"})
	env.client.AssertDatabaseHas("folio_lines", db.Values{"folio_id": folio.ID, "migrated": true, "kind": "tax", "parent_line_id": nil, "amount": "17.76"})
	env.client.AssertDatabaseHas("payments", db.Values{"folio_id": folio.ID, "method": "old_system", "receipt_number": nil, "reference": "OR-1203", "amount": "150.00"})

	// Replay writes nothing.
	env.client.PutJSON(env.url, map[string]any{"legacy_number": "F1203", "rows": rows}).AssertRedirect(env.base + "/folio")
	env.client.AssertDatabaseCount("folio_lines", 5)

	// Change room n1 100 -> 110, remove c1 (12.00), add Water 8.00, change payment 150 -> 200 -> net 55.76.
	d1 := env.f.Prop.BusinessDate.AddDays(-6).String()
	d2 := env.f.Prop.BusinessDate.AddDays(-5).String()
	edited := []map[string]any{
		{"key": "n1", "kind": "room", "service_date": d1, "quantity": 1, "amount": "110.00"},
		rows[1],
		rows[3],
		{"key": "p1", "kind": "payment", "service_date": d2, "description": "OR-1203", "quantity": 1, "amount": "200.00"},
		{"key": "c2", "kind": "charge", "service_date": d1, "charge_item_id": env.minibar.ID, "description": "Water", "quantity": 1, "amount": "8.00"},
	}
	env.client.PutJSON(env.url, map[string]any{"legacy_number": "F1203", "rows": edited}).AssertRedirect(env.base + "/folio")
	if got := folioBalance(t, env.client, folio.ID); got != "55.76" {
		t.Fatalf("balance after edit = %s, want 55.76", got)
	}
	env.client.AssertDatabaseHas("folio_lines", db.Values{"folio_id": folio.ID, "idempotency_key": fmt.Sprintf("migrated:%d:n1~1", folio.ID), "amount": "110.00", "migrated": true})
	env.client.AssertDatabaseHas("payments", db.Values{"folio_id": folio.ID, "method": "old_system", "amount": "150.00"})
	env.client.AssertDatabaseHas("folio_lines", db.Values{"folio_id": folio.ID, "kind": "refund", "amount": "150.00", "migrated": true})
	env.client.Get(env.url).AssertInertia("Stays/OldFolio").AssertProp("oldFolio.legacy_number", "F1203")
}

func TestOldFolioSwitchesWithOpeningBalanceAndEnforcesGoLiveAndWindow(t *testing.T) {
	env := setupOldFolioEnv(t)
	goLive := env.f.Prop.BusinessDate.AddDays(-4).String()

	// Refuses date on or after go-live and writes nothing.
	env.client.PutJSON(env.url, map[string]any{
		"rows": []map[string]any{{"key": "bad", "kind": "room", "service_date": goLive, "quantity": 1, "amount": "100.00"}},
	}).AssertInvalid("rows")
	env.client.AssertDatabaseCount("folio_lines", 0)

	// Set One amount (1080.00), then switch to Copy line by line (100.00) -> opening balance reversed.
	env.client.PutJSON(env.base+"/opening-balance", map[string]string{"amount": "1080.00"}).AssertRedirect(env.base + "/folio")
	d1 := env.f.Prop.BusinessDate.AddDays(-6).String()
	env.client.PutJSON(env.url, map[string]any{
		"rows": []map[string]any{{"key": "n1", "kind": "room", "service_date": d1, "quantity": 1, "amount": "100.00"}},
	}).AssertRedirect(env.base + "/folio")
	folio, err := model.Query[models.Folio]().WhereEq("property_id", env.f.Prop.ID).WhereEq("stay_id", env.stay.ID).First(env.client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if got := folioBalance(t, env.client, folio.ID); got != "100.00" {
		t.Fatalf("balance after switching to line-by-line = %s, want 100.00", got)
	}

	// Switch back to One amount (500.00) -> migrated lines reversed.
	env.client.PutJSON(env.base+"/opening-balance", map[string]string{"amount": "500.00", "legacy_number": "F9"}).AssertRedirect(env.base + "/folio")
	if got := folioBalance(t, env.client, folio.ID); got != "500.00" {
		t.Fatalf("balance after switching back to opening balance = %s, want 500.00", got)
	}

	// Closing migration window blocks both GET and PUT.
	if _, err := db.Exec(env.client.Context(), `
		insert into property_settings (property_id, migration_window_days, created_at, updated_at)
		values (?, 0, now(), now())
		on conflict (property_id) do update set migration_window_days = 0
	`, env.f.Prop.ID); err != nil {
		t.Fatal(err)
	}
	env.client.Get(env.url).AssertRedirect(env.base + "/folio")
	env.client.PutJSON(env.url, map[string]any{
		"rows": []map[string]any{{"key": "n2", "kind": "room", "service_date": d1, "quantity": 1, "amount": "50.00"}},
	}).AssertInvalid("rows")
	_ = numeric.MustParse("0.00")
	_ = ledger.OldRowRoom
}
