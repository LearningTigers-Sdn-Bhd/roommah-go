package ledger_test

import (
	"fmt"
	"testing"

	"go.laravel.com/db"

	"app/models"
	"app/tests"
	"app/tests/fixtures"
)

func TestOpeningBalanceIsReplacedByReversal(t *testing.T) {
	client := tests.New(t)
	f := fixtures.CreateStayFixture(client)
	client = client.ActingAs(&f.User)
	stay := fixtures.CreateBookedStay(t, f, f.Prop.BusinessDate, f.Prop.BusinessDate.AddDays(1), client)
	base := fmt.Sprintf("/p/%s/stays/%d", f.Prop.Code, stay.ID)
	opening := base + "/opening-balance"

	client.PutJSON(opening, map[string]string{"amount": "150.005"}).AssertInvalid("amount")
	client.PutJSON(opening, map[string]string{"amount": "150.00", "legacy_number": "OLD-7"}).AssertRedirect(base + "/folio")
	client.PutJSON(opening, map[string]string{"amount": "150", "legacy_number": "OLD-7"}).AssertRedirect(base + "/folio")
	client.AssertDatabaseCount("folio_lines", 1)
	client.AssertDatabaseHas("folio_lines", db.Values{"kind": "charge", "amount": "150.00", "description": "Opening balance · old folio OLD-7"})
	client.AssertDatabaseHas("folios", db.Values{"stay_id": stay.ID, "legacy_number": "OLD-7"})

	client.PutJSON(opening, map[string]string{"amount": "-20.00", "legacy_number": "OLD-7"}).AssertRedirect(base + "/folio")
	client.AssertDatabaseHas("folio_lines", db.Values{"amount": "-150.00", "description": "Reversal: Opening balance · old folio OLD-7"})
	client.AssertDatabaseHas("folio_lines", db.Values{"kind": "adjustment", "amount": "-20.00"})

	client.PutJSON(opening, map[string]string{"amount": "0"}).AssertRedirect(base + "/folio")
	folio, err := db.SelectOne[models.Folio](client.Context(), "select * from folios where stay_id = ?", stay.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got := folioBalance(t, client, folio.ID); got != "0.00" {
		t.Fatalf("balance = %s, want 0.00", got)
	}
	if folio.LegacyNumber != nil {
		t.Fatalf("legacy number = %q, want none", *folio.LegacyNumber)
	}
}

func TestOpeningBalanceClosesSixtyDaysAfterGoLive(t *testing.T) {
	client := tests.New(t)
	f := fixtures.CreateStayFixture(client)
	client = client.ActingAs(&f.User)
	if _, err := db.Exec(client.Context(), "insert into business_dates(property_id, date, status) values (?, ?, 'closed')",
		f.Prop.ID, f.Prop.BusinessDate.AddDays(-61)); err != nil {
		t.Fatal(err)
	}
	stay := fixtures.CreateBookedStay(t, f, f.Prop.BusinessDate, f.Prop.BusinessDate.AddDays(1), client)
	client.PutJSON(fmt.Sprintf("/p/%s/stays/%d/opening-balance", f.Prop.Code, stay.ID),
		map[string]string{"amount": "80.00"}).AssertInvalid("amount")
	client.AssertDatabaseCount("folio_lines", 0)
}
