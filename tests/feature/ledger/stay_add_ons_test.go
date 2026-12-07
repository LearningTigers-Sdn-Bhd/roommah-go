package ledger_test

import (
	"fmt"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/actions/core"
	"app/models"
	"app/tests"
	"app/tests/fixtures"
)

func TestStayAddOnsPriceSnapshotAndNightRows(t *testing.T) {
	client := tests.New(t)
	f := fixtures.CreateStayFixture(client)
	client = client.ActingAs(&f.User)
	stay := fixtures.CreateBookedStay(t, f, f.Prop.BusinessDate, f.Prop.BusinessDate.AddDays(3), client)
	item := addOnTestItem(t, client, f, "BREAKFAST", "50.00", models.ChargingPerGuestNight, false)
	url := fmt.Sprintf("/p/%s/stays/%d", f.Prop.Code, stay.ID)
	client.PostJSON(url+"/add-ons", map[string]any{"charge_item_id": item.ID}).AssertRedirect(url)
	_, err := db.Exec(client.Context(), "update charge_items set default_amount = 80 where property_id = ? and id = ?", f.Prop.ID, item.ID)
	if err != nil {
		t.Fatal(err)
	}
	for i := range 3 {
		client.AssertDatabaseHas("stay_add_ons", db.Values{"stay_id": stay.ID, "charge_item_id": item.ID, "quantity": 2,
			"unit_amount": "50.00", "service_date": f.Prop.BusinessDate.AddDays(i).String()})
	}
	client.Get(url).AssertInertia("Stays/Show").AssertProp("addOns.0.name", "BREAKFAST")
}

func TestScheduledAddOnPostsOnceWithTax(t *testing.T) {
	client := tests.New(t)
	f := fixtures.CreateStayFixture(client)
	client = client.ActingAs(&f.User)
	stay := fixtures.CreateBookedStay(t, f, f.Prop.BusinessDate, f.Prop.BusinessDate.AddDays(3), client)
	item := addOnTestItem(t, client, f, "TRANSFER", "20.00", models.ChargingPerItem, false)
	if _, err := db.Exec(client.Context(), "update taxes set rate = 10 where property_id = ?", f.Prop.ID); err != nil {
		t.Fatal(err)
	}
	url := fmt.Sprintf("/p/%s/stays/%d", f.Prop.Code, stay.ID)
	client.PostJSON(url+"/add-ons", map[string]any{"charge_item_id": item.ID, "quantity": 2, "service_date": f.Prop.BusinessDate.String()}).AssertRedirect(url)
	client.PostJSON(url+"/status", map[string]string{"status": "checked_in"}).AssertRedirectContains("/stays/")
	audit := "/p/" + f.Prop.Code + "/night-audit"
	client.Post(audit, nil).AssertRedirect(audit)
	row, err := model.Query[models.StayAddOn]().WhereEq("stay_id", stay.ID).First(client.Context())
	if err != nil || row.FolioLineID == nil {
		t.Fatalf("scheduled add-on was not linked to a folio line: %#v, %v", row, err)
	}
	client.AssertDatabaseHas("folio_lines", db.Values{"id": *row.FolioLineID, "idempotency_key": fmt.Sprintf("addon:%d", row.ID),
		"source_id": row.ID, "posting_date": f.Prop.BusinessDate.String(), "user_id": nil, "amount": "40.00"})
	client.AssertDatabaseHas("folio_lines", db.Values{"parent_line_id": *row.FolioLineID, "amount": "4.00"})
	client.Delete(url + fmt.Sprintf("/add-ons/%d", row.ID)).AssertInvalid("add_ons")
	client.Post(audit, nil).AssertRedirect(audit)
	count, err := db.SelectOne[int](client.Context(), "select count(*) from folio_lines where source_type = 'stay_add_on' and source_id = ?", row.ID)
	if err != nil || count != 1 {
		t.Fatalf("expected one add-on posting: %d, %v", count, err)
	}
}

