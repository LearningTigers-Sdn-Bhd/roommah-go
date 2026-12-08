package cityledger_test

import (
	"context"
	"errors"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/numeric"

	"app/actions/ledger"
	"app/database/factories"
	"app/models"
)

func TestAllocateArPayment(t *testing.T) {
	f := setupAr(t, "")
	ctx := f.client.Context()
	method := f.paymentMethod(t, models.MethodBankTransfer, true, false)
	first, second := f.arInvoice(t, "300.00", ""), f.arInvoice(t, "400.00", "")
	payment := f.recordAr(t, ledger.ArPaymentInput{Amount: "500.00", PaymentMethodID: method.ID, IdempotencyKey: "split"}).Payment
	f.assertCompanyArBalance(t, "200.00")
	lines, err := ledger.AllocateArPayment(ctx, &f.actor, f.prop.ID, f.company.ID, payment.ID,
		map[int64]string{first.ID: "300.00", second.ID: "150.00"})
	if err != nil || len(lines) != 2 {
		t.Fatalf("unexpected allocations %v, %v", lines, err)
	}
	assertArState(t, f, first.ID, models.ArInvoiceSettled, "0.00")
	assertArState(t, f, second.ID, models.ArInvoiceOpen, "250.00")
	assertUnallocated(t, ctx, payment, "50.00")
	f.assertCompanyArBalance(t, "200.00")
	f.assertArPaymentEvents(t, "ar_payment.allocated", 1)

	if _, err := ledger.IssueCreditNote(ctx, &f.prop, &f.actor, second.ID, "250.01", "Wrong rate"); !errors.Is(err, ledger.ErrCreditExceedsBalance) {
		t.Fatalf("credit exceeding allocation-aware balance returned %v", err)
	}
	note := creditAr(t, f, second.ID, "250.00")
	assertArState(t, f, second.ID, models.ArInvoiceSettled, "0.00")
	voidAr(t, f, note.ID)
	assertArState(t, f, second.ID, models.ArInvoiceOpen, "250.00")
	if err := ledger.VoidArInvoice(ctx, &f.prop, &f.actor, second.ID); !errors.Is(err, ledger.ErrArInvoiceHasAllocations) {
		t.Fatalf("void with a partial allocation returned %v", err)
	}
}

func TestAllocateArPaymentRefusesWholeBatch(t *testing.T) {
	f := setupAr(t, "")
	ctx := f.client.Context()
	method := f.paymentMethod(t, models.MethodBankTransfer, true, false)
	first, second := f.arInvoice(t, "150.00", ""), f.arInvoice(t, "100.00", "")
	other := f.client.Create(factories.Company.For("property", f.prop))
	foreign := f.arInvoice(t, "150.00", "", func(a *models.ArInvoice) { a.CompanyID = other.ID })
	voided := f.arInvoice(t, "100.00", "", func(a *models.ArInvoice) { a.Status = models.ArInvoiceVoid })
	payment := f.recordAr(t, ledger.ArPaymentInput{Amount: "200.00", PaymentMethodID: method.ID, IdempotencyKey: "refused"}).Payment
	cases := []struct {
		amounts map[int64]string
		want    error
	}{
		{map[int64]string{first.ID: "10.00", second.ID: "100.01"}, ledger.ErrArExceedsInvoiceBalance},
		{map[int64]string{first.ID: "150.00", second.ID: "60.00"}, ledger.ErrArExceedsUnallocated},
		{map[int64]string{first.ID: "0"}, ledger.ErrAmountInvalid},
		{map[int64]string{first.ID: "1.005"}, ledger.ErrAmountInvalid},
		{nil, ledger.ErrAmountInvalid},
		{map[int64]string{first.ID: "10.00", foreign.ID: "10.00"}, ledger.ErrArInvoiceNotAllocatable},
		{map[int64]string{voided.ID: "10.00"}, ledger.ErrArInvoiceNotAllocatable},
		{map[int64]string{-1: "10.00"}, ledger.ErrArInvoiceNotAllocatable},
	}
	for _, tc := range cases {
		if _, err := ledger.AllocateArPayment(ctx, &f.actor, f.prop.ID, f.company.ID, payment.ID, tc.amounts); !errors.Is(err, tc.want) {
			t.Errorf("allocation %v returned %v, want %v", tc.amounts, err, tc.want)
		}
	}
	f.client.AssertDatabaseEmpty("ar_allocations")
	f.assertArPaymentEvents(t, "ar_payment.allocated", 0)
	assertArState(t, f, first.ID, models.ArInvoiceOpen, "150.00")
	assertArState(t, f, second.ID, models.ArInvoiceOpen, "100.00")
	assertUnallocated(t, ctx, payment, "200.00")
}

