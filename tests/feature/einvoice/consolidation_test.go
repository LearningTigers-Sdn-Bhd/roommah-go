package einvoice_test

import (
	"errors"
	"fmt"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/numeric"

	"app/actions/einvoice"
	"app/database/factories"
	"app/jobs"
	"app/models"
	"app/tests/fixtures"
)

func TestMonthlySummaryKeepsExactTaxesAndExcludesHighValueSales(t *testing.T) {
	f := invoiceSetup(t)
	fx := fixtures.CreateStayFixture(f.Client)
	fx.Prop = f.Property
	month := date.Date{Year: 2026, Month: 11, Day: 1}
	when := time.Date(2026, 11, 15, 2, 0, 0, 0, time.UTC)
	if _, err := db.Exec(f.Client.Context(), "update e_invoice_settings set enabled_at = ? where property_id = ?", when.Add(-time.Hour), f.Property.ID); err != nil {
		t.Fatal(err)
	}
	_, f.Folio = closedSale(t, f.Client, fx, numeric.FromInt(350), when)
	taxLine(t, f, "SST", models.TaxRatePercent, "8.00", "28.00")
	taxLine(t, f, "TTX", models.TaxRateFlat, "10.00", "10.00")
	f.Client.Create(factories.FolioLine.For("folio", f.Folio), func(l *models.FolioLine) {
		l.Amount, l.UnitAmount = numeric.FromInt(50), numeric.FromInt(50)
	})
	closedSale(t, f.Client, fx, numeric.FromInt(10001), when)
	result, err := einvoice.Monthly(f.Client.Context(), &f.Property, &f.Owner, month)
	if err != nil || result.AboveLimit != 1 || len(result.Documents) != 1 {
		t.Fatalf("monthly result = %+v, %v", result, err)
	}
	row := result.Documents[0]
	if row.BuyerName != "General Public" || !row.Total.Equal(numeric.FromInt(438)) {
		t.Fatalf("unexpected monthly document: %+v", row)
	}
	members, err := einvoice.ConsolidatedFolios(f.Client.Context(), row)
	if err != nil || len(members) != 1 || members[0].ID != f.Folio.ID || members[0].Amount != "400.00" || members[0].Tax != "38.00" {
		t.Fatalf("monthly members = %+v, %v", members, err)
	}
	result, err = einvoice.Monthly(f.Client.Context(), &f.Property, &f.Owner, month)
	if err != nil || len(result.Documents) != 0 || result.AboveLimit != 1 {
		t.Fatalf("replayed monthly result = %+v, %v", result, err)
	}
	f.HTTP.AssertNothingSent()
}

func TestLostSubmissionResponseIsReconciledWithoutReposting(t *testing.T) {
	f := invoiceSetup(t)
	row, err := einvoice.PrepareFolio(f.Client.Context(), &f.Property, &f.Owner, f.Stay.ID, "lost-response")
	if err != nil {
		t.Fatal(err)
	}
	f.HTTP.Respond(sandbox+"/api/v1.0/documentsubmissions", httpclienttest.JSON(map[string]string{}).WithStatus(503))
	f.HTTP.Respond(sandbox+"/api/v1.0/documents/search*", httpclienttest.JSON(map[string]any{
		"result": []any{map[string]any{"internalId": row.Number, "status": "Valid", "uuid": "RECOVERED", "longId": "VERIFY", "dateTimeValidated": today}},
	}))
	job := jobs.ProcessEInvoice{PropertyID: f.Property.ID, ID: row.ID}
	if err := job.Handle(f.Client.Context()); err == nil || errors.Is(err, einvoice.ErrOperationPending) {
		t.Fatalf("submit should surface the transient provider error, got %v", err)
	}
	f.Client.Attempt(job).AssertSucceeded()
	f.Client.Attempt(job).AssertSucceeded()
	f.HTTP.AssertSentCount(3)
	row, err = einvoice.Find(f.Client.Context(), f.Property.ID, row.ID)
	if err != nil || row.Status != models.EInvoiceValid || row.UUID == nil || *row.UUID != "RECOVERED" {
		t.Fatalf("reconciled row = %+v, %v", row, err)
	}
}

func TestSettingsKeepCredentialsPrivateAndDocumentsPropertyScoped(t *testing.T) {
	f := invoiceSetup(t)
	base := "/p/" + f.Property.Code
	f.Client.ActingAs(&f.Owner).Get(base+"/settings/e-invoicing").AssertOK().
		AssertInertia("EInvoices/Settings").AssertProp("hasCredentials", true)
	encrypted, err := db.SelectOne[string](f.Client.Context(),
		"select secret_encrypted from e_invoice_settings where property_id = ?", f.Property.ID)
	if err != nil || encrypted == "test-secret" || encrypted == "" {
		t.Fatal("expected encrypted client secret")
	}
	other := f.Client.Create(factories.Property)
	otherOwner := f.Client.Create(factories.OwnerOf(other))
	f.Client.ActingAs(&otherOwner).Get("/p/" + other.Code + "/settings/e-invoicing").AssertNotFound()
	row, err := einvoice.PrepareFolio(f.Client.Context(), &f.Property, &f.Owner, f.Stay.ID, "property-bound")
	if err != nil {
		t.Fatal(err)
	}
	f.Client.ActingAs(&otherOwner).Get(fmt.Sprintf("%s/finance/e-invoices/%d", base, row.ID)).AssertNotFound()
	f.HTTP.AssertNothingSent()
}
