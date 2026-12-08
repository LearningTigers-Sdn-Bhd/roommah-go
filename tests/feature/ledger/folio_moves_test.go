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

// moveFixture posts one night (100.00 + 10.00 tax) on the master folio and opens a third-party folio.
func moveFixture(t *testing.T) (*laraveltest.Client, fixtures.StayFixture, models.Folio, models.Folio, models.FolioLine, string) {
	t.Helper()
	client, f, group, master, stay, url := routingFixture(t)
	stayURL := fmt.Sprintf("/p/%s/stays/%d", f.Prop.Code, stay.ID)
	client.PostJSON(stayURL+"/night-charges", map[string]string{"date": f.Prop.BusinessDate.String()}).AssertRedirect(stayURL + "/folio")
	payer := client.Create(factories.Guest.For("property", f.Prop))
	if err := ledger.CreateThirdPartyFolio(client.Context(), &f.Prop, &f.User, group.ID, &payer.ID, nil); err != nil {
		t.Fatal(err)
	}
	third, err := model.Query[models.Folio]().WhereEq("property_id", f.Prop.ID).WhereEq("third_party_stay_group_id", group.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	night, err := model.Query[models.FolioLine]().WhereEq("folio_id", master.ID).WhereEq("source_type", "stay_night").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	return client, f, master, third, night, url
}

func folioBalance(t *testing.T, client *laraveltest.Client, folioID int64) string {
	t.Helper()
	total, err := db.SelectOne[numeric.Decimal](client.Context(), "select coalesce(sum(amount), 0) from folio_lines where folio_id = ?", folioID)
	if err != nil {
		t.Fatal(err)
	}
	return total.Round(2).String()
}

func TestMoveChargeCarriesItsTaxAndReversesTheSource(t *testing.T) {
	client, _, master, third, night, url := moveFixture(t)
	moves := url + "/folio-moves"
	client.PostJSON(moves, map[string]any{"target_folio_id": third.ID, "line_ids": []int64{night.ID}}).AssertRedirect(url + "/folios")

	client.AssertDatabaseHas("folio_lines", db.Values{"folio_id": master.ID, "reversal_of_id": night.ID, "amount": "-100.00"})
	client.AssertDatabaseHas("folio_lines", db.Values{"folio_id": third.ID, "source_type": "stay_night", "amount": "100.00"})
	client.AssertDatabaseHas("folio_lines", db.Values{"folio_id": third.ID, "kind": "tax", "amount": "10.00"})
	if got := folioBalance(t, client, master.ID); got != "0.00" {
		t.Fatalf("master balance = %s, want 0.00", got)
	}
	if got := folioBalance(t, client, third.ID); got != "110.00" {
		t.Fatalf("third-party balance = %s, want 110.00", got)
	}

	client.PostJSON(moves, map[string]any{"target_folio_id": third.ID, "line_ids": []int64{night.ID}}).AssertInvalid("folio")
	client.PostJSON(moves, map[string]any{"target_folio_id": master.ID, "line_ids": []int64{}}).AssertInvalid("folio")
	tax, err := model.Query[models.FolioLine]().WhereEq("folio_id", third.ID).WhereEq("kind", "tax").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.PostJSON(moves, map[string]any{"target_folio_id": master.ID, "line_ids": []int64{tax.ID}}).AssertInvalid("folio")
}

func TestMoveRefusesLinesOutsideTheGroup(t *testing.T) {
	client, f, _, third, _, url := moveFixture(t)
	other := fixtures.CreateBookedStay(t, f, f.Prop.BusinessDate.AddDays(5), f.Prop.BusinessDate.AddDays(6), client)
	s := discountSetup{client: client, f: f, stay: other, base: fmt.Sprintf("/p/%s/stays/%d", f.Prop.Code, other.ID)}
	s.charge(t, "20.00", "outside")
	line, err := model.Query[models.FolioLine]().WhereEq("idempotency_key", "outside").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.PostJSON(url+"/folio-moves", map[string]any{"target_folio_id": third.ID, "line_ids": []int64{line.ID}}).AssertNotFound()
	client.AssertDatabaseMissing("folio_lines", db.Values{"reversal_of_id": line.ID})
}

func TestSplitChargeTaxesEachPart(t *testing.T) {
	client, _, master, third, night, url := moveFixture(t)
	splits := fmt.Sprintf("%s/folio-lines/%d/splits", url, night.ID)
	wrong := map[string]any{"key": "split-1", "parts": []map[string]any{{"folio_id": master.ID, "amount": "60.00"}, {"folio_id": third.ID, "amount": "30.00"}}}
	client.PostJSON(splits, wrong).AssertInvalid("folio")
	client.AssertDatabaseMissing("folio_lines", db.Values{"reversal_of_id": night.ID})

	form := map[string]any{"key": "split-1", "parts": []map[string]any{{"folio_id": master.ID, "amount": "60.00"}, {"folio_id": third.ID, "amount": "40.00"}}}
	client.PostJSON(splits, form).AssertRedirect(url + "/folios")
	client.PostJSON(splits, form).AssertRedirect(url + "/folios")
	client.AssertDatabaseHas("folio_lines", db.Values{"idempotency_key": "split:split-1:0", "folio_id": master.ID, "amount": "60.00"})
	client.AssertDatabaseHas("folio_lines", db.Values{"idempotency_key": "split:split-1:1", "folio_id": third.ID, "amount": "40.00"})
	client.AssertDatabaseHas("folio_lines", db.Values{"folio_id": third.ID, "kind": "tax", "amount": "4.00"})
	if got := folioBalance(t, client, master.ID); got != "66.00" {
		t.Fatalf("master balance = %s, want 66.00", got)
	}
	if got := folioBalance(t, client, third.ID); got != "44.00" {
		t.Fatalf("third-party balance = %s, want 44.00", got)
	}
}

func TestMoveScheduleRoomAndAllChoicesRouteFutureCharges(t *testing.T) {
	client, f, group, master, stay, url := routingFixture(t)
	payer := client.Create(factories.Guest.For("property", f.Prop))
	if err := ledger.CreateThirdPartyFolio(client.Context(), &f.Prop, &f.User, group.ID, &payer.ID, nil); err != nil {
		t.Fatal(err)
	}
	third, err := model.Query[models.Folio]().WhereEq("property_id", f.Prop.ID).WhereEq("third_party_stay_group_id", group.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	moves := url + "/folio-moves"

	// Scope "room" creates a single manual (stay_id, unit) rule and leaves the billing_mode rule untouched.
	client.PostJSON(moves, map[string]any{
		"target_folio_id": third.ID,
		"schedules":       []map[string]any{{"stay_id": stay.ID, "scope": "room"}},
	}).AssertRedirect(url + "/folios")
	client.AssertDatabaseHas("folio_routing_rules", db.Values{
		"stay_group_id": group.ID, "stay_id": stay.ID, "category": "unit", "target_folio_id": third.ID, "source": "manual",
	})
	client.AssertDatabaseHas("folio_routing_rules", db.Values{
		"stay_group_id": group.ID, "stay_id": nil, "category": "unit", "target_folio_id": master.ID, "source": "billing_mode",
	})
	client.AssertDatabaseMissing("activity_logs", db.Values{"property_id": f.Prop.ID, "event": "routing_rule.created"})

	// Scope "all" replaces the manual room rule target and adds the (stay_id, nil) rule so it beats billing_mode.
	client.PostJSON(moves, map[string]any{
		"target_folio_id": master.ID,
		"schedules":       []map[string]any{{"stay_id": stay.ID, "scope": "all"}},
	}).AssertRedirect(url + "/folios")
	client.AssertDatabaseHas("folio_routing_rules", db.Values{
		"stay_group_id": group.ID, "stay_id": stay.ID, "category": "unit", "target_folio_id": master.ID, "source": "manual",
	})
	client.AssertDatabaseHas("folio_routing_rules", db.Values{
		"stay_group_id": group.ID, "stay_id": stay.ID, "category": nil, "target_folio_id": master.ID, "source": "manual",
	})
	// Repeating the same target is idempotent.
	client.PostJSON(moves, map[string]any{
		"target_folio_id": master.ID,
		"schedules":       []map[string]any{{"stay_id": stay.ID, "scope": "all"}},
	}).AssertRedirect(url + "/folios")

	// Future room night and non-room add-on both land on master.
	stayURL := fmt.Sprintf("/p/%s/stays/%d", f.Prop.Code, stay.ID)
	client.PostJSON(stayURL+"/night-charges", map[string]string{"date": f.Prop.BusinessDate.String()}).AssertRedirect(stayURL + "/folio")
	item := addOnTestItem(t, client, f, "TOUR", "25.00", models.ChargingPerItem, false)
	client.PostJSON(stayURL+"/charges", map[string]any{
		"charge_item_id": item.ID, "quantity": 1, "unit_amount": "25.00", "idempotency_key": "tour-1",
	}).AssertRedirect(stayURL + "/folio")
	client.AssertDatabaseHas("folio_lines", db.Values{"folio_id": master.ID, "source_type": "stay_night", "amount": "100.00"})
	client.AssertDatabaseHas("folio_lines", db.Values{"folio_id": master.ID, "idempotency_key": "tour-1", "amount": "25.00"})
}

func TestMoveScheduleRejectsIdleOrForeignStayAndRollsBackLines(t *testing.T) {
	client, f, master, third, night, url := moveFixture(t)
	moves := url + "/folio-moves"

	// Other group's stay is 404 and nothing moves.
	outside := fixtures.CreateBookedStay(t, f, f.Prop.BusinessDate.AddDays(5), f.Prop.BusinessDate.AddDays(7), client)
	client.PostJSON(moves, map[string]any{
		"target_folio_id": third.ID,
		"line_ids":        []int64{night.ID},
		"schedules":       []map[string]any{{"stay_id": outside.ID, "scope": "room"}},
	}).AssertNotFound()
	client.AssertDatabaseMissing("folio_lines", db.Values{"reversal_of_id": night.ID})

	// Checked-out stay with only tonight unposted (already posted here) has nothing scheduled -> refused and rolls back.
	stay, err := model.Query[models.Stay]().WhereEq("property_id", f.Prop.ID).WhereNotNull("stay_group_id").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(client.Context(), "update stays set status = 'checked_out' where id = ?", stay.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(client.Context(), "delete from stay_nights where stay_id = ? and date > ?", stay.ID, f.Prop.BusinessDate); err != nil {
		t.Fatal(err)
	}
	client.PostJSON(moves, map[string]any{
		"target_folio_id": third.ID,
		"line_ids":        []int64{night.ID},
		"schedules":       []map[string]any{{"stay_id": stay.ID, "scope": "room"}},
	}).AssertInvalid("folio")
	client.AssertDatabaseMissing("folio_lines", db.Values{"reversal_of_id": night.ID})
	client.AssertDatabaseMissing("folio_routing_rules", db.Values{"stay_id": stay.ID})

	// Moving a checked-out unit folio's last charge to third-party closes the unit folio when it hits 0.00.
	unitFolio, err := ledger.FindOrCreateFolio(client.Context(), &f.Prop, &stay)
	if err != nil {
		t.Fatal(err)
	}
	item := addOnTestItem(t, client, f, "MINI", "30.00", models.ChargingPerItem, false)
	stayURL := fmt.Sprintf("/p/%s/stays/%d", f.Prop.Code, stay.ID)
	client.PostJSON(stayURL+"/charges", map[string]any{
		"charge_item_id": item.ID, "quantity": 1, "unit_amount": "30.00", "idempotency_key": "mini-1",
	}).AssertRedirect(stayURL + "/folio")
	miniLine, err := model.Query[models.FolioLine]().WhereEq("idempotency_key", "mini-1").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.PostJSON(moves, map[string]any{
		"target_folio_id": third.ID,
		"line_ids":        []int64{miniLine.ID},
	}).AssertRedirect(url + "/folios")
	client.AssertDatabaseHas("folios", db.Values{"id": unitFolio.ID, "status": "closed"})
	client.AssertDatabaseHas("folios", db.Values{"id": master.ID, "status": "open"})
}
