package einvoice_test

import (
	"errors"
	"fmt"
	"net/url"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/feature"
	"go.laravel.com/numeric"
	"go.laravel.com/queuetest"

	"app/actions/einvoice"
	"app/actions/ledger"
	"app/database/factories"
	"app/features"
	"app/models"
)

func TestEventFolioEInvoiceIsIssuedToThePayer(t *testing.T) {
	f := invoiceSetup(t)
	ctx := f.Client.Context()
	if err := feature.For(&f.Property).Activate(ctx, features.Facilities); err != nil {
		t.Fatal(err)
	}
	queuetest.New(f.Client)
	event, folio := closedEvent(t, f, ledger.EventInput{PayerGuestID: &f.Stay.GuestID}, today)
	page := fmt.Sprintf("/p/%s/events/%d", f.Property.Code, event.ID)
	f.Client.ActingAs(&f.Owner).Post(page+"/e-invoices", url.Values{"idempotency_key": {"event-1"}})
	row, err := einvoice.ByFolio(ctx, f.Property.ID, folio.ID)
	if err != nil || row.ID == 0 || !row.Total.Equal(numeric.FromInt(350)) {
		t.Fatalf("event invoice = %+v, %v", row, err)
	}
	if _, err := ledger.ReopenEventFolio(ctx, &f.Property, &f.Owner, event.ID); !errors.Is(err, ledger.ErrFolioHasEInvoice) {
		t.Fatalf("reopen an invoiced event: %v", err)
	}
	f.Client.ActingAs(&f.Owner).Get(page).AssertInertia("Events/Show").AssertProp("folio.canReopen", false)
}

func TestEventEInvoiceNeedsTheCompanyTaxDetails(t *testing.T) {
	f := invoiceSetup(t)
	ctx := f.Client.Context()
	company := f.Client.Create(factories.Company.For("property", f.Property), func(c *models.Company) {
		c.Name, c.TIN, c.BRN = "Borneo Trails Sdn Bhd", nil, new("202601999999")
		c.BillingAddressLine1, c.BillingCity, c.BillingStateCode, c.BillingCountryCode = new("3 Test Street"), new("Kuching"), new("SWK"), new("MY")
	})
	event, _ := closedEvent(t, f, ledger.EventInput{PayerCompanyID: &company.ID}, today)
	if _, err := einvoice.PrepareEventFolio(ctx, &f.Property, &f.Owner, event.ID, "company-1"); !errors.Is(err, einvoice.ErrCompanyBuyer) {
		t.Fatalf("company without a TIN: %v", err)
	}
	if _, err := db.Exec(ctx, "update companies set tin = 'C99999999900' where id = ?", company.ID); err != nil {
		t.Fatal(err)
	}
	row, err := einvoice.PrepareEventFolio(ctx, &f.Property, &f.Owner, event.ID, "company-1")
	if err != nil || row.BuyerName != "Borneo Trails Sdn Bhd" {
		t.Fatalf("company invoice = %+v, %v", row, err)
	}
}

func TestMonthlySummaryIncludesEventFolios(t *testing.T) {
	f := invoiceSetup(t)
	ctx := f.Client.Context()
	when := time.Date(2026, 11, 15, 2, 0, 0, 0, time.UTC)
	if _, err := db.Exec(ctx, "update e_invoice_settings set enabled_at = ? where property_id = ?", when.Add(-time.Hour), f.Property.ID); err != nil {
		t.Fatal(err)
	}
	event, folio := closedEvent(t, f, ledger.EventInput{PayerGuestID: &f.Stay.GuestID}, when)
	result, err := einvoice.Monthly(ctx, &f.Property, &f.Owner, date.Date{Year: 2026, Month: 11, Day: 1})
	if err != nil || len(result.Documents) != 1 {
		t.Fatalf("monthly = %+v, %v", result, err)
	}
	members, err := einvoice.ConsolidatedFolios(ctx, result.Documents[0])
	if err != nil || len(members) != 1 || members[0].ID != folio.ID || members[0].StayID != nil || *members[0].EventID != event.ID {
		t.Fatalf("members = %+v, %v", members, err)
	}
}

func closedEvent(t *testing.T, f invoiceFixture, input ledger.EventInput, when time.Time) (models.Event, models.Folio) {
	t.Helper()
	ctx := f.Client.Context()
	input.Name, input.Status = "Wedding dinner", models.EventConfirmed
	input.StartsOn, input.EndsOn = f.Property.BusinessDate, f.Property.BusinessDate
	event, err := ledger.CreateEvent(ctx, &f.Property, &f.Owner, input)
	if err != nil {
		t.Fatal(err)
	}
	folio, err := ledger.EventFolio(ctx, f.Property.ID, event.ID)
	if err != nil {
		t.Fatal(err)
	}
	f.Client.Create(factories.FolioLine.For("folio", folio), func(l *models.FolioLine) {
		l.Amount, l.UnitAmount = numeric.FromInt(350), numeric.FromInt(350)
	})
	if _, err := db.Exec(ctx, "update folios set status = 'closed', closed_at = ? where id = ?", when, folio.ID); err != nil {
		t.Fatal(err)
	}
	return event, folio
}