func TestAutoAllocateArPaymentInDueDateOrder(t *testing.T) {
	f := setupAr(t, "")
	ctx := f.client.Context()
	method := f.paymentMethod(t, models.MethodBankTransfer, true, false)
	newer := f.arInvoice(t, "300.00", "2026-12-01")
	first := f.arInvoice(t, "200.00", "2026-11-01")
	second := f.arInvoice(t, "100.00", "2026-11-01")
	f.arInvoice(t, "100.00", "2026-10-01", func(a *models.ArInvoice) { a.Status = models.ArInvoiceVoid })

	input := ledger.ArPaymentInput{Amount: "450.00", PaymentMethodID: method.ID, IdempotencyKey: "first"}
	payment := f.recordAr(t, input).Payment
	lines, err := ledger.AutoAllocateArPayment(ctx, &f.actor, f.prop.ID, f.company.ID, payment.ID)
	if err != nil || len(lines) != 3 {
		t.Fatalf("unexpected allocations: %v, %v", lines, err)
	}
	for i, want := range []struct {
		id     int64
		amount string
	}{{first.ID, "200.00"}, {second.ID, "100.00"}, {newer.ID, "150.00"}} {
		if row := lines[i]; row.ArInvoiceID != want.id || row.Amount.Round(2).String() != want.amount {
			t.Errorf("line %d = %+v, want %v", i, row, want)
		}
	}
	assertArState(t, f, first.ID, models.ArInvoiceSettled, "0.00")
	assertArState(t, f, second.ID, models.ArInvoiceSettled, "0.00")
	assertArState(t, f, newer.ID, models.ArInvoiceOpen, "150.00")
	assertUnallocated(t, ctx, payment, "0.00")

	input.Amount, input.IdempotencyKey, input.Allocate = "1000.00", "second", true
	result := f.recordAr(t, input)
	assertArState(t, f, newer.ID, models.ArInvoiceSettled, "0.00")
	assertUnallocated(t, ctx, result.Payment, "850.00")
	f.assertCompanyArBalance(t, "-850.00")
	if len(result.Allocations) != 1 || result.Allocations[0].Amount.Round(2).String() != "150.00" {
		t.Fatalf("unexpected allocations for second payment: %v", result.Allocations)
	}
}

func TestRecordArPaymentWithAutoAllocate(t *testing.T) {
	f := setupAr(t, "")
	method := f.paymentMethod(t, models.MethodBankTransfer, true, false)
	invoice := f.arInvoice(t, "120.00", "")
	input := ledger.ArPaymentInput{Amount: "200.00", PaymentMethodID: method.ID, IdempotencyKey: "first", Allocate: true}
	first := f.recordAr(t, input)
	if len(first.Allocations) != 1 {
		t.Fatalf("allocations = %v", first.Allocations)
	}
	assertArState(t, f, invoice.ID, models.ArInvoiceSettled, "0.00")
	assertUnallocated(t, f.client.Context(), first.Payment, "80.00")
	input.Amount, input.IdempotencyKey = "10.00", "second"
	second := f.recordAr(t, input)
	if len(second.Allocations) != 0 {
		t.Fatalf("unexpected allocations %v", second.Allocations)
	}
	assertUnallocated(t, f.client.Context(), second.Payment, "10.00")
	f.assertArPaymentEvents(t, "ar_payment.allocated", 1)
}

