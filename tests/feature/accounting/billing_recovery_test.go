package accounting_test

import (
	"fmt"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"

	"app/actions/accounting"
	"app/jobs"
	"app/models"
)

func TestCompanyBillingMappingFailuresAndExclusions(t *testing.T) {
	f := billingSetup(t, false)
	f.invoice(t, "INV-OLD", func(i *models.ArInvoice) { i.IssuedOn = i.IssuedOn.AddDays(-1) })
	f.invoice(t, "INV-MIGRATED", func(i *models.ArInvoice) { i.Migrated = true })
	live := f.invoice(t, "INV-LIVE")
	payment := f.payment(t, "NORMAL")
	f.allocate(t, payment.ID, live.ID, "100.00")
	old := payment
	old.ID, old.ReceiptNumber, old.Reference, old.IdempotencyKey = 0, nil, new("OLD-1"), "old-system-credit"
	ctx := f.client.Context()
	oldID, err := db.SelectOne[int64](ctx, `
		insert into ar_payments (property_id, company_id, payment_method_id, amount, received_on, reference, idempotency_key, received_by)
		values (?, ?, ?, ?, ?, ?, ?, ?) returning id
	`, old.PropertyID, old.CompanyID, old.PaymentMethodID, old.Amount, old.ReceivedOn, old.Reference, old.IdempotencyKey, old.ReceivedBy)
	mustBilling(t, err)
	f.allocate(t, oldID, live.ID, "100.00")

	f.sync(t, 0, 1)
	f.http.AssertNothingSent()
	assertBillingError(t, f, "ar_invoice_id", live.ID, "DIRECT_BILL")
	f.mapCode(t, "DIRECT_BILL", "300-100")
	f.http.Respond(stagingURL+"/sales/invoices", billingAccepted(181))
	f.sync(t, 1, 1)
	f.client.AssertDatabaseHas("accounting_documents", db.Values{"ar_invoice_id": live.ID, "status": "pushed", "attempts": 2, "error": nil})
	assertBillingError(t, f, "ar_payment_id", payment.ID, "BANK_TRANSFER")
	f.mapCode(t, "BANK_TRANSFER", "100-200")
	f.http.Respond(stagingURL+"/sales/payments", billingAccepted(381))
	f.sync(t, 1, 0)
	f.client.AssertDatabaseCount("accounting_documents", 2)
	f.client.AssertDatabaseMissing("accounting_documents", db.Values{"ar_payment_id": oldID})
}

func assertBillingError(t *testing.T, f billingFixture, key string, id int64, contains string) {
	t.Helper()
	predicate := "ar_invoice_id = ?"
	if key == "ar_payment_id" {
		predicate = "ar_payment_id = ?"
	}
	row, err := db.SelectOne[models.AccountingDocument](f.client.Context(),
		"select * from accounting_documents where property_id = ? and "+predicate, f.p.ID, id)
	mustBilling(t, err)
	if row.Status != models.AccountingDocumentFailed || row.Error == nil || !strings.Contains(*row.Error, contains) {
		t.Fatalf("wanted a failure containing %q, got %+v", contains, row)
	}
}

func TestCompanyBillingRefusalDoesNotStopOtherDocuments(t *testing.T) {
	f := billingSetup(t, true)
	first := f.invoice(t, "INV-FIRST")
	second := f.invoice(t, "INV-SECOND")
	f.http.Respond(stagingURL+"/sales/invoices", httpclienttest.NewSequence(httpclienttest.Status(400), billingAccepted(182), billingAccepted(181)))
	f.sync(t, 1, 1)
	assertBillingError(t, f, "ar_invoice_id", first.ID, "HTTP 400")
	f.client.AssertDatabaseHas("accounting_documents", db.Values{"ar_invoice_id": second.ID, "external_id": "182"})
	f.sync(t, 1, 0)
	f.client.AssertDatabaseHas("accounting_documents", db.Values{"ar_invoice_id": first.ID, "external_id": "181", "attempts": 2})
}

func TestCompanyBillingRecoversLostCustomerAndInvoiceResponses(t *testing.T) {
	f := billingSetup(t, true, httpclienttest.Status(503))
	invoice := f.invoice(t, "INV-001")
	f.http.Respond(stagingURL+"/contacts?*", httpclienttest.JSON(map[string]any{
		"contacts": []any{map[string]any{"id": 701, "contact_code": fmt.Sprintf("RMH-%d", f.company.ID)}},
	}))
	f.http.Respond(stagingURL+"/sales/invoices", httpclienttest.Status(503))
	f.http.Respond(stagingURL+"/sales/invoices?*", httpclienttest.NewSequence(
		httpclienttest.JSON(map[string]any{"transactions": []any{}}),
		httpclienttest.JSON(map[string]any{"transactions": []any{
			map[string]any{"id": 999, "contact_id": 702, "number2": invoice.Number, "date": invoice.IssuedOn, "status": "ready"},
			map[string]any{"id": 181, "contact_id": 701, "number2": invoice.Number, "date": invoice.IssuedOn, "status": "ready"},
		}}),
	))
	f.sync(t, 0, 1)
	f.sync(t, 0, 1)
	before := len(f.http.Sent())
	mustBilling(t, accounting.SaveConnection(f.client.Context(), &f.p, &f.actor, accounting.ConnectionInput{
		Token: "other-token", Subdomain: "another-company", GuestAccountCode: "300-000",
		Sandbox: true, Enabled: true, PushCompanyBilling: true,
	}))
	f.sync(t, 0, 1)
	f.http.AssertSentCount(before)
	f.connection(t, true, true)
	f.sync(t, 0, 1)
	f.client.Attempt(jobs.ReconcileCompanyBilling{PropertyID: f.p.ID}).AssertSucceeded()
	f.sync(t, 0, 0)
	if len(billingRequests(f, "POST", "/contacts")) != 1 || len(billingRequests(f, "POST", "/sales/invoices")) != 1 {
		t.Fatal("ambiguous requests must be looked up without reposting")
	}
	f.client.AssertDatabaseHas("accounting_documents", db.Values{"ar_invoice_id": invoice.ID, "status": "pushed", "external_id": "181"})
}

func TestCompanyBillingReplacementLookupSkipsVoidedReceipt(t *testing.T) {
	f := billingSetup(t, true)
	invoice := f.invoice(t, "INV-001")
	payment := f.payment(t, "ar-payment")
	f.allocate(t, payment.ID, invoice.ID, "200.00")
	f.http.Respond(stagingURL+"/sales/invoices", billingAccepted(181))
	f.http.Respond(stagingURL+"/sales/payments", httpclienttest.NewSequence(billingAccepted(381), httpclienttest.Status(503)))
	f.http.Respond(stagingURL+"/sales/payments/381", httpclienttest.Status(200))
	f.sync(t, 2, 0)
	f.allocate(t, payment.ID, invoice.ID, "100.00")
	f.sync(t, 1, 1)

	f.http.Respond(stagingURL+"/sales/payments?*", httpclienttest.JSON(map[string]any{"transactions": []any{
		map[string]any{"id": 381, "contact_id": 701, "number2": payment.ReceiptNumber, "date": payment.ReceivedOn, "status": "void"},
		map[string]any{"id": 382, "contact_id": 701, "number2": payment.ReceiptNumber, "date": payment.ReceivedOn, "status": "ready"},
	}}))
	f.sync(t, 1, 0)
	f.sync(t, 0, 0)
	verifyBillingReceipts(t, f, *payment.ReceiptNumber)
	f.client.AssertDatabaseHas("accounting_documents", db.Values{"ar_payment_id": payment.ID, "status": "pushed", "external_id": "382"})
}
