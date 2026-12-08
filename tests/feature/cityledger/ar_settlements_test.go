package cityledger_test

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions/ledger"
	"app/database/factories"
	"app/models"
)

func TestSettleToCityLedgerFlow(t *testing.T) {
	f := setupAr(t, "100.00")
	ctx := f.client.Context()
	f.exec(t, "update companies set credit_limit = 500 where id = ?", f.company.ID)
	warningInvoice := f.client.Create(factories.ArInvoice, func(a *models.ArInvoice) {
		a.PropertyID, a.CompanyID, a.CreatedBy = f.prop.ID, f.company.ID, f.actor.ID
	})
	groupURL := fmt.Sprintf("/p/%s/stay-groups/%d/folios", f.prop.Code, f.group.ID)
	f.client.ActingAs(&f.actor).Get(groupURL).AssertInertia("Stays/Groups/Folios").AssertProp(
		fmt.Sprintf("cityLedgerFolios.%d.warning", f.folio.ID),
		"Acme Sdn Bhd is over its credit limit by MYR 100.00. The invoice is still issued.")
	voidAr(t, f, warningInvoice.ID)
	f.exec(t, "update companies set credit_limit = 10 where id = ?", f.company.ID)
	f.client.Create(factories.ArInvoice, func(a *models.ArInvoice) {
		a.PropertyID, a.CompanyID, a.CreatedBy = f.prop.ID, f.company.ID, f.actor.ID
		a.Amount = numeric.MustParse("600.00")
	})
	resp := f.client.ActingAs(&f.actor).PostJSON(f.folioURL(f.folio.ID)+"/city-ledger", nil)
	invoice, err := model.Query[models.ArInvoice]().WhereEq("property_id", f.prop.ID).WhereEq("folio_id", f.folio.ID).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	resp.AssertRedirect(f.invoiceURL(invoice.ID))
	if invoice.IssuedOn != f.prop.BusinessDate || *invoice.DueOn != f.prop.BusinessDate.AddDays(30) || invoice.Amount.String() != "100.00" {
		t.Fatalf("unexpected amount or dates: %+v", invoice)
	}
	f.client.AssertDatabaseHas("folios", db.Values{"id": f.folio.ID, "status": "closed", "invoice_number": invoice.Number})
	f.client.AssertDatabaseHas("folio_lines", db.Values{
		"folio_id": f.folio.ID, "kind": "payment", "amount": "-100.00", "source_type": "city_ledger", "source_id": invoice.ID,
		"idempotency_key": fmt.Sprintf("city-ledger:%d:1", f.folio.ID),
	})
	f.client.AssertDatabaseMissing("payments", db.Values{"folio_id": f.folio.ID})
	f.client.AssertDatabaseHas("activity_logs", db.Values{"event": "ar_invoice.created", "subject_id": f.company.ID})
	f.client.AssertDatabaseMissing("activity_logs", db.Values{"event": "credit.overridden", "subject_id": f.company.ID})
	f.client.ActingAs(&f.actor).PostJSON(f.folioURL(f.folio.ID)+"/city-ledger", nil).AssertInvalid("folio")
	assertJournalCityLedger(t, f, "-100.00")
}

func TestThirdPartyCityLedgerWhileInHouseAndNullTerms(t *testing.T) {
	f := setupAr(t, "100.00")
	f.stay(t, models.StayCheckedIn)
	folio := f.thirdParty(t)
	f.line(t, folio, "40.00", nil)
	f.exec(t, "update companies set payment_terms_days = null where id = ?", f.company.ID)
	invoice := f.invoice(t, folio)
	if *invoice.DueOn != invoice.IssuedOn || invoice.Amount.String() != "40.00" {
		t.Fatalf("unexpected third-party invoice: %+v", invoice)
	}
	assertJournalCityLedger(t, f, "-40.00")
}

