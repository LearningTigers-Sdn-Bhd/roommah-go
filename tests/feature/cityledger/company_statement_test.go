package cityledger_test

import (
	"fmt"
	"slices"
	"testing"

	"go.laravel.com/date"
	"go.laravel.com/numeric"

	"app/actions/reports"
	"app/database/factories"
	"app/models"
	"app/tests/fixtures"
)

func TestCompanyStatementAndExports(t *testing.T) {
	f := setupAr(t, "")
	f.prop.BusinessDate = reportDay(t, "2026-10-31")
	f.exec(t, "update properties set business_date = ? where id = ?", f.prop.BusinessDate, f.prop.ID)
	f.exec(t, "update companies set billing_address_line1 = ? where id = ?", "Suite 10", f.company.ID)
	seedStatementDocuments(t, f)
	payment := f.line(t, f.folio, "-50.00", func(l *models.FolioLine) { l.Kind = models.TransactionPayment })
	mustArCreate(t, f.client, &models.Payment{PropertyID: f.prop.ID, FolioID: f.folio.ID, FolioLineID: payment.ID,
		Method: models.PaymentCard, Purpose: models.PurposeAdvance, Amount: numeric.MustParse("50.00"),
		ReceivedOn: f.prop.BusinessDate, ReceiptNumber: new("BOOK-RCP"), ReceivedAt: date.Now(f.client.Context())})

	path := fmt.Sprintf("/p/%s/finance/city-ledger/companies/%d/statement", f.prop.Code, f.company.ID)
	ops := fixtures.CreateStaffWithRole(t, f.client, f.prop, models.RoleOperations)
	client := f.client.ActingAs(&ops)
	client.Get(path).AssertInertia("Finance/CityLedger/Companies/Statement").
		AssertProp("statement.from", "2026-10-01").AssertProp("statement.to", "2026-10-31").
		AssertProp("statement.openingBalance", "800.00").AssertProp("statement.closingBalance", "900.00").
		AssertProp("statement.sections.0.rows.0.2", "F-1").AssertProp("statement.sections.0.rows.0.5", "1300.00").
		AssertProp("statement.sections.0.rows.1.2", "CN-1").AssertProp("statement.sections.0.rows.1.5", "1200.00").
		AssertProp("statement.sections.0.rows.2.2", "R-1").AssertProp("statement.sections.0.rows.2.5", "900.00").
		AssertPropMissing("statement.sections.0.rows.3").
		AssertProp("statement.sections.1.rows.0.1", f.group.Reference).
		AssertProp("statement.sections.1.rows.0.4", "BOOK-RCP").AssertProp("statement.sections.1.rows.0.5", "50.00")
	client.Get(path+"?from=2026-09-01&to=2026-11-30").AssertInertia("Finance/CityLedger/Companies/Statement").
		AssertProp("statement.to", "2026-10-31").AssertProp("statement.openingBalance", "1000.00")
	checkPdf(t, client.Get(path+".pdf"), []string{"Statement of account", "Suite 10", "Acme Sdn Bhd", "800.00", "900.00", "BOOK-RCP"}, []string{"777.00", "888.00"})

	cleaner := fixtures.CreateStaffWithRole(t, f.client, f.prop, models.RoleCleaning)
	foreign := f.client.Create(factories.Company)
	foreignPath := fmt.Sprintf("/p/%s/finance/city-ledger/companies/%d/statement", f.prop.Code, foreign.ID)
	for _, suffix := range []string{"", ".pdf"} {
		f.client.ActingAs(&cleaner).Get(path + suffix).AssertForbidden()
		client.Get(foreignPath + suffix).AssertNotFound()
	}
}

func TestCompanyStatementEmptyRangeAndCredit(t *testing.T) {
	f := setupAr(t, "")
	day := reportDay(t, "2026-10-01")
	end := reportDay(t, "2026-10-31")
	ctx := f.client.Context()
	earlier := f.arInvoice(t, "250.00", "2026-09-30", func(a *models.ArInvoice) { a.IssuedOn = reportDay(t, "2026-08-31") })
	statement, err := reports.BuildCompanyStatement(ctx, &f.prop, f.company, day, end)
	if err != nil {
		t.Fatal(err)
	}
	assertAmount(t, "opening with no lines", statement.OpeningBalance, "250.00")
	assertAmount(t, "closing with no lines", statement.ClosingBalance, "250.00")
	if len(statement.Sections[0].Rows) != 0 || statement.Sections[2].Rows[0][3] != "250.00" {
		t.Fatalf("unexpected empty-range statement: %+v", statement.Sections)
	}
	f.exec(t, "update ar_invoices set status = ? where id = ?", models.ArInvoiceVoid, earlier.ID)
	invoice := f.arInvoice(t, "400.00", "2026-10-20", func(a *models.ArInvoice) {
		a.Status, a.IssuedOn = models.ArInvoiceSettled, day
	})
	method := f.paymentMethod(t, models.MethodBankTransfer, true, false)
	payment := reportPayment(t, f, method.ID, "500.00", "2026-10-05")
	reportAllocation(f, payment.ID, invoice.ID, "400.00")
	statement, err = reports.BuildCompanyStatement(ctx, &f.prop, f.company, day, end)
	if err != nil {
		t.Fatal(err)
	}
	assertAmount(t, "credit balance", statement.ClosingBalance, "-100.00")
	row := statement.Sections[2].Rows[0]
	if !slices.Equal(row[1:], []string{"0.00", "0.00", "0.00", "0.00", "0.00", "-100.00", "-100.00"}) {
		t.Fatalf("statement aging with credit: %v", row)
	}
}

func seedStatementDocuments(t *testing.T, f arFixture) {
	t.Helper()
	method := f.paymentMethod(t, models.MethodBankTransfer, true, false)
	f.arInvoice(t, "1000.00", "2026-09-30", func(a *models.ArInvoice) { a.IssuedOn = reportDay(t, "2026-08-31") })
	reportPayment(t, f, method.ID, "200.00", "2026-09-15")
	invoice := f.arInvoice(t, "500.00", "2026-10-30", func(a *models.ArInvoice) {
		a.IssuedOn, a.Number = reportDay(t, "2026-10-02"), "F-1"
	})
	reportCredit(t, f, invoice, "CN-1", "2026-10-10", "-100.00")
	receipt := reportPayment(t, f, method.ID, "300.00", "2026-10-10", func(p *models.ArPayment) {
		p.ReceiptNumber, p.Reference = new("R-1"), new("TRF-1")
	})
	reportAllocation(f, receipt.ID, invoice.ID, "150.00")
	reportPayment(t, f, method.ID, "777.00", "2026-10-12", voidReportPayment(f))
	f.arInvoice(t, "888.00", "2026-10-30", func(a *models.ArInvoice) { a.Status = models.ArInvoiceVoid })
	f.arInvoice(t, "50.00", "2026-12-30", func(a *models.ArInvoice) { a.IssuedOn = reportDay(t, "2026-11-05") })
}
