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

func setupCancelNoShowFixture(t *testing.T) (*laraveltest.Client, fixtures.StayFixture, models.Stay) {
	t.Helper()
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
	fixtures.LinkTax(t, client, f.Prop.ID, tax.ID, "cancellation_revenue", "no_show_revenue")
	for _, pair := range []struct {
		pt  models.UnitRevenuePolicyType
		val string
	}{
		{models.PolicyCancellation, "75.00"},
		{models.PolicyNoShow, "60.00"},
	} {
		if _, err := db.Exec(client.Context(), `
			insert into unit_revenue_policies (property_id, policy_type, charge_type, charge_value, created_at, updated_at)
			values (?, ?, 'fixed', ?, now(), now())
			on conflict (property_id, policy_type) do update set charge_type = 'fixed', charge_value = excluded.charge_value
		`, f.Prop.ID, pair.pt, pair.val); err != nil {
			t.Fatal(err)
		}
	}
	stay := fixtures.CreateBookedStay(t, f, f.Prop.BusinessDate, f.Prop.BusinessDate.AddDays(2), client)
	return client, f, stay
}

func TestStaffCancelPostsPolicyFeeTaxAndRefundsCredit(t *testing.T) {
	client, f, stay := setupCancelNoShowFixture(t)
	base := fmt.Sprintf("/p/%s/stays/%d", f.Prop.Code, stay.ID)

	// Record a 200.00 advance payment so cancelling with 75.00 + 6.00 tax leaves 119.00 credit to refund.
	client.PostJSON(base+"/payments", map[string]any{
		"amount": "200.00", "purpose": "advance", "idempotency_key": "adv-cancel-1",
	}).AssertRedirect(base + "/folio")

	client.PostJSON(base+"/cancel", map[string]any{
		"expected_fee": "75.00", "refund_credit": true, "idempotency_key": "cancel-ref-1",
	}).AssertRedirect(base)

	client.AssertDatabaseHas("stays", db.Values{"id": stay.ID, "status": "cancelled", "unit_id": nil})
	client.AssertDatabaseHas("folio_lines", db.Values{
		"idempotency_key": fmt.Sprintf("cancel:%d:1", stay.ID), "amount": "75.00",
	})
	client.AssertDatabaseHas("folio_lines", db.Values{"kind": "tax", "amount": "6.00"})
	client.AssertDatabaseHas("payments", db.Values{"property_id": f.Prop.ID, "amount": "119.00"})

	folio, err := model.Query[models.Folio]().WhereEq("property_id", f.Prop.ID).WhereEq("stay_id", stay.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if got := folioBalance(t, client, folio.ID); got != "0.00" {
		t.Fatalf("folio balance after cancel+refund = %s, want 0.00", got)
	}
	// Nights kept as history with unit_id released.
	client.AssertDatabaseCount("stay_nights", 2)
	client.AssertDatabaseMissing("stay_nights", db.Values{"stay_id": stay.ID, "unit_id": f.UnitA.ID})
}

func TestStaffCancelFreeWindowWaiveExpectedFeeAndAddOns(t *testing.T) {
	client, f, stay := setupCancelNoShowFixture(t)
	base := fmt.Sprintf("/p/%s/stays/%d", f.Prop.Code, stay.ID)

	// Mismatched expected_fee is refused and writes nothing.
	client.PostJSON(base+"/cancel", map[string]any{"expected_fee": "50.00"}).AssertInvalid("cancel")
	client.AssertDatabaseHas("stays", db.Values{"id": stay.ID, "status": "confirmed"})

	// DoNotCharge without reason is refused and keeps unit assigned.
	client.PostJSON(base+"/cancel", map[string]any{"do_not_charge": true}).AssertInvalid("cancel")
	client.AssertDatabaseHas("stays", db.Values{"id": stay.ID, "status": "confirmed", "unit_id": f.UnitA.ID})

	// Add an unposted add-on, then cancel with do_not_charge + reason + remove_add_ons.
	item := addOnTestItem(t, client, f, "SPA", "40.00", models.ChargingPerItem, false)
	if err := ledger.AddStayAddOn(client.Context(), &f.Prop, &f.User, stay.ID, ledger.StayAddOnInput{
		ChargeItemID: item.ID, Quantity: new(1), UnitAmount: new(numeric.MustParse("40.00")),
	}); err != nil {
		t.Fatal(err)
	}
	client.PostJSON(base+"/cancel", map[string]any{
		"do_not_charge": true, "reason": "Guest was ill", "remove_add_ons": true,
	}).AssertRedirect(base)
	client.AssertDatabaseHas("stays", db.Values{"id": stay.ID, "status": "cancelled"})
	client.AssertDatabaseCount("folio_lines", 0)
	client.AssertDatabaseCount("stay_add_ons", 0)

	// Free cancellation window via BookingCancellationPolicy posts nothing.
	futureStay := fixtures.CreateBookedStay(t, f, f.Prop.BusinessDate.AddDays(5), f.Prop.BusinessDate.AddDays(7), client)
	policy := models.BookingCancellationPolicy{
		PropertyID: f.Prop.ID, Mode: models.BookingCancellationFixed, Basis: models.BookingCancellationWholeStay, Active: true,
	}
	if err := model.Create(client.Context(), &policy); err != nil {
		t.Fatal(err)
	}
	step := models.BookingCancellationStep{PolicyID: policy.ID, DaysBefore: 2, Value: numeric.MustParse("0.00")}
	if err := model.Create(client.Context(), &step); err != nil {
		t.Fatal(err)
	}
	futureBase := fmt.Sprintf("/p/%s/stays/%d", f.Prop.Code, futureStay.ID)
	client.PostJSON(futureBase+"/cancel", map[string]any{}).AssertRedirect(futureBase)
	client.AssertDatabaseHas("stays", db.Values{"id": futureStay.ID, "status": "cancelled"})
	client.AssertDatabaseCount("folio_lines", 0)
}

func TestStaffNoShowEnforcesArrivalDateAndPostsFee(t *testing.T) {
	client, f, stay := setupCancelNoShowFixture(t)
	future := fixtures.CreateBookedStay(t, f, f.Prop.BusinessDate.AddDays(3), f.Prop.BusinessDate.AddDays(5), client)

	// Before arrival date is refused.
	client.PostJSON(fmt.Sprintf("/p/%s/stays/%d/no-show", f.Prop.Code, future.ID), map[string]any{}).AssertInvalid("no_show")
	client.AssertDatabaseHas("stays", db.Values{"id": future.ID, "status": "confirmed"})

	// On arrival date posts 60.00 + 8% (4.80) tax and releases unit.
	base := fmt.Sprintf("/p/%s/stays/%d", f.Prop.Code, stay.ID)
	client.PostJSON(base+"/no-show", map[string]any{"expected_fee": "60.00"}).AssertRedirect(base)
	client.AssertDatabaseHas("stays", db.Values{"id": stay.ID, "status": "no_show", "unit_id": nil})
	client.AssertDatabaseHas("folio_lines", db.Values{
		"idempotency_key": fmt.Sprintf("no_show:%d:1", stay.ID), "amount": "60.00",
	})
	client.AssertDatabaseHas("folio_lines", db.Values{"kind": "tax", "amount": "4.80"})
}
