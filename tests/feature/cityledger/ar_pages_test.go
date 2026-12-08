package cityledger_test

import (
	"fmt"
	"os/exec"
	"strings"
	"testing"

	"go.laravel.com/date"
	"go.laravel.com/numeric"
	"go.laravel.com/webtest"

	"app/actions/core"
	"app/database/factories"
	"app/models"
	"app/tests/fixtures"
)

func TestArInvoicePagesAndPdf(t *testing.T) {
	f := setupAr(t, "")
	stay := f.stay(t, models.StayCheckedOut)
	seedPdfCharges(t, f, stay, true)
	invoice := f.invoice(t, f.folio)
	base := fmt.Sprintf("/p/%s/finance/city-ledger/invoices", f.prop.Code)
	url := f.invoiceURL(invoice.ID)
	if invoice.Amount.String() != "68.00" {
		t.Fatalf("wrong amount due: %s", invoice.Amount)
	}
	ops := fixtures.CreateStaffWithRole(t, f.client, f.prop, models.RoleOperations)
	f.client.ActingAs(&ops).Get(base+"?search=Acme&type=invoice&status=open").AssertInertia("Finance/CityLedger/Invoices/Index").
		AssertProp("invoices.0.id", invoice.ID).AssertProp("invoices.0.balance", "68.00")
	f.client.ActingAs(&ops).Get(url).AssertInertia("Finance/CityLedger/Invoices/Show").
		AssertProp("canCredit", false).AssertProp("canVoid", false).AssertProp("canDownload", true).
		AssertProp("lines.0.unit", "103").AssertProp("lines.0.guest", "Tan Wei Ming").
		AssertProp("lines.4.amount", "-30.00").AssertPropMissing("lines.6")
	f.client.ActingAs(&ops).PostJSON(url+"/credit-notes", map[string]string{"amount": "20.00", "reason": "Wrong rate"}).AssertForbidden()
	f.client.ActingAs(&ops).PostJSON(url+"/void", nil).AssertForbidden()
	f.client.ActingAs(&ops).PostJSON(f.folioURL(f.folio.ID)+"/void-invoice", nil).AssertForbidden()
	checkPdf(t, f.client.ActingAs(&ops).Get(url+"/pdf"), []string{
		"Acme Sdn Bhd", "Tan Wei Ming", "RES-AR", "Laundry", "Tax summary", "Paid at the property", "R-1004", "(50.00)",
		"118.00", "Amount due", "68.00", "sixty-eight", "Payment details", "Maybank", "Use the invoice number",
	}, []string{"Wrong charge", "City ledger", "RHB Bank", "Malaysia\n"})
	note := creditAr(t, f, invoice.ID, "20.00")
	checkPdf(t, f.client.ActingAs(&ops).Get(f.invoiceURL(note.ID)+"/pdf"), []string{"Credit note", invoice.Number, "Wrong rate", "-20.00"}, []string{"Paid at the property"})
	voidAr(t, f, note.ID)
	voidAr(t, f, invoice.ID)
	checkPdf(t, f.client.ActingAs(&ops).Get(url+"/pdf"), []string{"VOID", invoice.Number, "68.00"}, nil)
}

func TestArInvoiceViewPermissionsAndUnpaidPdf(t *testing.T) {
	f := setupAr(t, "")
	stay := f.stay(t, models.StayCheckedOut)
	seedPdfCharges(t, f, stay, false)
	invoice := f.invoice(t, f.folio)
	if invoice.Amount.String() != "118.00" {
		t.Fatalf("wrong amount due without payments: %s", invoice.Amount)
	}
	url := f.invoiceURL(invoice.ID)
	f.client.Get(url).AssertRedirect("/login")
	cleaner := fixtures.CreateStaffWithRole(t, f.client, f.prop, models.RoleCleaning)
	f.client.ActingAs(&cleaner).Get(url).AssertForbidden()
	f.client.ActingAs(&cleaner).Get(url + "/pdf").AssertForbidden()
	f.client.ActingAs(&cleaner).PostJSON(f.folioURL(f.folio.ID)+"/city-ledger", nil).AssertForbidden()
	other := f.client.Create(factories.Property, func(p *models.Property) { p.Status = models.PropertyLive })
	owner := fixtures.CreateStaffWithRole(t, f.client, other, models.RoleOwner)
	foreignURL := strings.Replace(url, "/p/"+f.prop.Code, "/p/"+other.Code, 1)
	f.client.ActingAs(&owner).Get(foreignURL).AssertNotFound()
	f.client.ActingAs(&owner).Get(foreignURL + "/pdf").AssertNotFound()
	f.client.ActingAs(&owner).PostJSON(foreignURL+"/void", nil).AssertNotFound()
	f.client.ActingAs(&owner).PostJSON(foreignURL+"/credit-notes", nil).AssertNotFound()
	f.client.ActingAs(&owner).PostJSON(fmt.Sprintf("/p/%s/folios/%d/city-ledger", other.Code, f.folio.ID), nil).AssertNotFound()
	checkPdf(t, f.client.ActingAs(&f.actor).Get(url+"/pdf"), []string{"Amount due", "118.00"}, []string{"Paid at the property"})
	migrated := f.client.Create(factories.ArInvoice, func(a *models.ArInvoice) {
		a.PropertyID, a.CompanyID, a.CreatedBy, a.Migrated = f.prop.ID, f.company.ID, f.actor.ID, true
	})
	f.client.ActingAs(&f.actor).Get(f.invoiceURL(migrated.ID) + "/pdf").AssertNotFound()
}

