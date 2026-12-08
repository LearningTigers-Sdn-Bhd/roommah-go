package ledger

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions/core"
	"app/models"
)

var (
	ErrNotAnOpenInvoice     = errors.New("Only a live invoice can receive a credit note.")
	ErrCreditReasonRequired = errors.New("Enter a reason for the credit note.")
	ErrCreditExceedsBalance = errors.New("The credit cannot exceed the invoice balance.")
)

func IssueCreditNote(ctx context.Context, prop *models.Property, actor *models.User, invoiceID int64, rawAmount, reason string) (models.ArInvoice, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (models.ArInvoice, error) {
		// A note references the company, so take its FK lock before the invoice lock.
		if _, err := db.SelectOne[int64](ctx, `select c.id from companies c
			join ar_invoices a on a.property_id = c.property_id and a.company_id = c.id
			where a.property_id = ? and a.id = ? for key share of c`, prop.ID, invoiceID); err != nil {
			return models.ArInvoice{}, err
		}
		invoice, err := lockArInvoice(ctx, prop.ID, invoiceID)
		if err != nil {
			return models.ArInvoice{}, err
		}
		if invoice.Type != models.ArInvoiceSale || invoice.Status == models.ArInvoiceVoid {
			return models.ArInvoice{}, ErrNotAnOpenInvoice
		}
		amount, err := parseArAmount(rawAmount)
		if err != nil {
			return models.ArInvoice{}, err
		}
		reason = strings.TrimSpace(reason)
		if reason == "" {
			return models.ArInvoice{}, ErrCreditReasonRequired
		}
		return issueCreditNoteTx(ctx, prop, actor, invoice, amount, reason)
	})
}

func issueCreditNoteTx(ctx context.Context, prop *models.Property, actor *models.User, invoice models.ArInvoice, amount numeric.Decimal, reason string) (models.ArInvoice, error) {
	balance, err := arInvoiceBalance(ctx, invoice)
	if err != nil {
		return models.ArInvoice{}, err
	}
	if amount.Cmp(balance) > 0 {
		return models.ArInvoice{}, fmt.Errorf("%w The remaining balance is %s %s.", ErrCreditExceedsBalance, prop.Currency, balance.Round(2))
	}
	if err := ensureArBusinessDate(ctx, prop); err != nil {
		return models.ArInvoice{}, err
	}
	number, err := core.NextFinancialDocumentNumber(ctx, prop, "credit_notes")
	if err != nil {
		return models.ArInvoice{}, err
	}
	note := models.ArInvoice{
		PropertyID: prop.ID, CompanyID: invoice.CompanyID, CreditForInvoiceID: &invoice.ID, Type: models.ArCreditNote,
		Number: number, IssuedOn: prop.BusinessDate, Amount: amount.Neg().Round(2), Reason: &reason,
		Status: models.ArInvoiceSettled, CreatedBy: actor.ID,
	}
	if err := model.Create(ctx, &note); err != nil {
		return note, err
	}
	if err := syncArInvoiceStatusTx(ctx, invoice, balance.Sub(amount)); err != nil {
		return note, err
	}
	return note, logArDocument(ctx, actor, note, "ar_invoice.credit_note_issued")
}

func arCreditTotal(ctx context.Context, invoice models.ArInvoice) (numeric.Decimal, error) {
	return db.SelectOne[numeric.Decimal](ctx, `select coalesce(sum(amount), 0.00) from ar_invoices
		where property_id = ? and credit_for_invoice_id = ? and status <> 'void'`, invoice.PropertyID, invoice.ID)
}

func syncArInvoiceStatusTx(ctx context.Context, invoice models.ArInvoice, balance numeric.Decimal) error {
	status := models.ArInvoiceOpen
	if balance.IsZero() {
		status = models.ArInvoiceSettled
	}
	if invoice.Status == status {
		return nil
	}
	return setArInvoiceStatusTx(ctx, invoice, status)
}

func lockArInvoice(ctx context.Context, propertyID, invoiceID int64) (models.ArInvoice, error) {
	return db.SelectOne[models.ArInvoice](ctx, "select * from ar_invoices where property_id = ? and id = ? for update", propertyID, invoiceID)
}

func setArInvoiceStatusTx(ctx context.Context, invoice models.ArInvoice, status models.ArInvoiceStatus) error {
	if !invoice.Status.CanTransitionTo(status, invoice.Type) {
		return ErrArInvoiceNotVoidable
	}
	_, err := db.Exec(ctx, "update ar_invoices set status = ?, updated_at = now() where property_id = ? and id = ?", status, invoice.PropertyID, invoice.ID)
	return err
}
