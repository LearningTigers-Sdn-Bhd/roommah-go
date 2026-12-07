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