func TestReverseAllocationAndVoidArPayment(t *testing.T) {
	f := setupAr(t, "")
	method := f.paymentMethod(t, models.MethodBankTransfer, true, false)
	invoice := f.arInvoice(t, "300.00", "")
	res := f.recordAr(t, ledger.ArPaymentInput{Amount: "300.00", PaymentMethodID: method.ID, IdempotencyKey: "full", Allocate: true})
	ctx := f.client.Context()
	payment, allocation := res.Payment, res.Allocations[0]
	reverse := func(id int64, reason string) error {
		return ledger.ReverseArAllocation(ctx, &f.actor, f.prop.ID, f.company.ID, payment.ID, id, reason)
	}
	void := func() error {
		return ledger.VoidArPayment(ctx, &f.actor, f.prop.ID, f.company.ID, payment.ID)
	}

	if err := void(); !errors.Is(err, ledger.ErrArPaymentHasAllocations) {
		t.Fatalf("void with an active allocation returned %v", err)
	}
	if err := reverse(allocation.ID, "   "); !errors.Is(err, ledger.ErrArAllocationReasonRequired) {
		t.Fatalf("reversal without reason returned %v", err)
	}
	assertArState(t, f, invoice.ID, models.ArInvoiceSettled, "0.00")
	if err := reverse(allocation.ID, " Wrong invoice "); err != nil {
		t.Fatal(err)
	}
	assertArState(t, f, invoice.ID, models.ArInvoiceOpen, "300.00")
	assertUnallocated(t, ctx, payment, "300.00")
	f.client.AssertDatabaseHas("ar_allocations", db.Values{
		"id": allocation.ID, "reversed_by": f.actor.ID, "reversal_reason": "Wrong invoice", "amount": numeric.MustParse("300.00"),
	})
	if err := reverse(allocation.ID, "Again"); !errors.Is(err, ledger.ErrArAllocationAlreadyReversed) {
		t.Fatalf("second reversal returned %v", err)
	}
	lines, err := ledger.AllocateArPayment(ctx, &f.actor, f.prop.ID, f.company.ID, payment.ID, map[int64]string{invoice.ID: "300.00"})
	if err != nil || len(lines) != 1 {
		t.Fatalf("reallocation returned %v, %v", lines, err)
	}
	assertArState(t, f, invoice.ID, models.ArInvoiceSettled, "0.00")
	if err := reverse(lines[0].ID, "Wrong invoice"); err != nil {
		t.Fatal(err)
	}
	if err := void(); err != nil {
		t.Fatal(err)
	}
	assertUnallocated(t, ctx, payment, "0.00")
	if err := void(); !errors.Is(err, ledger.ErrArPaymentAlreadyVoid) {
		t.Fatalf("double void returned %v", err)
	}
	if _, err := ledger.AutoAllocateArPayment(ctx, &f.actor, f.prop.ID, f.company.ID, payment.ID); !errors.Is(err, ledger.ErrArPaymentNotAllocatable) {
		t.Fatalf("auto allocate a voided payment returned %v", err)
	}
	if _, err := ledger.AllocateArPayment(ctx, &f.actor, f.prop.ID, f.company.ID, payment.ID, map[int64]string{invoice.ID: "10.00"}); !errors.Is(err, ledger.ErrArPaymentNotAllocatable) {
		t.Fatalf("allocate a voided payment returned %v", err)
	}
	f.assertArPaymentEvents(t, "ar_payment.voided", 1)
	f.assertArPaymentEvents(t, "ar_allocation.reversed", 2)
	voidAr(t, f, invoice.ID)
}

func TestArPaymentAndAllocationDatabaseGuards(t *testing.T) {
	f := setupAr(t, "")
	method := f.paymentMethod(t, models.MethodBankTransfer, true, false)
	invoice := f.arInvoice(t, "300.00", "")
	res := f.recordAr(t, ledger.ArPaymentInput{Amount: "300.00", PaymentMethodID: method.ID, IdempotencyKey: "immutable", Allocate: true})
	ctx := f.client.Context()
	payment, allocation := res.Payment, res.Allocations[0]
	reject := func(query string, args ...any) {
		t.Helper()
		err := db.Transaction(ctx, func(ctx context.Context) error {
			_, err := db.Exec(ctx, query, args...)
			return err
		})
		if err == nil {
			t.Errorf("database allowed %q", query)
		}
	}
	reject("delete from ar_payments where id = ?", payment.ID)
	reject("update ar_payments set amount = 0 where id = ?", payment.ID)
	reject("update ar_payments set amount = 301 where id = ?", payment.ID)
	reject("delete from ar_allocations where id = ?", allocation.ID)
	reject("update ar_allocations set amount = 301 where id = ?", allocation.ID)
	reject("update ar_allocations set reversed_at = now(), reversed_by = ? where id = ?", f.actor.ID, allocation.ID)
	reject(`insert into ar_allocations(property_id, ar_payment_id, ar_invoice_id, amount, created_by) values(?, ?, ?, -1, ?)`,
		f.prop.ID, payment.ID, invoice.ID, f.actor.ID)
	reject(`insert into ar_payments(property_id, company_id, payment_method_id, amount, received_on, receipt_number, idempotency_key, received_by)
		values(?, ?, ?, 0, current_date, 'RCP-ZERO', 'zero', ?)`, f.prop.ID, f.company.ID, method.ID, f.actor.ID)

	if err := ledger.ReverseArAllocation(ctx, &f.actor, f.prop.ID, f.company.ID, payment.ID, allocation.ID, "Wrong invoice"); err != nil {
		t.Fatal(err)
	}
	if err := ledger.VoidArPayment(ctx, &f.actor, f.prop.ID, f.company.ID, payment.ID); err != nil {
		t.Fatal(err)
	}
	reject("update ar_allocations set reversal_reason = 'Changed' where id = ?", allocation.ID)
	reject("update ar_allocations set reversed_at = null, reversed_by = null, reversal_reason = null where id = ?", allocation.ID)
	reject("update ar_payments set voided_at = null, voided_by = null where id = ?", payment.ID)
}
