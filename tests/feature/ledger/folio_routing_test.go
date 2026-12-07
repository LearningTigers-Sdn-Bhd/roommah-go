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

func TestGroupBillingRoutesChargesAndKeepsPostedLines(t *testing.T) {
	client, f, group, master, stay, url := routingFixture(t)
	item := addOnTestItem(t, client, f, "DIVING", "50.00", models.ChargingPerItem, false)
	before := "/p/" + f.Prop.Code + "/stays/" + fmt.Sprint(stay.ID)
	client.PostJSON(before+"/night-charges", map[string]string{"date": f.Prop.BusinessDate.String()}).AssertRedirect(before + "/folio")
	extra := map[string]any{"charge_item_id": item.ID, "quantity": 1, "unit_amount": "50.00", "idempotency_key": "diving-before"}
	client.PostJSON(before+"/charges", extra).AssertRedirect(before + "/folio")
	unit, err := model.Query[models.Folio]().WhereEq("property_id", f.Prop.ID).WhereEq("stay_id", stay.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseHas("folio_lines", db.Values{"folio_id": master.ID, "source_type": "stay_night", "amount": "100.00"})
	client.AssertDatabaseHas("folio_lines", db.Values{"folio_id": master.ID, "kind": "tax", "amount": "10.00"})
	client.AssertDatabaseHas("folio_lines", db.Values{"folio_id": unit.ID, "charge_item_id": item.ID, "amount": "50.00"})
	client.AssertDatabaseHas("folio_lines", db.Values{"folio_id": unit.ID, "kind": "tax", "amount": "5.00"})
	client.PutJSON(url, map[string]string{"billing_mode": "master_pays_all"}).AssertRedirect(url)
	client.PostJSON(before+"/charges", extra).AssertRedirect(before + "/folio")
	client.PostJSON(before+"/night-charges", map[string]string{"date": f.Prop.BusinessDate.String()}).AssertRedirect(before + "/folio")
	client.AssertDatabaseHas("folio_lines", db.Values{"folio_id": unit.ID, "idempotency_key": "diving-before"})
	extra["idempotency_key"] = "diving-after"
	client.PostJSON(before+"/charges", extra).AssertRedirect(before + "/folio")
	client.AssertDatabaseHas("folio_lines", db.Values{"folio_id": master.ID, "idempotency_key": "diving-after", "amount": "50.00"})
	client.AssertDatabaseHas("folio_routing_rules", db.Values{"stay_group_id": group.ID, "target_folio_id": master.ID, "category": nil})
	client.Get(url+"/folios").AssertInertia("Stays/Groups/Folios").AssertProp("folios.0.balance", "165.00")
}

func TestMasterPaymentBlocksBillingModeChange(t *testing.T) {
	client, f, group, master, _, url := routingFixture(t)
	payments := fmt.Sprintf("%s/folios/%d/payments", url, master.ID)
	form := map[string]any{"purpose": "advance", "amount": "100.00", "idempotency_key": "master-advance"}
	client.PostJSON(payments, form).AssertRedirect(url + "/folios")
	client.PostJSON(payments, form).AssertRedirect(url + "/folios")
	client.PutJSON(url, map[string]string{"billing_mode": "each_pays", "name": "Renamed"}).AssertInvalid("billing_mode")
	client.AssertDatabaseHas("stay_groups", db.Values{"id": group.ID, "billing_mode": "master_pays", "name": nil})
	client.PutJSON(url, map[string]string{"billing_mode": "master_pays", "name": "Tour"}).AssertRedirect(url)
	payment, err := model.Query[models.Payment]().WhereEq("property_id", f.Prop.ID).WhereEq("folio_id", master.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.PostJSON(fmt.Sprintf("%s/%d/refunds", payments, payment.ID), map[string]string{"amount": "100.00", "idempotency_key": "master-refund"}).
		AssertRedirect(url + "/folios")
	client.PutJSON(url, map[string]string{"billing_mode": "each_pays", "name": "Tour"}).AssertRedirect(url)
	client.AssertDatabaseMissing("folio_routing_rules", db.Values{"stay_group_id": group.ID, "source": "billing_mode"})
}

func routingFixture(t *testing.T) (*laraveltest.Client, fixtures.StayFixture, models.StayGroup, models.Folio, models.Stay, string) {
	t.Helper()
	client, f, guest, base := groupBookingFixture(t)
	f.Plan.NightlyRate = numeric.MustParse("100.00")
	if err := model.Save(client.Context(), &f.Plan); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(client.Context(), "update taxes set rate = 10 where property_id = ?", f.Prop.ID); err != nil {
		t.Fatal(err)
	}
	client.PostJSON(base, map[string]any{"booker_id": guest.ID, "billing_mode": "master_pays",
		"units": []any{groupTestUnit(f, f.UnitA.ID, 2), groupTestUnit(f, f.UnitB.ID, 2)}}).AssertRedirectContains(base + "/")
	group := findTestStayGroup(t, client, f.Prop.ID)
	master, err := model.Query[models.Folio]().WhereEq("property_id", f.Prop.ID).WhereEq("master_stay_group_id", group.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	stay, err := model.Query[models.Stay]().WhereEq("property_id", f.Prop.ID).WhereEq("stay_group_id", group.ID).WhereEq("unit_id", f.UnitA.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	return client, f, group, master, stay, fmt.Sprintf("%s/%d", base, group.ID)
}

func TestManualRoutingRulesRejectForeignDuplicateAndBillingRules(t *testing.T) {
	client, f, group, master, stay, url := routingFixture(t)
	rules := url + "/routing-rules"
	cleaning := map[string]any{"stay_id": stay.ID, "category": "cleaning", "target_folio_id": master.ID}
	client.PostJSON(rules, cleaning).AssertRedirect(url + "/folios")
	client.PostJSON(rules, cleaning).AssertInvalid("folio")
	client.PostJSON(rules, map[string]any{"category": "tax", "target_folio_id": master.ID}).AssertInvalid("folio")

	other := client.Create(factories.Guest.For("property", f.Prop))
	unitC := client.Create(factories.Unit.For("property", f.Prop).For("unit_type", f.UnitType))
	base := "/p/" + f.Prop.Code + "/stay-groups"
	client.PostJSON(base, map[string]any{"booker_id": other.ID, "billing_mode": "each_pays",
		"units": []any{groupTestUnit(f, unitC.ID, 1)}}).AssertRedirectContains(base + "/")
	otherStay, err := model.Query[models.Stay]().WhereEq("property_id", f.Prop.ID).WhereEq("unit_id", unitC.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.PostJSON(rules, map[string]any{"stay_id": otherStay.ID, "target_folio_id": master.ID}).AssertInvalid("folio")
	if otherStay.StayGroupID == nil {
		t.Fatal("expected the second stay to belong to a group")
	}
	if err := ledger.CreateThirdPartyFolio(client.Context(), &f.Prop, &f.User, *otherStay.StayGroupID, &other.ID, nil); err != nil {
		t.Fatal(err)
	}
	otherFolio, err := model.Query[models.Folio]().WhereEq("property_id", f.Prop.ID).WhereEq("third_party_stay_group_id", *otherStay.StayGroupID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.PostJSON(rules, map[string]any{"category": "fee", "target_folio_id": otherFolio.ID}).AssertInvalid("folio")

	billing, err := model.Query[models.FolioRoutingRule]().WhereEq("stay_group_id", group.ID).WhereEq("source", models.RoutingByBillingMode).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.Delete(fmt.Sprintf("%s/%d", rules, billing.ID)).AssertInvalid("folio")
	client.AssertDatabaseHas("folio_routing_rules", db.Values{"id": billing.ID})
	client.AssertDatabaseCount("folio_routing_rules", 2)
}
