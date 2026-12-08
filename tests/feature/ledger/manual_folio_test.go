package ledger_test

import (
	"fmt"
	"testing"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions/ledger"
	"app/models"
	"app/tests"
	"app/tests/fixtures"
)

type mfEnv struct {
	client  *laraveltest.Client
	f       fixtures.StayFixture
	stay    models.Stay
	folio   models.Folio
	minibar models.ChargeItem
	sst     models.Tax
	cash    models.PaymentMethodConfig
	base    string
}

func parseTestDate(t *testing.T, s string) date.Date {
	t.Helper()
	d, err := date.Parse(s)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func setupManualFolioEnv(t *testing.T) mfEnv {
	t.Helper()
	client := tests.New(t)
	f := fixtures.CreateStayFixture(client)
	client = client.ActingAs(&f.User)
	bd := parseTestDate(t, "2026-10-13")
	goLive := parseTestDate(t, "2026-10-10")
	if _, err := db.Exec(client.Context(), "update properties set business_date = ? where id = ?", bd, f.Prop.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(client.Context(), "insert into business_dates (property_id, date, status, opened_at) values (?, ?, 'closed', now()), (?, ?, 'open', now()) on conflict (property_id, date) do nothing", f.Prop.ID, goLive, f.Prop.ID, bd); err != nil {
		t.Fatal(err)
	}
	f.Prop.BusinessDate = bd
	stay := fixtures.CreateBookedStay(t, f, bd, bd.AddDays(2), client)
	if _, err := db.Exec(client.Context(), "update stays set status = 'checked_in', checked_in_at = now() where id = ?", stay.ID); err != nil {
		t.Fatal(err)
	}
	stay.Status = models.StayCheckedIn
	if _, err := db.Exec(client.Context(), "delete from taxes where property_id = ?", f.Prop.ID); err != nil {
		t.Fatal(err)
	}
	sst := models.Tax{
		PropertyID: f.Prop.ID, Code: "SST", Name: "SST", RateType: models.TaxRatePercent,
		Rate: numeric.MustParse("8.00"), IsInclusive: false, Enabled: true,
	}
	if err := model.Create(client.Context(), &sst); err != nil {
		t.Fatal(err)
	}
	minibar := addOnTestItem(t, client, f, "MINIBAR", "6.00", models.ChargingPerItem, true)
	if _, err := db.Exec(client.Context(), "update charge_items set allow_override = true where id = ?", minibar.ID); err != nil {
		t.Fatal(err)
	}
	minibar.AllowOverride = true
	if _, err := db.Exec(client.Context(), "insert into tax_transaction_codes (tax_id, transaction_code_id) values (?, ?) on conflict do nothing", sst.ID, minibar.TransactionCodeID); err != nil {
		t.Fatal(err)
	}
	cash, err := model.Query[models.PaymentMethodConfig]().WhereEq("property_id", f.Prop.ID).WhereEq("type", models.MethodCash).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	folio, err := ledger.FindOrCreateFolio(client.Context(), &f.Prop, &stay)
	if err != nil {
		t.Fatal(err)
	}
	return mfEnv{
		client: client, f: f, stay: stay, folio: folio, minibar: minibar, sst: sst, cash: cash,
		base: fmt.Sprintf("/p/%s/stays/%d", f.Prop.Code, stay.ID),
	}
}

func TestManualBatchPostsChargePaymentRefundWithServiceDatesAndReplays(t *testing.T) {
	env := setupManualFolioEnv(t)
	firstPay, err := ledger.RecordPayment(env.client.Context(), &env.f.Prop, &env.f.User, env.stay.ID, ledger.RecordPaymentInput{
		PaymentMethodID: &env.cash.ID, Purpose: models.PurposeSettlement, Amount: numeric.MustParse("100.00"), IdempotencyKey: "mf-init",
	})
	if err != nil {
		t.Fatal(err)
	}
	payload := map[string]any{
		"reason_option":   "paper_folio",
		"idempotency_key": "mf-batch-1",
		"rows": []map[string]any{
			{"key": "c1", "type": "charge", "service_date": "2026-10-11", "charge_item_id": env.minibar.ID, "quantity": 2, "amount": "6.00"},
			{"key": "p1", "type": "payment", "service_date": "2026-10-12", "payment_method_id": env.cash.ID, "purpose": "settlement", "amount": "50.00"},
			{"key": "r1", "type": "refund", "service_date": "2026-10-13", "payment_id": firstPay.Payment.ID, "amount": "20.00"},
		},
	}
	env.client.PostJSON(env.base+"/manual-folio", payload).AssertRedirect(env.base + "/folio")
	env.client.PostJSON(env.base+"/manual-folio", payload).AssertRedirect(env.base + "/folio")

	env.client.AssertDatabaseCount("folio_manual_batches", 1)
	env.client.AssertDatabaseHas("folio_manual_batches", db.Values{"reason": "Entering charges from the paper folio"})
	// -100.00 + (12.00 + 0.96) - 50.00 + 20.00 = -117.04 (matches Estatell PostManualBatchTest)
	if got := folioBalance(t, env.client, env.folio.ID); got != "-117.04" {
		t.Fatalf("balance = %s, want -117.04", got)
	}
	serviceDates, err := db.Select[date.Date](env.client.Context(), `
		select service_date from folio_lines where manual_batch_id is not null and parent_line_id is null order by id
	`)
	if err != nil || len(serviceDates) != 3 {
		t.Fatalf("serviceDates = %v (err=%v)", serviceDates, err)
	}
	if serviceDates[0].String() != "2026-10-11" || serviceDates[1].String() != "2026-10-12" || serviceDates[2].String() != "2026-10-13" {
		t.Fatalf("unexpected serviceDates = %v", serviceDates)
	}
	env.client.AssertDatabaseHas("activity_logs", db.Values{"property_id": env.f.Prop.ID, "event": "folio.manual_batch_posted"})
}

func TestManualBatchRollsBackOnRefusalAndClosesWhenSettled(t *testing.T) {
	env := setupManualFolioEnv(t)
	env.client.PostJSON(env.base+"/manual-folio", map[string]any{
		"reason_option":   "missed_charge",
		"idempotency_key": "mf-bad-date",
		"rows": []map[string]any{
			{"key": "p1", "type": "payment", "service_date": "2026-10-13", "payment_method_id": env.cash.ID, "amount": "40.00"},
			{"key": "c1", "type": "charge", "service_date": "2026-10-20", "charge_item_id": env.minibar.ID, "quantity": 1, "amount": "6.00"},
		},
	}).AssertInvalid("manual_batch")
	env.client.AssertDatabaseCount("folio_manual_batches", 0)
	env.client.AssertDatabaseCount("folio_lines", 0)
	env.client.AssertDatabaseCount("payments", 0)

	env.client.PostJSON(env.base+"/manual-folio", map[string]any{
		"reason_option":   "missed_charge",
		"idempotency_key": "mf-bad-close",
		"close_folio":     true,
		"rows": []map[string]any{
			{"key": "c1", "type": "charge", "service_date": "2026-10-13", "charge_item_id": env.minibar.ID, "quantity": 1, "amount": "10.00", "override_taxes": true, "tax_ids": []int64{}},
		},
	}).AssertInvalid("manual_batch")
	env.client.AssertDatabaseCount("folio_lines", 0)
	env.client.AssertDatabaseHas("folios", db.Values{"id": env.folio.ID, "status": "open"})

	env.client.PostJSON(env.base+"/manual-folio", map[string]any{
		"reason_option":   "other",
		"reason_details":  "Settled from paper log",
		"idempotency_key": "mf-close-ok",
		"close_folio":     true,
		"rows": []map[string]any{
			{"key": "c1", "type": "charge", "service_date": "2026-10-13", "charge_item_id": env.minibar.ID, "quantity": 1, "amount": "10.00", "override_taxes": true, "tax_ids": []int64{}},
			{"key": "p1", "type": "payment", "service_date": "2026-10-13", "payment_method_id": env.cash.ID, "amount": "10.00"},
		},
	}).AssertRedirect(env.base + "/folio")
	env.client.AssertDatabaseHas("folios", db.Values{"id": env.folio.ID, "status": "closed"})
}

func TestEditFolioLinePreviewReplacesLineAndRefusesInvalid(t *testing.T) {
	env := setupManualFolioEnv(t)
	posted, err := ledger.PostManualCharge(env.client.Context(), &env.f.Prop, &env.f.User, env.stay.ID, ledger.ManualChargeInput{
		ChargeItemID: &env.minibar.ID, Description: "Minibar", Quantity: 1, UnitAmount: numeric.MustParse("100.00"),
		ServiceDate: new(parseTestDate(t, "2026-10-11")), IdempotencyKey: "el-1",
	})
	if err != nil {
		t.Fatal(err)
	}
	line := posted.Lines[0]
	env.client.PostJSON(fmt.Sprintf("%s/folio-lines/%d/edit/preview", env.base, line.ID), map[string]any{
		"description": "Minibar", "amount": "60.00", "quantity": 1, "tax_ids": []int64{env.sst.ID},
	}).AssertOK().
		AssertJSONPath("beforeTotal", "108.00").
		AssertJSONPath("afterTotal", "64.80").
		AssertJSONPath("difference", "-43.20")

	env.client.PostJSON(fmt.Sprintf("%s/folio-lines/%d/edit", env.base, line.ID), map[string]any{
		"description": "Minibar", "amount": "100.00", "quantity": 1, "tax_ids": []int64{env.sst.ID},
		"reason": "Nothing changed", "idempotency_key": "el-noop",
	}).AssertInvalid("line")
	env.client.AssertDatabaseCount("folio_manual_batches", 0)

	otherTax := models.Tax{
		PropertyID: env.f.Prop.ID, Code: "TOUR", Name: "Tourism", RateType: models.TaxRatePercent,
		Rate: numeric.MustParse("10.00"), IsInclusive: false, Enabled: true,
	}
	if err := model.Create(env.client.Context(), &otherTax); err != nil {
		t.Fatal(err)
	}
	editBody := map[string]any{
		"description": "Minibar, 2 drinks", "amount": "60.00", "quantity": 2, "tax_ids": []int64{otherTax.ID},
		"reason": "Rate was wrong in the old system", "idempotency_key": "el-apply-1",
	}
	env.client.PostJSON(fmt.Sprintf("%s/folio-lines/%d/edit", env.base, line.ID), editBody).AssertRedirect(env.base + "/folio")
	env.client.PostJSON(fmt.Sprintf("%s/folio-lines/%d/edit", env.base, line.ID), editBody).AssertRedirect(env.base + "/folio")

	if got := folioBalance(t, env.client, env.folio.ID); got != "132.00" {
		t.Fatalf("balance = %s, want 132.00", got)
	}
	env.client.AssertDatabaseHas("folio_lines", db.Values{"idempotency_key": fmt.Sprintf("edit:%d", line.ID), "service_date": parseTestDate(t, "2026-10-11"), "amount": "120.00"})
	env.client.AssertDatabaseHas("folio_lines", db.Values{"reversal_of_id": line.ID})
	env.client.AssertDatabaseCount("folio_manual_batches", 1)
	env.client.AssertDatabaseHas("activity_logs", db.Values{"property_id": env.f.Prop.ID, "event": "folio.line_edited"})
}

func TestRecalculateLineTaxReplacesTaxesAndRefusesUnchanged(t *testing.T) {
	env := setupManualFolioEnv(t)
	posted, err := ledger.PostManualCharge(env.client.Context(), &env.f.Prop, &env.f.User, env.stay.ID, ledger.ManualChargeInput{
		ChargeItemID: &env.minibar.ID, Description: "Minibar", Quantity: 1, UnitAmount: numeric.MustParse("100.00"), IdempotencyKey: "rt-1",
	})
	if err != nil {
		t.Fatal(err)
	}
	line, taxLine := posted.Lines[0], posted.Lines[1]
	url := fmt.Sprintf("%s/folio-lines/%d/recalculate-tax", env.base, line.ID)

	env.client.PostJSON(url, map[string]any{"reason": "Fixing a mistake", "idempotency_key": "rt-k1"}).AssertInvalid("line")
	env.client.AssertDatabaseCount("folio_manual_batches", 0)

	if err := ledger.RemoveLineTax(env.client.Context(), &env.f.Prop, &env.f.User, env.stay.ID, line.ID, taxLine.ID); err != nil {
		t.Fatal(err)
	}
	if got := folioBalance(t, env.client, env.folio.ID); got != "100.00" {
		t.Fatalf("balance after tax removal = %s, want 100.00", got)
	}
	env.client.PostJSON(url, map[string]any{"reason_option": "fix_mistake", "idempotency_key": "rt-k2"}).AssertRedirect(env.base + "/folio")

	if got := folioBalance(t, env.client, env.folio.ID); got != "108.00" {
		t.Fatalf("balance after recalc = %s, want 108.00", got)
	}
	env.client.AssertDatabaseHas("folio_lines", db.Values{
		"idempotency_key": fmt.Sprintf("tax-recalc:%d:0:tax:%d", line.ID, env.sst.ID), "amount": "8.00",
	})
	env.client.AssertDatabaseHas("activity_logs", db.Values{"property_id": env.f.Prop.ID, "event": "folio.line_tax_recalculated"})
}