func TestSettleToCityLedgerRefusalsAndReopen(t *testing.T) {
	type refusal struct {
		name   string
		change func(*testing.T, arFixture)
		want   error
	}
	tests := []refusal{
		{"closed folio", func(t *testing.T, f arFixture) {
			f.exec(t, "update folios set status = 'closed' where id = ?", f.folio.ID)
		}, ledger.ErrFolioNotOpen},
		{"no company", func(t *testing.T, f arFixture) {
			f.exec(t, "update folios set payer_company_id = null where id = ?", f.folio.ID)
		}, ledger.ErrNoCompanyPayer},
		{"suspended company", func(t *testing.T, f arFixture) {
			f.exec(t, "update companies set status = 'suspended' where id = ?", f.company.ID)
		}, ledger.ErrDirectBillNotAllowed},
		{"direct billing off", func(t *testing.T, f arFixture) {
			f.exec(t, "update companies set direct_bill_enabled = false where id = ?", f.company.ID)
		}, ledger.ErrDirectBillNotAllowed},
		{"zero balance", func(t *testing.T, f arFixture) { f.line(t, f.folio, "-100.00", nil) }, ledger.ErrNothingToSettle},
		{"no business date", func(t *testing.T, f arFixture) {}, ledger.ErrNoArBusinessDate},
		{"auditing", func(t *testing.T, f arFixture) {
			f.exec(t, "update business_dates set status = 'auditing' where property_id = ?", f.prop.ID)
		}, ledger.ErrBusinessDateAuditing},
		{"closed date", func(t *testing.T, f arFixture) {
			f.exec(t, "update business_dates set status = 'closed', closed_at = now() where property_id = ?", f.prop.ID)
		}, ledger.ErrBusinessDateClosed},
		{"in house", func(t *testing.T, f arFixture) { f.stay(t, models.StayCheckedIn) }, ledger.ErrUnitsInHouse},
		{"scheduled night", addArScheduledNight, ledger.ErrFolioReceivesScheduledCharges},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) { checkSettleRefusal(t, test.change, test.want) })
	}
}

func checkSettleRefusal(t *testing.T, change func(*testing.T, arFixture), want error) {
	t.Helper()
	f := setupAr(t, "100.00")
	change(t, f)
	if want == ledger.ErrNoArBusinessDate {
		f.prop.BusinessDate = f.prop.BusinessDate.AddDays(1)
	}
	_, err := ledger.SettleToCityLedger(f.client.Context(), &f.prop, &f.actor, f.folio.ID)
	if !errors.Is(err, want) || (want == ledger.ErrUnitsInHouse && !strings.Contains(err.Error(), "Unit 103 is still in-house")) {
		t.Fatalf("got %v, want %v", err, want)
	}
	f.client.AssertDatabaseMissing("ar_invoices", db.Values{"property_id": f.prop.ID})
	f.client.AssertDatabaseMissing("folio_lines", db.Values{"folio_id": f.folio.ID, "source_type": "city_ledger"})
	f.client.AssertDatabaseMissing("activity_logs", db.Values{"property_id": f.prop.ID, "event": "ar_invoice.created"})
	f.client.AssertDatabaseMissing("activity_logs", db.Values{"property_id": f.prop.ID, "event": "folio.closed"})
}

func addArScheduledNight(t *testing.T, f arFixture) {
	stay := f.stay(t, models.StayConfirmed)
	night := models.StayNight{StayID: stay.ID, Date: stay.ArrivalDate, RatePlanID: stay.RatePlanID,
		BaseAmount: numeric.MustParse("100.00"), Amount: numeric.MustParse("100.00")}
	mustArCreate(t, f.client, &night)
	mustArCreate(t, f.client, &models.FolioRoutingRule{StayGroupID: f.group.ID, TargetFolioID: f.folio.ID, Source: models.RoutingManual})
}

func assertJournalCityLedger(t *testing.T, f arFixture, want string) {
	t.Helper()
	postings, err := ledger.AccountingPostings(f.client.Context(), f.prop.ID, f.prop.BusinessDate)
	if err != nil {
		t.Fatal(err)
	}
	for _, posting := range postings {
		if posting.Code == "DIRECT_BILL" || posting.Code == "direct_bill_payment" {
			if posting.Amount.Round(2).String() != want {
				t.Fatalf("wrong clearing amount: got %s, want %s", posting.Amount, want)
			}
			return
		}
	}
	if want != "0.00" {
		t.Fatalf("missing clearing posting: %+v", postings)
	}
}
