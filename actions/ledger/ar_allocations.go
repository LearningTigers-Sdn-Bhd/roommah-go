package ledger

import (
	"context"
	"errors"
	"fmt"
	"regexp"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/models"
)

var (
	arAmountPattern            = regexp.MustCompile(`^[0-9]+(\.[0-9]{1,2})?$`)
	ErrArPaymentNotAllocatable = errors.New("This payment is voided and cannot be allocated.")
	ErrArInvoiceNotAllocatable = errors.New("Allocate only to live invoices for this company.")
	ErrArExceedsInvoiceBalance = errors.New("The allocation exceeds the invoice balance.")
	ErrArExceedsUnallocated    = errors.New("The total exceeds the payment’s unallocated amount.")
)

func AllocateArPayment(ctx context.Context, actor *models.User, propertyID, companyID, paymentID int64, amounts map[int64]string) ([]models.ArAllocation, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) ([]models.ArAllocation, error) {
		payment, err := lockArPayment(ctx, propertyID, companyID, paymentID)
		if err != nil {
			return nil, err
		}
		if payment.Status() == models.ArPaymentVoided {
			return nil, ErrArPaymentNotAllocatable
		}
		if len(amounts) == 0 {
			return nil, ErrAmountInvalid
		}
		ids := make([]int64, 0, len(amounts))
		for id := range amounts {
			ids = append(ids, id)
		}
		invoices, err := lockArAllocationTargets(ctx, payment, ids)
		if err != nil {
			return nil, err
		}
		if len(invoices) != len(amounts) {
			return nil, ErrArInvoiceNotAllocatable
		}
		return allocateArPaymentTx(ctx, actor, payment, invoices, amounts)
	})
}

func AutoAllocateArPayment(ctx context.Context, actor *models.User, propertyID, companyID, paymentID int64) ([]models.ArAllocation, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) ([]models.ArAllocation, error) {
		payment, err := lockArPayment(ctx, propertyID, companyID, paymentID)
		if err != nil {
			return nil, err
		}
		return autoAllocateArPaymentTx(ctx, actor, payment)
	})
}

func autoAllocateArPaymentTx(ctx context.Context, actor *models.User, payment models.ArPayment) ([]models.ArAllocation, error) {
	if payment.Status() == models.ArPaymentVoided {
		return nil, ErrArPaymentNotAllocatable
	}
	remaining, err := ArPaymentUnallocated(ctx, payment)
	if err != nil || remaining.IsZero() {
		return nil, err
	}
	invoices, err := lockArAllocationTargets(ctx, payment, nil)
	if err != nil {
		return nil, err
	}
	allocations := make([]models.ArAllocation, 0, len(invoices))
	for _, invoice := range invoices {
		if remaining.IsZero() {
			break
		}
		if invoice.Balance.Sign() <= 0 {
			continue
		}
		amount := invoice.Balance
		if amount.Cmp(remaining) > 0 {
			amount = remaining
		}
		allocations = append(allocations, newArAllocation(actor, payment, invoice.ID, amount))
		remaining = remaining.Sub(amount)
	}
	return saveArAllocationsTx(ctx, actor, payment, invoices, allocations)
}

func lockArAllocationTargets(ctx context.Context, payment models.ArPayment, ids []int64) ([]ArInvoiceOutstanding, error) {
	filter := "and a.status = 'open'"
	var args []any
	if ids != nil {
		filter = "and a.status <> 'void' and a.id = any(?)"
		args = append(args, ids)
	}
	// Take locks by ID, then read the balances in due-date order in a fresh statement.
	locked, err := db.Select[int64](ctx, "select a.id from ar_invoices a where a.property_id = ? and a.company_id = ? and a.type = 'invoice' "+
		filter+" order by a.id for update", append([]any{payment.PropertyID, payment.CompanyID}, args...)...)
	if err != nil || len(locked) == 0 {
		return nil, err
	}
	return arInvoiceBalances(ctx, payment.PropertyID, payment.CompanyID, "and a.id = any(?)", locked)
}

func allocateArPaymentTx(ctx context.Context, actor *models.User, payment models.ArPayment, invoices []ArInvoiceOutstanding, amounts map[int64]string) ([]models.ArAllocation, error) {
	allocations := make([]models.ArAllocation, 0, len(invoices))
	var total numeric.Decimal
	for _, invoice := range invoices {
		amount, err := parseArAmount(amounts[invoice.ID])
		if err != nil {
			return nil, err
		}
		if amount.Cmp(invoice.Balance) > 0 {
			return nil, fmt.Errorf("%w Invoice %s has %s left.", ErrArExceedsInvoiceBalance, invoice.Number, invoice.Balance.Round(2))
		}
		allocations = append(allocations, newArAllocation(actor, payment, invoice.ID, amount))
		total = total.Add(amount)
	}
	unallocated, err := ArPaymentUnallocated(ctx, payment)
	if err != nil {
		return nil, err
	}
	if total.Cmp(unallocated) > 0 {
		return nil, ErrArExceedsUnallocated
	}
	return saveArAllocationsTx(ctx, actor, payment, invoices, allocations)
}

func newArAllocation(actor *models.User, payment models.ArPayment, invoiceID int64, amount numeric.Decimal) models.ArAllocation {
	return models.ArAllocation{
		PropertyID: payment.PropertyID, ArPaymentID: payment.ID, ArInvoiceID: invoiceID,
		Amount: amount, CreatedBy: actor.ID,
	}
}

func saveArAllocationsTx(ctx context.Context, actor *models.User, payment models.ArPayment, invoices []ArInvoiceOutstanding, allocations []models.ArAllocation) ([]models.ArAllocation, error) {
	if len(allocations) == 0 {
		return allocations, nil
	}
	targets := make(map[int64]ArInvoiceOutstanding, len(invoices))
	for _, invoice := range invoices {
		targets[invoice.ID] = invoice
	}
	logLines := make([]map[string]any, 0, len(allocations))
	for i := range allocations {
		line := &allocations[i]
		if err := model.Create(ctx, line); err != nil {
			return nil, err
		}
		invoice := targets[line.ArInvoiceID]
		if err := syncArInvoiceStatusTx(ctx, invoice.ArInvoice, invoice.Balance.Sub(line.Amount)); err != nil {
			return nil, err
		}
		logLines = append(logLines, map[string]any{"ar_invoice_id": line.ArInvoiceID, "amount": line.Amount.String()})
	}
	return allocations, logArPayment(ctx, actor, payment, "ar_payment.allocated", map[string]any{"allocations": logLines})
}

func lockArPayment(ctx context.Context, propertyID, companyID, paymentID int64) (models.ArPayment, error) {
	return db.SelectOne[models.ArPayment](ctx, "select * from ar_payments where property_id = ? and company_id = ? and id = ? for update", propertyID, companyID, paymentID)
}

func parseArAmount(raw string) (numeric.Decimal, error) {
	if len(raw) > 40 || !arAmountPattern.MatchString(raw) {
		return numeric.Decimal{}, ErrAmountInvalid
	}
	amount, err := numeric.Parse(raw)
	if err != nil || amount.Sign() <= 0 {
		return numeric.Decimal{}, ErrAmountInvalid
	}
	return amount.Round(2), nil
}