func TestStaffBookingAutoAddOn(t *testing.T) {
	client := tests.New(t)
	f := fixtures.CreateStayFixture(client)
	client = client.ActingAs(&f.User)
	item := addOnTestItem(t, client, f, "CLEANING", "50.00", models.ChargingPerStay, true)
	base := "/p/" + f.Prop.Code + "/stays"
	first := fixtures.CreateBookedStay(t, f, f.Prop.BusinessDate, f.Prop.BusinessDate.AddDays(1), client)
	client.AssertDatabaseHas("stay_add_ons", db.Values{"stay_id": first.ID, "charge_item_id": item.ID, "unit_amount": "50.00", "service_date": nil})
	client.PostJSON(fmt.Sprintf("%s/%d/status", base, first.ID), map[string]string{"status": "checked_in"}).AssertRedirectContains("/stays/")
	client.AssertDatabaseHas("folio_lines", db.Values{"charge_item_id": item.ID, "source_type": "stay_add_on", "amount": "50.00"})
	form := groupTestUnit(f, f.UnitB.ID, 2)
	form["guest_name"] = "Second Arrival"
	form["declined_auto_add_ons"] = []int64{item.ID}
	client.PostJSON(base, form).AssertRedirectContains("/folio")
	client.AssertDatabaseCount("stay_add_ons", 1)
}

func TestStayAddOnsPricePerGuestByAge(t *testing.T) {
	client := tests.New(t)
	f := fixtures.CreateStayFixture(client)
	client = client.ActingAs(&f.User)
	if err := core.SeedPropertyAgeGroups(client.Context(), f.Prop.ID); err != nil {
		t.Fatal(err)
	}
	groups, err := core.PropertyAgeGroups(client.Context(), f.Prop.ID)
	if err != nil {
		t.Fatal(err)
	}
	item := addOnTestItem(t, client, f, "BREAKFAST", "30.00", models.ChargingPerGuest, false)
	settings := fmt.Sprintf("/p/%s/settings/charge-items/%d/add-ons", f.Prop.Code, item.ID)
	client.PutJSON(settings, map[string]any{"prices": []map[string]any{
		{"age_group_id": groups[0].ID, "pricing": "free"},
		{"age_group_id": groups[1].ID, "pricing": "percent", "value": "50.00"},
	}}).AssertRedirect(settings)
	base := "/p/" + f.Prop.Code + "/stays"
	form := groupTestUnit(f, f.UnitA.ID, 1)
	form["guest_name"], form["adults"], form["child_ages"] = "Family", 2, []int{6, 2}
	form["add_ons"] = []map[string]any{{"charge_item_id": item.ID}}
	client.PostJSON(base, form).AssertRedirectContains("/folio")
	client.AssertDatabaseHas("stay_add_ons", db.Values{"charge_item_id": item.ID, "age_group_id": nil, "quantity": 2, "unit_amount": "30.00"})
	client.AssertDatabaseHas("stay_add_ons", db.Values{"charge_item_id": item.ID, "age_group_id": groups[1].ID, "quantity": 1, "unit_amount": "15.00"})
	client.AssertDatabaseMissing("stay_add_ons", db.Values{"charge_item_id": item.ID, "age_group_id": groups[0].ID})
}

func addOnTestItem(t *testing.T, client *laraveltest.Client, f fixtures.StayFixture, code, amount string, unit models.ChargingUnit, auto bool) models.ChargeItem {
	t.Helper()
	base := "/p/" + f.Prop.Code + "/settings"
	client.PostJSON(base+"/charge-items", map[string]any{
		"name": code, "code": code, "default_amount": amount, "charging_unit": unit, "auto_add": auto, "active": true,
	}).AssertRedirect(base + "/catalogues")
	item, err := model.Query[models.ChargeItem]().WhereEq("property_id", f.Prop.ID).WhereEq("name", code).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(client.Context(), `insert into tax_transaction_codes (tax_id, transaction_code_id)
		select id, ? from taxes where property_id = ?`, item.TransactionCodeID, f.Prop.ID); err != nil {
		t.Fatal(err)
	}
	return item
}
