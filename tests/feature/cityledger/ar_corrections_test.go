package cityledger_test

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"go.laravel.com/db"

	"app/actions/ledger"
	"app/database/factories"
	"app/models"
)

func TestVoidInvoiceAndReopenThenSettleAgain(t *testing.T) {
	f := setupAr(t, "100.00")
	ctx := f.client.Context()
	first := f.invoice(t, f.folio)
	_, err := ledger.ReopenFolioByID(ctx, &f.prop, &f.actor, f.folio.ID)
	if !errors.Is(err, ledger.ErrFolioHasArInvoice) {
		t.Fatalf("ordinary reopen returned %v", err)
	}
	company := f.client.Create(factories.Company.For("property", f.prop))
	if err := ledger.UpdateStayGroupCompany(ctx, &f.prop, &f.actor, f.group.ID, &company.ID, nil); !errors.Is(err, ledger.ErrMasterHasArInvoice) {
		t.Fatalf("change company returned %v", err)
	}
	f.exec(t, `insert into e_invoice_submissions (property_id, folio_id, number, kind, status, total, sandbox, buyer_name, snapshot_encrypted, idempotency_key)
		values (?, ?, ?, 'invoice', 'valid', 100, false, ?, 'snapshot', 'ar-einvoice')`, f.prop.ID, f.folio.ID, first.Number, f.company.Name)
	f.client.ActingAs(&f.actor).PostJSON(f.folioURL(f.folio.ID)+"/void-invoice", nil).AssertInvalid("folio")
	assertArState(t, f, first.ID, models.ArInvoiceOpen, "100.00")
	f.exec(t, "update e_invoice_submissions set status = 'cancelled' where property_id = ? and folio_id = ?", f.prop.ID, f.folio.ID)
	f.client.ActingAs(&f.actor).PostJSON(f.folioURL(f.folio.ID)+"/void-invoice", nil).
		AssertRedirect(fmt.Sprintf("/p/%s/stay-groups/%d/folios", f.prop.Code, f.group.ID))
	f.client.AssertDatabaseHas("ar_invoices", db.Values{"id": first.ID, "status": "void"})
	assertArReversed(t, f, first)
	assertJournalCityLedger(t, f, "0.00")
	f.line(t, f.folio, "20.00", nil)
	second := f.invoice(t, f.folio)
	if second.ID == first.ID || second.Number != first.Number || second.Amount.String() != "120.00" {
		t.Fatalf("wrong re-issued invoice: first %+v, second %+v", first, second)
	}
	f.client.AssertDatabaseHas("folio_lines", db.Values{"source_type": "city_ledger", "source_id": second.ID,
		"idempotency_key": fmt.Sprintf("city-ledger:%d:2", f.folio.ID), "amount": "-120.00"})
	assertJournalCityLedger(t, f, "-120.00")
	oldLines, err := ledger.ArInvoiceLines(ctx, first, 0, 0)
	if err != nil || len(oldLines) != 1 || oldLines[0].Amount.String() != "100.00" {
		t.Fatalf("void document changed after reissue: %v, %+v", err, oldLines)
	}
}

func assertArReversed(t *testing.T, f arFixture, invoice models.ArInvoice) {
	t.Helper()
	ctx := f.client.Context()
	original, err := db.SelectOne[int64](ctx, `select id from folio_lines where folio_id = ? and source_id = ?
		and source_type = 'city_ledger' and reversal_of_id is null`, f.folio.ID, invoice.ID)
	if err != nil {
		t.Fatal(err)
	}
	f.client.AssertDatabaseHas("folio_lines", db.Values{"folio_id": f.folio.ID, "reversal_of_id": original, "amount": "100.00"})
	balance, err := ledger.FolioBalance(ctx, f.folio.ID)
	if err != nil || balance.String() != "100.00" {
		t.Fatalf("reopened folio balance %v, %v", balance, err)
	}
}

