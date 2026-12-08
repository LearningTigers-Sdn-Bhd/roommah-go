package ledger_test

import (
	"errors"
	"fmt"
	"testing"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions/ledger"
	"app/database/factories"
	"app/models"
	"app/tests"
	"app/tests/fixtures"
)

type psEnv struct {
	client *laraveltest.Client
	f      fixtures.StayFixture
	guest  models.Guest
	url    string
	base   string
}

func setupPastStayEnv(t *testing.T) psEnv {
	t.Helper()
	client := tests.New(t)
	f := fixtures.CreateStayFixture(client)
	client = client.ActingAs(&f.User)
	goLive := parseTestDate(t, "2026-10-10")
	bd := parseTestDate(t, "2026-10-14")
	if _, err := db.Exec(client.Context(), "update properties set business_date = ? where id = ?", bd, f.Prop.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(client.Context(), "insert into business_dates (property_id, date, status, opened_at) values (?, ?, 'closed', now()), (?, ?, 'open', now()) on conflict (property_id, date) do nothing", f.Prop.ID, goLive, f.Prop.ID, bd); err != nil {
		t.Fatal(err)
	}
	f.Prop.BusinessDate = bd
	if _, err := db.Exec(client.Context(), "delete from taxes where property_id = ?", f.Prop.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(client.Context(), "delete from daily_rates where rate_plan_id = ?", f.Plan.ID); err != nil {
		t.Fatal(err)
	}
	for d := parseTestDate(t, "2026-10-06"); !d.After(parseTestDate(t, "2026-10-20")); d = d.AddDays(1) {
		r := models.DailyRate{PropertyID: f.Prop.ID, RatePlanID: f.Plan.ID, UnitTypeID: f.UnitType.ID, Date: d, Amount: new(numeric.MustParse("100.00"))}
		if err := model.Create(client.Context(), &r); err != nil {
			t.Fatal(err)
		}
	}
	guest := client.Create(factories.Guest.For("property", f.Prop))
	base := fmt.Sprintf("/p/%s/stays", f.Prop.Code)
	return psEnv{client: client, f: f, guest: guest, url: base + "/past", base: base}
}

func (e psEnv) body(unitID int64, overrides map[string]any) map[string]any {
	m := map[string]any{
		"mode": "past", "unit_type_id": e.f.UnitType.ID, "unit_id": unitID, "rate_plan_id": e.f.Plan.ID,
		"arrival_date": "2026-10-12", "arrival_time": "15:00", "departure_date": "2026-10-16", "departure_time": "11:00",
		"adults": 2, "guest_id": e.guest.ID, "reason": "Walk-in entered late",
	}
	for k, v := range overrides {
		m[k] = v
	}
	return m
}

func TestPastStayChecksInPostsMissedNightsAndHandlesAlreadyCheckedOut(t *testing.T) {
	env := setupPastStayEnv(t)
	// Refusals: arrival today, before go-live, already checked out departing after today, blank reason.
	env.client.PostJSON(env.url, env.body(env.f.UnitA.ID, map[string]any{"arrival_date": "2026-10-14"})).AssertInvalid("past_stay")
	env.client.PostJSON(env.url, env.body(env.f.UnitA.ID, map[string]any{"arrival_date": "2026-10-09"})).AssertInvalid("past_stay")
	env.client.PostJSON(env.url, env.body(env.f.UnitA.ID, map[string]any{"already_checked_out": true, "departure_date": "2026-10-16"})).AssertInvalid("past_stay")
	env.client.PostJSON(env.url, env.body(env.f.UnitA.ID, map[string]any{"reason": "   "})).AssertInvalid("past_stay")
	env.client.AssertDatabaseCount("stays", 0)

	// Still in house: 2026-10-12..16 -> posts 12 & 13 on posting_date 2026-10-14.
	resA := env.client.PostJSON(env.url, env.body(env.f.UnitA.ID, nil))
	stayA, err := model.Query[models.Stay]().WhereEq("unit_id", env.f.UnitA.ID).First(env.client.Context())
	if err != nil {
		t.Fatal(err)
	}
	resA.AssertRedirect(fmt.Sprintf("%s/%d/folio", env.base, stayA.ID))
	if stayA.Status != models.StayCheckedIn || stayA.CheckedInAt == nil || stayA.CheckedInAt.UTC().Format("2006-01-02 15:04") != "2026-10-12 15:00" {
		t.Fatalf("stayA status=%s checked_in_at=%v", stayA.Status, stayA.CheckedInAt)
	}
	nightDates, err := db.Select[date.Date](env.client.Context(), "select service_date from folio_lines where idempotency_key like 'night:%' order by service_date")
	if err != nil || len(nightDates) != 2 || nightDates[0].String() != "2026-10-12" || nightDates[1].String() != "2026-10-13" {
		t.Fatalf("nightDates = %v (err=%v)", nightDates, err)
	}
	env.client.AssertDatabaseHas("activity_logs", db.Values{"property_id": env.f.Prop.ID, "event": "reservation.past_stay_created"})

	// Already checked out: 2026-10-11..13 on UnitB -> checked_out, folio stays OPEN with 200.00, no turnover task.
	resB := env.client.PostJSON(env.url, env.body(env.f.UnitB.ID, map[string]any{
		"arrival_date": "2026-10-11", "departure_date": "2026-10-13", "already_checked_out": true,
	}))
	stayB, err := model.Query[models.Stay]().WhereEq("unit_id", env.f.UnitB.ID).First(env.client.Context())
	if err != nil {
		t.Fatal(err)
	}
	resB.AssertRedirect(fmt.Sprintf("%s/%d/folio", env.base, stayB.ID))
	folioB, err := model.Query[models.Folio]().WhereEq("stay_id", stayB.ID).First(env.client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if stayB.Status != models.StayCheckedOut || folioB.Status != models.FolioOpen || folioBalance(t, env.client, folioB.ID) != "200.00" {
		t.Fatalf("stayB=%s folioB=%s bal=%s", stayB.Status, folioB.Status, folioBalance(t, env.client, folioB.ID))
	}
	env.client.AssertDatabaseCount("cleaning_tasks", 0)
}

func TestMigratedStayChargesOnlyFromGoLiveAndHandlesOpeningBalanceOrCopy(t *testing.T) {
	env := setupPastStayEnv(t)
	// Exact Estatell CreateMigratedStayTest numbers: 2026-10-08..16, go-live 10 Oct, business 14 Oct, 100/night + 1080 opening = 1480.00.
	resA := env.client.PostJSON(env.url, env.body(env.f.UnitA.ID, map[string]any{
		"mode": "migrated", "arrival_date": "2026-10-08", "departure_date": "2026-10-16",
		"reason": "Migrated from old PMS", "old_folio": "one_amount", "opening_amount": "1080.00", "legacy_number": "F1203",
	}))
	stayA, err := model.Query[models.Stay]().WhereEq("unit_id", env.f.UnitA.ID).First(env.client.Context())
	if err != nil {
		t.Fatal(err)
	}
	resA.AssertRedirect(fmt.Sprintf("%s/%d/folio", env.base, stayA.ID))
	folioA, err := model.Query[models.Folio]().WhereEq("stay_id", stayA.ID).First(env.client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if got := folioBalance(t, env.client, folioA.ID); got != "1480.00" {
		t.Fatalf("balance = %s, want 1480.00", got)
	}
	if folioA.LegacyNumber == nil || *folioA.LegacyNumber != "F1203" {
		t.Fatalf("legacy_number = %v, want F1203", folioA.LegacyNumber)
	}
	// Pre-go-live night cannot be charged manually either.
	preGoLive := parseTestDate(t, "2026-10-08")
	if _, err := ledger.PostNightCharge(env.client.Context(), &env.f.Prop, &env.f.User, stayA.ID, &preGoLive); !errors.Is(err, ledger.ErrNightBeforeGoLive) {
		t.Fatalf("PostNightCharge before go-live err = %v, want ErrNightBeforeGoLive", err)
	}
	// Scheduled rows exclude pre-go-live nights (only 2026-10-14 and 2026-10-15).
	stmt, err := ledger.BuildFolioStatement(env.client.Context(), &env.f.Prop, &stayA)
	if err != nil {
		t.Fatal(err)
	}
	if stmt.UnpostedNights != 2 {
		t.Fatalf("UnpostedNights = %d, want 2 (14 & 15 Oct)", stmt.UnpostedNights)
	}
	// Copy line by line on UnitB redirects to /old-folio and writes no opening line.
	res := env.client.PostJSON(env.url, env.body(env.f.UnitB.ID, map[string]any{
		"mode": "migrated", "arrival_date": "2026-10-08", "departure_date": "2026-10-16",
		"reason": "Migrated copy", "old_folio": "copy_line_by_line", "opening_amount": "",
	}))
	stayB, err := model.Query[models.Stay]().WhereEq("unit_id", env.f.UnitB.ID).First(env.client.Context())
	if err != nil {
		t.Fatal(err)
	}
	res.AssertRedirect(fmt.Sprintf("%s/%d/old-folio", env.base, stayB.ID))
	env.client.AssertDatabaseHas("activity_logs", db.Values{"property_id": env.f.Prop.ID, "event": "reservation.migrated_stay_created"})
}

func TestOldStayClosesFolioWithoutInvoiceNumberAndAllowsMissingPreGoLiveRates(t *testing.T) {
	env := setupPastStayEnv(t)
	// Delete rates before go-live -> pre-go-live nights price at 0.00 cleanly!
	if _, err := db.Exec(env.client.Context(), "delete from daily_rates where rate_plan_id = ? and date < ?", env.f.Plan.ID, parseTestDate(t, "2026-10-10")); err != nil {
		t.Fatal(err)
	}
	// Old stay 2026-10-08..09: closed folio without invoice number, 0 folio_lines, no cleaning task.
	res := env.client.PostJSON(env.url, env.body(env.f.UnitA.ID, map[string]any{
		"mode": "old", "arrival_date": "2026-10-08", "departure_date": "2026-10-09", "reason": "Stay before go-live",
	}))
	stayA, err := model.Query[models.Stay]().WhereEq("unit_id", env.f.UnitA.ID).First(env.client.Context())
	if err != nil {
		t.Fatal(err)
	}
	res.AssertRedirect(fmt.Sprintf("%s/%d", env.base, stayA.ID))
	folioA, err := model.Query[models.Folio]().WhereEq("stay_id", stayA.ID).First(env.client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if stayA.Status != models.StayCheckedOut || folioA.Status != models.FolioClosed || folioA.InvoiceNumber != nil {
		t.Fatalf("stay=%s folio=%s inv=%v", stayA.Status, folioA.Status, folioA.InvoiceNumber)
	}
	env.client.AssertDatabaseCount("folio_lines", 0)
	env.client.AssertDatabaseCount("cleaning_tasks", 0)
	env.client.AssertDatabaseHas("stay_nights", db.Values{"stay_id": stayA.ID, "amount": "0.00"})
	env.client.AssertDatabaseHas("activity_logs", db.Values{"property_id": env.f.Prop.ID, "event": "reservation.old_stay_created"})

	// Missing rate on/after go-live is still refused.
	if _, err := db.Exec(env.client.Context(), "delete from daily_rates where rate_plan_id = ? and date >= ?", env.f.Plan.ID, parseTestDate(t, "2026-10-11")); err != nil {
		t.Fatal(err)
	}
	env.client.PostJSON(env.url, env.body(env.f.UnitB.ID, map[string]any{
		"mode": "migrated", "arrival_date": "2026-10-08", "departure_date": "2026-10-16", "reason": "Missing post-go-live rate",
	})).AssertInvalid("past_stay")

	// Closed migration window (3 days when business_date is goLive + 4) redirects GET /migrated to /past and refuses POST.
	if _, err := db.Exec(env.client.Context(), "insert into property_settings (property_id, migration_window_days) values (?, 3) on conflict (property_id) do update set migration_window_days = 3", env.f.Prop.ID); err != nil {
		t.Fatal(err)
	}
	env.client.Get(env.base + "/migrated").AssertRedirect(env.url)
	env.client.PostJSON(env.url, env.body(env.f.UnitB.ID, map[string]any{
		"mode": "old", "arrival_date": "2026-10-08", "departure_date": "2026-10-09", "reason": "Late old stay",
	})).AssertInvalid("past_stay")
}
