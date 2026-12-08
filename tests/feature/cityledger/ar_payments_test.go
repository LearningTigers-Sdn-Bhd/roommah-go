package cityledger_test

import (
	"errors"
	"fmt"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/numeric"

	"app/actions/ledger"
	"app/database/factories"
	"app/models"
)

func TestRecordArPaymentAndIdempotency(t *testing.T) {
	f := setupAr(t, "")
	f.stay(t, models.StayCheckedIn)
	ctx := f.client.Context()
	method := f.paymentMethod(t, models.MethodBankTransfer, true, true)
	folioPayment, err := ledger.RecordGroupPayment(ctx, &f.prop, &f.actor, f.group.ID, f.folio.ID, ledger.RecordPaymentInput{
		Amount: numeric.MustParse("100.00"), PaymentMethodID: &method.ID, Purpose: models.PurposeAdvance,
		Reference: new("FOLIO-TRF"), IdempotencyKey: "folio-payment",
	})
	if err != nil {
		t.Fatal(err)
	}
	input := ledger.ArPaymentInput{
		Amount: "500.00", PaymentMethodID: method.ID, IdempotencyKey: "first-payment",
		Reference: " TRF-1 ", Notes: " Paid by cheque ",
	}
	result := f.recordAr(t, input)
	payment := result.Payment
	if result.Replayed || payment.Amount.String() != "500.00" || payment.CompanyID != f.company.ID ||
		payment.PropertyID != f.prop.ID || payment.ReceivedBy != f.actor.ID || payment.ReceivedOn != f.prop.BusinessDate {
		t.Fatalf("incorrect payment %+v", result)
	}
	if *payment.Reference != "TRF-1" || *payment.Notes != "Paid by cheque" ||
		*folioPayment.Payment.ReceiptNumber != fmt.Sprintf("RCP-%s-00001", f.prop.Code) ||
		*payment.ReceiptNumber != fmt.Sprintf("RCP-%s-00002", f.prop.Code) {
		t.Fatalf("unexpected receipt sequence or details: %v %v", folioPayment.Payment.ReceiptNumber, payment)
	}
	assertUnallocated(t, ctx, payment, "500.00")
	f.assertCompanyArBalance(t, "-500.00")
	replay := f.recordAr(t, ledger.ArPaymentInput{IdempotencyKey: input.IdempotencyKey, Allocate: true})
	if !replay.Replayed || replay.Payment.ID != payment.ID || len(replay.Allocations) != 0 {
		t.Fatalf("unexpected replay %+v", replay)
	}
	other := f.client.Create(factories.Company.For("property", f.prop))
	if _, err := ledger.RecordArPayment(ctx, &f.prop, &f.actor, other.ID, input); !errors.Is(err, ledger.ErrArPaymentKeyInUse) {
		t.Fatalf("cross-company replay returned %v", err)
	}
	input.IdempotencyKey, input.ReceivedOn = "earlier-payment", f.prop.BusinessDate.AddDays(-3)
	earlier := f.recordAr(t, input).Payment
	if earlier.ReceivedOn != input.ReceivedOn || *earlier.ReceiptNumber != fmt.Sprintf("RCP-%s-00003", f.prop.Code) {
		t.Fatalf("unexpected backdated payment %+v", earlier)
	}
	f.client.AssertDatabaseCount("ar_payments", 2)
	f.assertArPaymentEvents(t, "ar_payment.recorded", 2)
}

