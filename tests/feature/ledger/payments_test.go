package ledger_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/tests"
	"app/tests/fixtures"
)

func TestDepositCreatesFolioReceiptAndNegativeBalance(t *testing.T) {
	client := tests.New(t)
	fx := fixtures.CreateStayFixture(client)
	stay := fixtures.CreateBookedStay(t, fx, date.Date{Year: 2026, Month: 10, Day: 12}, date.Date{Year: 2026, Month: 10, Day: 14}, client)
	payURL := fmt.Sprintf("/p/%s/stays/%d/payments", fx.Prop.Code, stay.ID)

	client.ActingAs(&fx.User).Post(payURL, url.Values{
		"purpose":         {"advance"},
		"amount":          {"100.00"},
		"reference":       {"  slip 12  "},
		"notes":           {"  Cash at arrival  "},
		"idempotency_key": {"dep-uuid-1"},
	}).AssertRedirect(fmt.Sprintf("/p/%s/stays/%d/folio", fx.Prop.Code, stay.ID))

	folio, err := model.Query[models.Folio]().WhereEq("stay_id", stay.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	assertBalance(t, client.Context(), folio.ID, "-100.00")

	client.AssertDatabaseHas("payments", db.Values{
		"folio_id":    folio.ID,
		"method":      "cash",
		"purpose":     "advance",
		"amount":      "100.00",
		"reference":   "slip 12",
		"notes":       "Cash at arrival",
		"received_on": "2026-10-12",
	})
	client.AssertDatabaseHas("folio_lines", db.Values{
		"folio_id":        folio.ID,
		"kind":            "payment",
		"amount":          "-100.00",
		"idempotency_key": "payment:dep-uuid-1",
	})

	// Duplicate idempotency key replays without creating a second payment.
	client.ActingAs(&fx.User).Post(payURL, url.Values{
		"purpose":         {"advance"},
		"amount":          {"100.00"},
		"idempotency_key": {"dep-uuid-1"},
	}).AssertRedirect(fmt.Sprintf("/p/%s/stays/%d/folio", fx.Prop.Code, stay.ID))

	client.AssertDatabaseCount("payments", 1)
	assertBalance(t, client.Context(), folio.ID, "-100.00")
}

func TestPaymentReceivedInFutureIsRefusedAndPaymentLineCannotReverse(t *testing.T) {
	client := tests.New(t)
	fx := fixtures.CreateStayFixture(client)
	stay := fixtures.CreateBookedStay(t, fx, date.Date{Year: 2026, Month: 10, Day: 12}, date.Date{Year: 2026, Month: 10, Day: 14}, client)
	payURL := fmt.Sprintf("/p/%s/stays/%d/payments", fx.Prop.Code, stay.ID)

	// Future received_on is refused and writes nothing.
	client.ActingAs(&fx.User).From("/p/"+fx.Prop.Code+"/stays").Post(payURL, url.Values{
		"purpose":         {"settlement"},
		"amount":          {"50.00"},
		"received_on":     {"2026-10-15"},
		"idempotency_key": {"future-1"},
	}).AssertInvalid("received_on")
	client.AssertDatabaseCount("payments", 0)
	client.AssertDatabaseCount("folios", 0)

	// Earlier received_on is accepted while posting_date stays business_date.
	client.ActingAs(&fx.User).Post(payURL, url.Values{
		"purpose":         {"advance"},
		"amount":          {"50.00"},
		"received_on":     {"2026-10-05"},
		"idempotency_key": {"early-1"},
	}).AssertRedirect(fmt.Sprintf("/p/%s/stays/%d/folio", fx.Prop.Code, stay.ID))

	payment, err := model.Query[models.Payment]().WhereEq("property_id", fx.Prop.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if payment.ReceivedOn.String() != "2026-10-05" {
		t.Fatalf("received_on = %s, want 2026-10-05", payment.ReceivedOn)
	}

	// Payment lines cannot be reversed via line reversal.
	client.ActingAs(&fx.User).From("/p/"+fx.Prop.Code+"/stays").
		Post(fmt.Sprintf("/p/%s/stays/%d/folio-lines/%d/reversals", fx.Prop.Code, stay.ID, payment.FolioLineID), nil).
		AssertInvalid("line")
}

func TestFolioClosureRequiresZeroBalanceAndClosedFolioRefusesPostings(t *testing.T) {
	client := tests.New(t)
	fx := fixtures.CreateStayFixture(client)
	stay := fixtures.CreateBookedStay(t, fx, date.Date{Year: 2026, Month: 10, Day: 12}, date.Date{Year: 2026, Month: 10, Day: 13}, client)
	folioURL := fmt.Sprintf("/p/%s/stays/%d/folio", fx.Prop.Code, stay.ID)
	closeURL := fmt.Sprintf("/p/%s/stays/%d/folio-closures", fx.Prop.Code, stay.ID)

	client.ActingAs(&fx.User).Post(fmt.Sprintf("/p/%s/stays/%d/night-charges", fx.Prop.Code, stay.ID), nil).AssertRedirect(folioURL)

	// Cannot close with 324.00 balance.
	client.ActingAs(&fx.User).From(folioURL).Post(closeURL, nil).AssertInvalid("folio")

	// Settle 324.00 in cash, then close.
	client.ActingAs(&fx.User).Post(fmt.Sprintf("/p/%s/stays/%d/payments", fx.Prop.Code, stay.ID), url.Values{
		"purpose":         {"settlement"},
		"amount":          {"324.00"},
		"idempotency_key": {"settle-1"},
	}).AssertRedirect(folioURL)

	client.ActingAs(&fx.User).Post(closeURL, nil).AssertRedirect(folioURL)
	client.AssertDatabaseHas("folios", db.Values{"stay_id": stay.ID, "status": "closed"})
	client.AssertDatabaseHas("activity_logs", db.Values{"event": "folio.closed", "causer_id": fx.User.ID})

	// Closed folio refuses another payment.
	client.ActingAs(&fx.User).From(folioURL).Post(fmt.Sprintf("/p/%s/stays/%d/payments", fx.Prop.Code, stay.ID), url.Values{
		"purpose":         {"settlement"},
		"amount":          {"10.00"},
		"idempotency_key": {"after-close-1"},
	}).AssertInvalid("payment")

	// Reopen returns status to open.
	client.ActingAs(&fx.User).Delete(closeURL).AssertRedirect(folioURL)
	client.AssertDatabaseHas("folios", db.Values{"stay_id": stay.ID, "status": "open"})
	client.AssertDatabaseHas("activity_logs", db.Values{"event": "folio.reopened", "causer_id": fx.User.ID})
}
