package accounting_test

import (
	"encoding/json"
	"fmt"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"

	"app/actions/ledger"
	"app/models"
)

type billingPayload struct {
	ContactID int64  `json:"contact_id"`
	Reference string `json:"number2"`
	Currency  string `json:"currency_code"`
	Status    string `json:"status"`
	Terms     []struct {
		Date string `json:"date"`
	} `json:"term_items"`
	Forms []struct {
		AccountID int64           `json:"account_id"`
		Price     *json.Number    `json:"unit_price"`
		Tax       json.RawMessage `json:"tax_code_id"`
		Product   json.RawMessage `json:"product_id"`
	} `json:"form_items"`
	Amount   *json.Number `json:"amount"`
	Deposits []struct {
		AccountID int64        `json:"account_id"`
		Amount    *json.Number `json:"amount"`
	} `json:"deposit_items"`
	Links []struct {
		TargetID int64        `json:"target_transaction_id"`
		Amount   *json.Number `json:"apply_amount"`
	} `json:"link_items"`
}

func TestCompanyBillingSyncInvoicesAndCreditNotes(t *testing.T) {
	f := billingSetup(t, true)
	invoice := f.invoice(t, "INV-0001")
	f.invoice(t, "INV-UNSENT-VOID", func(i *models.ArInvoice) { i.Status = models.ArInvoiceVoid })
	ctx := f.client.Context()
	note, err := ledger.IssueCreditNote(ctx, &f.p, &f.actor, invoice.ID, "120.00", "Goodwill")
	mustBilling(t, err)

	f.http.Respond(stagingURL+"/sales/invoices", httpclienttest.NewSequence(billingAccepted(181), billingAccepted(182)))
	f.http.Respond(stagingURL+"/sales/credit_notes", billingAccepted(281))
	f.sync(t, 2, 0)
	verifyBillingInvoice(t, f, invoice.Number)
	verifyBillingCreditNote(t, f, note.Number)
	f.sync(t, 0, 0)
	f.http.AssertSentCount(4)
	f.client.AssertDatabaseCount("accounting_documents", 2)

	f.invoice(t, "INV-0002")
	f.sync(t, 1, 0)
	if len(billingRequests(f, "POST", "/contacts")) != 1 {
		t.Fatal("expected one customer for both invoices and the credit note")
	}

	mustBilling(t, ledger.VoidArInvoice(ctx, &f.p, &f.actor, note.ID))
	mustBilling(t, ledger.VoidArInvoice(ctx, &f.p, &f.actor, invoice.ID))
	f.http.Respond(stagingURL+"/sales/credit_notes/281", httpclienttest.Status(200))
	f.http.Respond(stagingURL+"/sales/invoices/181", httpclienttest.Status(200))
	f.sync(t, 2, 0)
	f.sync(t, 0, 0)
	assertBillingVoid(t, f, "/sales/credit_notes/281")
	assertBillingVoid(t, f, "/sales/invoices/181")
	f.client.AssertDatabaseHas("accounting_documents", db.Values{"ar_invoice_id": invoice.ID, "status": "voided", "external_id": nil})
}

func verifyBillingInvoice(t *testing.T, f billingFixture, reference string) {
	t.Helper()
	contacts := billingRequests(f, "POST", "/contacts")
	invoices := billingRequests(f, "POST", "/sales/invoices")
	if len(contacts) != 1 || len(invoices) != 1 {
		t.Fatalf("got %d contacts and %d invoices", len(contacts), len(invoices))
	}
	contact := requestJSON[struct {
		Code string `json:"contact_code"`
	}](t, contacts[0])
	if contact.Code != fmt.Sprintf("RMH-%d", f.company.ID) {
		t.Fatalf("unexpected customer code %q", contact.Code)
	}
	p := requestJSON[billingPayload](t, invoices[0])
	if p.ContactID != 701 || p.Reference != reference || p.Status != "ready" || p.Currency != "MYR" ||
		len(p.Terms) != 1 || p.Terms[0].Date != "2026-11-03" || len(p.Forms) != 1 || p.Forms[0].AccountID != 31 ||
		!checkAmount(p.Forms[0].Price, "500.00") || p.Forms[0].Tax != nil || p.Forms[0].Product != nil {
		t.Fatalf("unexpected invoice payload %s", invoices[0].Body)
	}
}

