package ledger_test

import (
	"fmt"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions/ledger"
	"app/models"
	"app/tests"
	"app/tests/fixtures"
)

func TestStayTaxWaiverReversesPostedNightTaxAndSkipsFutureNights(t *testing.T) {
	client := tests.New(t)
	f := fixtures.CreateStayFixture(client)
	client = client.ActingAs(&f.User)
	ctx := client.Context()
	if _, err := db.Exec(ctx, "update taxes set can_be_waived = true where property_id = ?", f.Prop.ID); err != nil {
		t.Fatal(err)
	}
	tax, err := model.Query[models.Tax]().WhereEq("property_id", f.Prop.ID).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	stay := fixtures.CreateBookedStay(t, f, f.Prop.BusinessDate, f.Prop.BusinessDate.AddDays(2), client)
	base := fmt.Sprintf("/p/%s/stays/%d", f.Prop.Code, stay.ID)
	client.PostJSON(base+"/night-charges", map[string]string{"date": f.Prop.BusinessDate.String()}).AssertRedirect(base + "/folio")
	night, err := model.Query[models.FolioLine]().WhereEq("kind", "tax").WhereEq("tax_id", tax.ID).First(ctx)
	if err != nil {
		t.Fatal(err)
	}

	waiver := map[string]any{"tax_ids": []int64{tax.ID}, "reason": "paid_elsewhere", "reference": "AG-1"}
	client.PostJSON(base+"/tax-waivers", waiver).AssertInvalid("paid_to")
	waiver["paid_to"] = "Borneo Tours"
	client.PostJSON(base+"/tax-waivers", waiver).AssertRedirect(base + "/folio")
	client.AssertDatabaseHas("folio_lines", db.Values{"reversal_of_id": night.ID, "amount": "-24.00"})
	client.AssertDatabaseHas("stay_tax_waivers", db.Values{"stay_id": stay.ID, "tax_id": tax.ID, "paid_to": "Borneo Tours"})
	client.PostJSON(base+"/tax-waivers", waiver).AssertInvalid("tax_ids")
	if taxes, err := ledger.TaxesForStay(ctx, &f.Prop, stay); err != nil || len(taxes) != 0 {
		t.Fatalf("night taxes after waiver = %d (%v), want none", len(taxes), err)
	}

	client.Delete(fmt.Sprintf("%s/tax-waivers/%d", base, tax.ID)).AssertRedirect(base + "/folio")
	client.Delete(fmt.Sprintf("%s/tax-waivers/%d", base, tax.ID)).AssertInvalid("tax_ids")
	if taxes, err := ledger.TaxesForStay(ctx, &f.Prop, stay); err != nil || len(taxes) != 1 {
		t.Fatalf("night taxes after removal = %d (%v), want 1", len(taxes), err)
	}
	client.AssertDatabaseHas("folio_lines", db.Values{"reversal_of_id": night.ID})
}

func TestTaxThatCannotBeWaivedIsRefused(t *testing.T) {
	client := tests.New(t)
	f := fixtures.CreateStayFixture(client)
	client = client.ActingAs(&f.User)
	tax, err := model.Query[models.Tax]().WhereEq("property_id", f.Prop.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	stay := fixtures.CreateBookedStay(t, f, f.Prop.BusinessDate, f.Prop.BusinessDate.AddDays(1), client)
	client.PostJSON(fmt.Sprintf("/p/%s/stays/%d/tax-waivers", f.Prop.Code, stay.ID),
		map[string]any{"tax_ids": []int64{tax.ID}, "reason": "guest_receipt", "reference": "RC-9"}).AssertInvalid("tax_ids")
	client.AssertDatabaseMissing("stay_tax_waivers", db.Values{"stay_id": stay.ID})
}

func TestGroupTaxWaiverCoversEveryChosenStay(t *testing.T) {
	client, f, group, _, _, url := routingFixture(t)
	ctx := client.Context()
	if _, err := db.Exec(ctx, "update taxes set can_be_waived = true where property_id = ?", f.Prop.ID); err != nil {
		t.Fatal(err)
	}
	tax, err := model.Query[models.Tax]().WhereEq("property_id", f.Prop.ID).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	stays, err := model.Query[models.Stay]().WhereEq("property_id", f.Prop.ID).WhereEq("stay_group_id", group.ID).OrderBy("id").Get(ctx)
	if err != nil {
		t.Fatal(err)
	}
	waivers := url + "/tax-waivers"
	form := map[string]any{"stay_ids": []int64{stays[0].ID, stays[1].ID}, "tax_ids": []int64{tax.ID}, "reason": "guest_receipt", "reference": "RC-1"}
	client.PostJSON(waivers, form).AssertRedirect(url + "/folios")
	client.AssertDatabaseCount("stay_tax_waivers", 2)
	client.PostJSON(waivers, form).AssertInvalid("tax_ids")
}

func TestLineTaxRemoveAndAddBack(t *testing.T) {
	s := newDiscountSetup(t)
	s.charge(t, "100.00", "extra")
	ctx := s.client.Context()
	charge, err := model.Query[models.FolioLine]().WhereEq("idempotency_key", "extra").First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	taxLine, err := model.Query[models.FolioLine]().WhereEq("parent_line_id", charge.ID).WhereEq("kind", "tax").First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	taxes := fmt.Sprintf("%s/folio-lines/%d/taxes", s.base, charge.ID)
	s.client.Delete(fmt.Sprintf("%s/%d", taxes, taxLine.ID)).AssertRedirect(s.base + "/folio")
	s.client.AssertDatabaseHas("folio_lines", db.Values{"reversal_of_id": taxLine.ID, "amount": "-8.00"})
	s.client.Delete(fmt.Sprintf("%s/%d", taxes, taxLine.ID)).AssertInvalid("tax_ids")

	add := map[string]any{"tax_ids": []int64{*taxLine.TaxID}, "key": "form-1"}
	s.client.PostJSON(taxes, add).AssertRedirect(s.base + "/folio")
	s.client.PostJSON(taxes, add).AssertRedirect(s.base + "/folio")
	s.client.AssertDatabaseHas("folio_lines", db.Values{"idempotency_key": fmt.Sprintf("tax-add:form-1:%d", *taxLine.TaxID), "amount": "8.00"})
	add["key"] = "form-2"
	s.client.PostJSON(taxes, add).AssertInvalid("tax_ids")
	if got := s.balance(t); got != "108.00" {
		t.Fatalf("balance = %s, want 108.00", got)
	}
}
