package ledger_test

import (
	"fmt"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions/ledger"
	"app/models"
	"app/tests"
	"app/tests/fixtures"
)

func TestUndoCheckInRevertsSameDayAndRefusesPostedNightOrNextBusinessDate(t *testing.T) {
	client := tests.New(t)
	f := fixtures.CreateStayFixture(client)
	client = client.ActingAs(&f.User)
	stay := fixtures.CreateBookedStay(t, f, f.Prop.BusinessDate, f.Prop.BusinessDate.AddDays(2), client)
	base := fmt.Sprintf("/p/%s/stays/%d", f.Prop.Code, stay.ID)

	// Check in and record an advance payment (kept after undo).
	if _, err := ledger.TransitionStayStatus(client.Context(), &f.Prop, &f.User, stay.ID, models.StayCheckedIn); err != nil {
		t.Fatal(err)
	}
	client.PostJSON(base+"/payments", map[string]any{
		"amount": "100.00", "purpose": "advance", "idempotency_key": "undo-adv-1",
	}).AssertRedirect(base + "/folio")

	// Empty reason is refused.
	client.PostJSON(base+"/undo-check-in", map[string]string{"reason": ""}).AssertInvalid("reason")

	// Valid undo during the same open business date reverts to confirmed and keeps unit + payment.
	client.PostJSON(base+"/undo-check-in", map[string]string{"reason": "Wrong reservation"}).AssertRedirect(base)
	client.AssertDatabaseHas("stays", db.Values{"id": stay.ID, "status": "confirmed", "checked_in_at": nil, "unit_id": f.UnitA.ID})
	client.AssertDatabaseHas("payments", db.Values{"property_id": f.Prop.ID, "amount": "100.00"})
	client.AssertDatabaseHas("activity_logs", db.Values{"property_id": f.Prop.ID, "event": "reservation.unit_check_in_undone"})

	// Check in again, then post night 1 -> undo check-in is refused.
	if _, err := ledger.TransitionStayStatus(client.Context(), &f.Prop, &f.User, stay.ID, models.StayCheckedIn); err != nil {
		t.Fatal(err)
	}
	if _, err := ledger.PostNightCharge(client.Context(), &f.Prop, &f.User, stay.ID, new(f.Prop.BusinessDate)); err != nil {
		t.Fatal(err)
	}
	client.PostJSON(base+"/undo-check-in", map[string]string{"reason": "Mistake"}).AssertInvalid("undo_check_in")
	client.AssertDatabaseHas("stays", db.Values{"id": stay.ID, "status": "checked_in"})

	// A stay checked in before business_dates.opened_at is refused (audit already ran).
	if _, err := db.Exec(client.Context(), `
		insert into business_dates (property_id, date, status, opened_at, created_at, updated_at)
		values (?, ?, 'open', ?, now(), now())
		on conflict (property_id, date) do update set opened_at = excluded.opened_at
	`, f.Prop.ID, f.Prop.BusinessDate, date.Now(client.Context())); err != nil {
		t.Fatal(err)
	}
	stay2 := fixtures.CreateBookedStay(t, f, f.Prop.BusinessDate.AddDays(3), f.Prop.BusinessDate.AddDays(5), client)
	if _, err := ledger.TransitionStayStatus(client.Context(), &f.Prop, &f.User, stay2.ID, models.StayCheckedIn); err != nil {
		t.Fatal(err)
	}
	earlier := date.Now(client.Context()).Add(-48 * time.Hour)
	if _, err := db.Exec(client.Context(), "update stays set checked_in_at = ? where id = ?", earlier, stay2.ID); err != nil {
		t.Fatal(err)
	}
	client.PostJSON(fmt.Sprintf("/p/%s/stays/%d/undo-check-in", f.Prop.Code, stay2.ID), map[string]string{"reason": "Too late"}).
		AssertInvalid("undo_check_in")
}

