package ledger_test

import (
	"fmt"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/actions/access"
	"app/database/factories"
	"app/models"
	"app/tests"
	"app/tests/fixtures"
)

// TestTaxesApplyOnlyToLinkedCodes covers the tax-link fix: a flat tourism tax charged on nights
// must not land on a cleaning fee, and staff decide which taxes each charge item carries.
func TestTaxesApplyOnlyToLinkedCodes(t *testing.T) {
	client := tests.New(t)
	f := fixtures.CreateStayFixture(client)
	client = client.ActingAs(&f.User)
	ctx := client.Context()
	if _, err := db.Exec(ctx, "update taxes set enabled = false where property_id = ?", f.Prop.ID); err != nil {
		t.Fatal(err)
	}
	if err := access.SeedCatalogues(ctx, &f.Prop); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(ctx, "update taxes set enabled = true, foreign_guests_only = false where property_id = ? and code in ('SST', 'TTX')", f.Prop.ID); err != nil {
		t.Fatal(err)
	}
	sst, err := model.Query[models.Tax]().WhereEq("property_id", f.Prop.ID).WhereEq("code", "SST").First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	cleaning, err := model.Query[models.ChargeItem]().WhereEq("property_id", f.Prop.ID).WhereEq("name", "Cleaning fee").First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	stay := fixtures.CreateBookedStay(t, f, f.Prop.BusinessDate, f.Prop.BusinessDate.AddDays(2), client)
	base := fmt.Sprintf("/p/%s/stays/%d", f.Prop.Code, stay.ID)
	settings := "/p/" + f.Prop.Code + "/settings"

	client.PostJSON(base+"/night-charges", map[string]string{"date": f.Prop.BusinessDate.String()}).AssertRedirect(base + "/folio")
	client.AssertDatabaseHas("folio_lines", db.Values{"kind": "tax", "amount": "24.00"})
	client.AssertDatabaseHas("folio_lines", db.Values{"kind": "tax", "amount": "10.00"})

	clean := map[string]any{"charge_item_id": cleaning.ID, "quantity": 1, "unit_amount": "50.00", "idempotency_key": "clean-1"}
	client.PostJSON(base+"/charges", clean).AssertRedirect(base + "/folio")
	assertChildTaxes(t, client, "clean-1", 0)

	client.PutJSON(fmt.Sprintf("%s/charge-items/%d/taxes", settings, cleaning.ID), map[string]any{"tax_ids": []int64{sst.ID}}).
		AssertRedirect(settings + "/catalogues")
	clean["idempotency_key"] = "clean-2"
	client.PostJSON(base+"/charges", clean).AssertRedirect(base + "/folio")
	assertChildTaxes(t, client, "clean-2", 1)
	client.AssertDatabaseHas("folio_lines", db.Values{"kind": "tax", "amount": "4.00"})

	other := client.Create(factories.Tax.For("property", client.Create(factories.Property)))
	client.PutJSON(settings+"/unit-revenue-taxes", map[string]any{"tax_ids": []int64{other.ID}}).AssertInvalid("tax_ids")
	client.PutJSON(settings+"/unit-revenue-taxes", map[string]any{"tax_ids": []int64{sst.ID}}).AssertRedirect(settings + "/catalogues")
	taxes, err := access.UnitRevenueTaxIDs(ctx, f.Prop.ID)
	if err != nil || len(taxes) != 1 || taxes[0] != sst.ID {
		t.Fatalf("unit revenue taxes = %v (%v), want only SST", taxes, err)
	}
	ttx, err := model.Query[models.Tax]().WhereEq("property_id", f.Prop.ID).WhereEq("code", "TTX").First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseMissing("tax_transaction_codes", db.Values{"tax_id": ttx.ID})
}

func assertChildTaxes(t *testing.T, client *laraveltest.Client, key string, want int) {
	t.Helper()
	got, err := db.SelectOne[int](client.Context(), `select count(*) from folio_lines c join folio_lines p on p.id = c.parent_line_id
		where p.idempotency_key = ? and c.kind = 'tax'`, key)
	if err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Fatalf("%s has %d tax lines, want %d", key, got, want)
	}
}