func TestIssueAndVoidCreditNotes(t *testing.T) {
	f := setupAr(t, "500.00")
	ctx := f.client.Context()
	invoice := f.invoice(t, f.folio)
	url := f.invoiceURL(invoice.ID)
	for _, amount := range []string{"500.01", "0", "1.005", "abc"} {
		f.client.ActingAs(&f.actor).PostJSON(url+"/credit-notes", map[string]string{"amount": amount, "reason": "Wrong rate"}).AssertInvalid("amount")
	}
	f.client.ActingAs(&f.actor).PostJSON(url+"/credit-notes", map[string]string{"amount": "100.00", "reason": "   "}).AssertInvalid("reason")
	missingDate := f.prop
	missingDate.BusinessDate = missingDate.BusinessDate.AddDays(1)
	if _, err := ledger.IssueCreditNote(ctx, &missingDate, &f.actor, invoice.ID, "100.00", "Wrong rate"); !errors.Is(err, ledger.ErrNoArBusinessDate) {
		t.Fatalf("credit on missing date: %v", err)
	}
	f.client.AssertDatabaseMissing("ar_invoices", db.Values{"credit_for_invoice_id": invoice.ID})
	first := creditAr(t, f, invoice.ID, "100.00")
	if first.Amount.String() != "-100.00" || first.Status != models.ArInvoiceSettled || first.Number != "CN-"+f.prop.Code+"-00001" || *first.Reason != "Wrong rate" {
		t.Fatalf("wrong credit note: %+v", first)
	}
	assertArState(t, f, invoice.ID, models.ArInvoiceOpen, "400.00")
	f.client.ActingAs(&f.actor).PostJSON(f.invoiceURL(first.ID)+"/credit-notes", map[string]string{"amount": "100.00", "reason": "Wrong rate"}).AssertInvalid("invoice")
	f.client.ActingAs(&f.actor).PostJSON(url+"/void", nil).AssertInvalid("invoice")
	f.client.ActingAs(&f.actor).PostJSON(f.folioURL(f.folio.ID)+"/void-invoice", nil).AssertInvalid("folio")
	voidAr(t, f, first.ID)
	second := creditAr(t, f, invoice.ID, "200.00")
	third := creditAr(t, f, invoice.ID, "300.00")
	if second.Number != "CN-"+f.prop.Code+"-00002" || third.Number != "CN-"+f.prop.Code+"-00003" {
		t.Fatalf("wrong credit sequence: %s, %s", second.Number, third.Number)
	}
	assertArState(t, f, invoice.ID, models.ArInvoiceSettled, "0.00")
	voidAr(t, f, second.ID)
	voidAr(t, f, third.ID)
	full := creditAr(t, f, invoice.ID, "500.00")
	voidAr(t, f, full.ID)
	assertArState(t, f, invoice.ID, models.ArInvoiceOpen, "500.00")
	f.client.ActingAs(&f.actor).PutJSON("/p/"+f.prop.Code+"/settings/printing", map[string]any{
		"show_address": true, "show_contact": true, "show_registration_number": true, "show_tin": false,
		"invoice_prefix": "INV", "receipt_prefix": "RCP", "refund_prefix": "RFN", "credit_note_prefix": "CREDIT",
	}).AssertRedirect("/p/" + f.prop.Code + "/settings/printing")
	reissued := creditAr(t, f, invoice.ID, "500.00")
	if reissued.Number != "CREDIT-"+f.prop.Code+"-00005" {
		t.Fatalf("configured prefix interrupted the credit note sequence: %s", reissued.Number)
	}
	voidAr(t, f, reissued.ID)
	voidAr(t, f, invoice.ID)
	f.client.AssertDatabaseHas("folios", db.Values{"id": f.folio.ID, "status": "closed"})
	f.client.ActingAs(&f.actor).PostJSON(url+"/credit-notes", map[string]string{"amount": "100.00", "reason": "Wrong rate"}).AssertInvalid("invoice")
	f.client.ActingAs(&f.actor).PostJSON(url+"/void", nil).AssertInvalid("invoice")
}

func TestArInvoiceImmutabilityAndOrdinaryReopenAfterVoid(t *testing.T) {
	f := setupAr(t, "100.00")
	ctx := f.client.Context()
	doc := f.invoice(t, f.folio)
	for _, query := range []string{"update ar_invoices set amount = 99 where id = ?", "delete from ar_invoices where id = ?", "update ar_invoices set number = 'rewritten' where id = ?"} {
		if err := db.Transaction(ctx, func(ctx context.Context) error { _, err := db.Exec(ctx, query, doc.ID); return err }); err == nil {
			t.Fatalf("accepted forbidden write: %s", query)
		}
	}
	if err := ledger.VoidArInvoice(ctx, &f.prop, &f.actor, doc.ID); err != nil {
		t.Fatal(err)
	}
	if err := db.Transaction(ctx, func(ctx context.Context) error {
		_, err := db.Exec(ctx, "update ar_invoices set status = 'open' where id = ?", doc.ID)
		return err
	}); err == nil {
		t.Fatal("a void invoice was revived")
	}
	f.client.ActingAs(&f.actor).Delete(f.folioURL(f.folio.ID) + "/closure").AssertRedirect(fmt.Sprintf("/p/%s/stay-groups/%d/folios", f.prop.Code, f.group.ID))
	f.client.AssertDatabaseHas("folios", db.Values{"id": f.folio.ID, "status": "open"})
	settlement, err := db.SelectOne[int64](ctx, `select id from folio_lines
		where folio_id = ? and source_type = 'city_ledger' and source_id = ?`, f.folio.ID, doc.ID)
	if err != nil {
		t.Fatal(err)
	}
	f.client.ActingAs(&f.actor).PostJSON(f.folioURL(f.folio.ID)+"/city-ledger", nil).AssertInvalid("folio")
	path := fmt.Sprintf("%s/lines/%d/reversal", f.folioURL(f.folio.ID), settlement)
	f.client.ActingAs(&f.actor).WithoutRedirects().PostJSON(path, nil).AssertStatus(302)
	assertArReversed(t, f, doc)
}

func creditAr(t *testing.T, f arFixture, invoiceID int64, amount string) models.ArInvoice {
	t.Helper()
	note, err := ledger.IssueCreditNote(f.client.Context(), &f.prop, &f.actor, invoiceID, amount, "Wrong rate")
	if err != nil {
		t.Fatal(err)
	}
	return note
}

func voidAr(t *testing.T, f arFixture, docID int64) {
	t.Helper()
	f.client.ActingAs(&f.actor).PostJSON(f.invoiceURL(docID)+"/void", nil).AssertRedirect(f.invoiceURL(docID))
	f.client.AssertDatabaseHas("ar_invoices", db.Values{"id": docID, "status": "void"})
}

func assertArState(t *testing.T, f arFixture, invoiceID int64, status models.ArInvoiceStatus, balance string) {
	t.Helper()
	invoice := f.currentInvoice(t, invoiceID)
	if invoice.Status != status || invoice.Balance == nil || invoice.Balance.Round(2).String() != balance {
		t.Fatalf("expected %s at %s, got %+v", status, balance, invoice)
	}
}