func TestEarlyCheckOutPostsFeeRefundsCreditTrimsNightsAndRollsBackWhenUnsettled(t *testing.T) {
	client := tests.New(t)
	f := fixtures.CreateStayFixture(client)
	client = client.ActingAs(&f.User)
	if _, err := db.Exec(client.Context(), "delete from taxes where property_id = ?", f.Prop.ID); err != nil {
		t.Fatal(err)
	}
	tax := models.Tax{
		PropertyID: f.Prop.ID, Name: "SST 8%", Code: "SST",
		RateType: models.TaxRatePercent, Rate: numeric.MustParse("8.00"), Enabled: true,
	}
	if err := model.Create(client.Context(), &tax); err != nil {
		t.Fatal(err)
	}
	fixtures.LinkTax(t, client, f.Prop.ID, tax.ID, "early_departure_revenue")
	if _, err := db.Exec(client.Context(), `
		insert into unit_revenue_policies (property_id, policy_type, charge_type, charge_value, created_at, updated_at)
		values (?, 'early_departure', 'fixed', 50.00, now(), now())
		on conflict (property_id, policy_type) do update set charge_type = 'fixed', charge_value = 50.00
	`, f.Prop.ID); err != nil {
		t.Fatal(err)
	}

	// Book 3 nights from business_date - 1 to business_date + 2.
	arr := f.Prop.BusinessDate.AddDays(-1)
	dep := f.Prop.BusinessDate.AddDays(2)
	stay := fixtures.CreateBookedStay(t, f, arr, dep, client)
	if _, err := ledger.TransitionStayStatus(client.Context(), &f.Prop, &f.User, stay.ID, models.StayCheckedIn); err != nil {
		t.Fatal(err)
	}
	base := fmt.Sprintf("/p/%s/stays/%d", f.Prop.Code, stay.ID)

	// Add an unposted future add-on on business_date (should be trimmed).
	item := addOnTestItem(t, client, f, "BFAST", "20.00", models.ChargingPerItem, false)
	if err := ledger.AddStayAddOn(client.Context(), &f.Prop, &f.User, stay.ID, ledger.StayAddOnInput{
		ChargeItemID: item.ID, Quantity: new(1), UnitAmount: new(numeric.MustParse("20.00")), ServiceDate: new(f.Prop.BusinessDate),
	}); err != nil {
		t.Fatal(err)
	}

	// Without payment, early check-out refuses (balance 54.00 != 0) and rolls back fee + nights.
	client.PostJSON(base+"/early-check-out", map[string]any{"expected_fee": "50.00"}).AssertInvalid("early_check_out")
	client.AssertDatabaseHas("stays", db.Values{"id": stay.ID, "status": "checked_in", "departure_date": dep})
	client.AssertDatabaseCount("stay_nights", 3)
	client.AssertDatabaseCount("folio_lines", 0)

	// Pay 100.00 advance -> fee 50.00 + 4.00 tax = 54.00, refund 46.00 credit, folio closes at 0.00, 1 night remains.
	client.PostJSON(base+"/payments", map[string]any{
		"amount": "100.00", "purpose": "advance", "idempotency_key": "early-adv-1",
	}).AssertRedirect(base + "/folio")
	client.PostJSON(base+"/early-check-out", map[string]any{
		"expected_fee": "50.00", "refund_credit": true, "idempotency_key": "early-ref-1",
	}).AssertRedirect(base)

	client.AssertDatabaseHas("stays", db.Values{"id": stay.ID, "status": "checked_out", "departure_date": f.Prop.BusinessDate})
	client.AssertDatabaseCount("stay_nights", 1)
	client.AssertDatabaseCount("stay_add_ons", 0)
	client.AssertDatabaseHas("folio_lines", db.Values{"idempotency_key": fmt.Sprintf("early_departure:%d:1", stay.ID), "amount": "50.00"})
	client.AssertDatabaseHas("folio_lines", db.Values{"kind": "tax", "amount": "4.00"})
	client.AssertDatabaseHas("payments", db.Values{"property_id": f.Prop.ID, "amount": "46.00"})
	client.AssertDatabaseHas("folios", db.Values{"stay_id": stay.ID, "status": "closed"})
	client.AssertDatabaseHas("cleaning_tasks", db.Values{"property_id": f.Prop.ID, "stay_id": stay.ID})

	// Stay arriving today cannot early check out (use undo check-in instead).
	todayStay := fixtures.CreateBookedStay(t, f, f.Prop.BusinessDate, f.Prop.BusinessDate.AddDays(2), client)
	if _, err := ledger.TransitionStayStatus(client.Context(), &f.Prop, &f.User, todayStay.ID, models.StayCheckedIn); err != nil {
		t.Fatal(err)
	}
	client.PostJSON(fmt.Sprintf("/p/%s/stays/%d/early-check-out", f.Prop.Code, todayStay.ID), map[string]any{}).
		AssertInvalid("early_check_out")
}