func verifyBillingCreditNote(t *testing.T, f billingFixture, reference string) {
	t.Helper()
	notes := billingRequests(f, "POST", "/sales/credit_notes")
	if len(notes) != 1 {
		t.Fatalf("got %d credit note requests", len(notes))
	}
	p := requestJSON[billingPayload](t, notes[0])
	if p.Reference != reference || len(p.Forms) != 1 || p.Forms[0].AccountID != 31 || !checkAmount(p.Forms[0].Price, "120.00") ||
		len(p.Links) != 1 || p.Links[0].TargetID != 181 || !checkAmount(p.Links[0].Amount, "120.00") {
		t.Fatalf("unexpected credit note payload %s", notes[0].Body)
	}
}

func assertBillingVoid(t *testing.T, f billingFixture, path string) {
	t.Helper()
	requests := billingRequests(f, "PATCH", path)
	if len(requests) != 1 || requestJSON[map[string]string](t, requests[0])["status"] != "void" {
		t.Fatalf("expected one void request to %s, got %v", path, requests)
	}
}

func TestCompanyBillingSyncReceiptsAndReplacements(t *testing.T) {
	f := billingSetup(t, true)
	invoice := f.invoice(t, "INV-0001")
	payment := f.payment(t, "ar-payment")
	first := f.allocate(t, payment.ID, invoice.ID, "200.00")
	f.http.Respond(stagingURL+"/sales/invoices", billingAccepted(181))
	f.http.Respond(stagingURL+"/sales/payments", httpclienttest.NewSequence(billingAccepted(381), billingAccepted(382)))
	f.http.Respond(stagingURL+"/sales/payments/381", httpclienttest.Status(200))
	f.http.Respond(stagingURL+"/sales/payments/382", httpclienttest.Status(200))

	f.sync(t, 2, 0)
	second := f.allocate(t, payment.ID, invoice.ID, "100.00")
	f.sync(t, 2, 0)
	f.sync(t, 0, 0)
	verifyBillingReceipts(t, f, *payment.ReceiptNumber)
	assertBillingVoid(t, f, "/sales/payments/381")
	ctx := f.client.Context()
	for _, allocation := range []models.ArAllocation{first, second} {
		mustBilling(t, ledger.ReverseArAllocation(ctx, &f.actor, f.p.ID, f.company.ID, payment.ID, allocation.ID, "Wrong invoice"))
	}
	mustBilling(t, ledger.VoidArPayment(ctx, &f.actor, f.p.ID, f.company.ID, payment.ID))
	f.sync(t, 1, 0)
	f.sync(t, 0, 0)
	assertBillingVoid(t, f, "/sales/payments/382")
	f.client.AssertDatabaseHas("accounting_documents", db.Values{"ar_payment_id": payment.ID, "status": "voided", "external_id": nil})
}

func verifyBillingReceipts(t *testing.T, f billingFixture, reference string) {
	t.Helper()
	requests := billingRequests(f, "POST", "/sales/payments")
	if len(requests) != 2 {
		t.Fatalf("got %d receipt requests", len(requests))
	}
	for i, amount := range []string{"200.00", "300.00"} {
		p := requestJSON[billingPayload](t, requests[i])
		if p.Reference != reference || !checkAmount(p.Amount, amount) || len(p.Deposits) != 1 ||
			p.Deposits[0].AccountID != 32 || !checkAmount(p.Deposits[0].Amount, amount) || len(p.Links) != 1 ||
			p.Links[0].TargetID != 181 || !checkAmount(p.Links[0].Amount, amount) {
			t.Fatalf("unexpected receipt payload %s", requests[i].Body)
		}
	}
}