func seedPdfCharges(t *testing.T, f arFixture, stay models.Stay, paid bool) {
	t.Helper()
	ctx := f.client.Context()
	line := func(amount, description string, kind models.TransactionKind, reversal *int64) models.FolioLine {
		return f.line(t, f.folio, amount, func(l *models.FolioLine) {
			l.Kind, l.Description, l.SourceType, l.SourceID, l.ReversalOfID = kind, description, new("stay"), &stay.ID, reversal
		})
	}
	line("100.00", "Room", models.TransactionCharge, nil)
	line("8.00", "Service tax 8%", models.TransactionTax, nil)
	line("10.00", "Laundry", models.TransactionCharge, nil)
	wrong := line("30.00", "Wrong charge", models.TransactionCharge, nil)
	line("-30.00", "Wrong charge", models.TransactionCharge, &wrong.ID)
	if paid {
		payment := line("-50.00", "Card", models.TransactionPayment, nil)
		mustArCreate(t, f.client, &models.Payment{PropertyID: f.prop.ID, FolioID: f.folio.ID, FolioLineID: payment.ID,
			Method: models.PaymentCard, Purpose: models.PurposeAdvance, Amount: numeric.MustParse("50.00"),
			ReceivedOn: f.prop.BusinessDate, ReceiptNumber: new("R-1004"), ReceivedAt: date.Now(ctx)})
	}
	if err := core.SeedPropertyPrintSettings(ctx, f.prop.ID); err != nil {
		t.Fatal(err)
	}
	f.exec(t, "update property_print_settings set payment_notes = 'Use the invoice number' where property_id = ?", f.prop.ID)
	f.exec(t, "update companies set billing_country_code = 'MY' where property_id = ? and id = ?", f.prop.ID, f.company.ID)
	mustArCreate(t, f.client, &models.PropertyBankAccount{PropertyID: f.prop.ID, BankName: "Maybank", AccountName: "Seaview Hospitality", AccountNumber: "5123 4567 8901", Active: true, Position: 1})
	mustArCreate(t, f.client, &models.PropertyBankAccount{PropertyID: f.prop.ID, BankName: "RHB Bank", AccountName: "Seaview Hospitality", AccountNumber: "5123 4567 8902", Active: false, Position: 2})
}

func checkPdf(t *testing.T, response *webtest.Response, contains, excludes []string) {
	t.Helper()
	response.AssertOK().AssertHeaderContains("Content-Type", "application/pdf")
	if !strings.HasPrefix(response.Body, "%PDF-") {
		t.Fatal("response body is not a PDF")
	}
	extract, err := exec.LookPath("pdftotext")
	if err != nil {
		return
	}
	cmd := exec.Command(extract, "-layout", "-", "-")
	cmd.Stdin = strings.NewReader(response.Body)
	text, err := cmd.Output()
	if err != nil {
		t.Fatal(err)
	}
	for _, item := range contains {
		if !strings.Contains(string(text), item) {
			t.Errorf("PDF is missing %q:\n%s", item, text)
		}
	}
	for _, item := range excludes {
		if strings.Contains(string(text), item) {
			t.Errorf("PDF unexpectedly contains %q:\n%s", item, text)
		}
	}
}