func TestRecordArPaymentRefusals(t *testing.T) {
	f := setupAr(t, "")
	method := f.paymentMethod(t, models.MethodBankTransfer, true, true)
	inactive := f.paymentMethod(t, models.MethodBankTransfer, false, false)
	direct := f.paymentMethod(t, models.MethodDirectBill, true, false)
	ota := f.paymentMethod(t, models.MethodOtaCollected, true, false)
	other := f
	other.prop = f.client.Create(factories.Property)
	foreign := other.paymentMethod(t, models.MethodBankTransfer, true, false)
	ctx := f.client.Context()
	input := ledger.ArPaymentInput{
		Amount: "500.00", PaymentMethodID: method.ID, Reference: "TRF-1", IdempotencyKey: "bad-payment",
	}
	refuse := func(in ledger.ArPaymentInput, want error) {
		t.Helper()
		if _, err := ledger.RecordArPayment(ctx, &f.prop, &f.actor, f.company.ID, in); !errors.Is(err, want) {
			t.Errorf("payment %+v returned %v, want %v", in, err, want)
		}
	}
	for _, amount := range []string{"0", "1.005", "abc", "10000000000.00"} {
		invalid := input
		invalid.Amount = amount
		refuse(invalid, ledger.ErrAmountInvalid)
	}
	for _, id := range []int64{0, inactive.ID, direct.ID, ota.ID, foreign.ID} {
		invalid := input
		invalid.PaymentMethodID = id
		refuse(invalid, ledger.ErrArPaymentMethodUnavailable)
	}
	badReference := input
	badReference.Reference = "   "
	refuse(badReference, ledger.ErrArPaymentReferenceRequired)
	future := input
	future.ReceivedOn = f.prop.BusinessDate.AddDays(1)
	refuse(future, ledger.ErrArPaymentDateInFuture)

	f.exec(t, "update business_dates set status = 'auditing' where property_id = ?", f.prop.ID)
	refuse(input, ledger.ErrBusinessDateAuditing)
	f.exec(t, "update business_dates set status = 'closed' where property_id = ?", f.prop.ID)
	refuse(input, ledger.ErrBusinessDateClosed)
	f.prop.BusinessDate = f.prop.BusinessDate.AddDays(1)
	refuse(input, ledger.ErrNoArBusinessDate)

	f.client.AssertDatabaseEmpty("ar_payments")
	f.assertArPaymentEvents(t, "ar_payment.recorded", 0)
}

func TestCompanyCreditWarningUsesArPayments(t *testing.T) {
	f := setupAr(t, "100.00")
	ctx := f.client.Context()
	method := f.paymentMethod(t, models.MethodBankTransfer, true, false)
	f.arInvoice(t, "500.00", "")
	f.exec(t, "update companies set credit_limit = '500.00' where property_id = ? and id = ?", f.prop.ID, f.company.ID)
	loadWarning := func() string {
		t.Helper()
		rows, err := ledger.CityLedgerFolioViews(ctx, &f.prop, []ledger.GroupFolioView{{Folio: f.folio}})
		if err != nil {
			t.Fatal(err)
		}
		return rows[f.folio.ID].Warning
	}
	if got := loadWarning(); got != "Acme Sdn Bhd is over its credit limit by MYR 100.00. The invoice is still issued." {
		t.Fatalf("unexpected warning %q", got)
	}
	payment := f.recordAr(t, ledger.ArPaymentInput{Amount: "100.00", PaymentMethodID: method.ID, IdempotencyKey: "cover-exposure"}).Payment
	if got := loadWarning(); got != "" {
		t.Fatalf("unallocated credit should remove the warning, got %q", got)
	}
	if err := ledger.VoidArPayment(ctx, &f.actor, f.prop.ID, f.company.ID, payment.ID); err != nil {
		t.Fatal(err)
	}
	if got := loadWarning(); got == "" {
		t.Fatal("voiding the payment should restore the warning")
	}
}

func TestArPaymentDoesNotDuplicateFolioJournalPosting(t *testing.T) {
	f := setupAr(t, "100.00")
	f.invoice(t, f.folio)
	ctx := f.client.Context()
	method := f.paymentMethod(t, models.MethodBankTransfer, true, false)
	before, err := ledger.AccountingPostings(ctx, f.prop.ID, f.prop.BusinessDate)
	if err != nil {
		t.Fatal(err)
	}
	f.recordAr(t, ledger.ArPaymentInput{Amount: "100.00", PaymentMethodID: method.ID, IdempotencyKey: "ar-receipt", Allocate: true})
	after, err := ledger.AccountingPostings(ctx, f.prop.ID, f.prop.BusinessDate)
	if err != nil {
		t.Fatal(err)
	}
	if len(before) == 0 || fmt.Sprint(before) != fmt.Sprint(after) {
		t.Fatalf("daily journal changed from %v to %v", before, after)
	}
	count, err := db.SelectOne[int](ctx, "select count(*) from folio_lines where folio_id = ?", f.folio.ID)
	if err != nil || count != 2 {
		t.Fatalf("folio has %d lines, expected charge and settlement: %v", count, err)
	}
}
