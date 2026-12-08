package ledger

import (
	"context"
	"errors"
	"strings"
	"unicode/utf8"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions/core"
	"app/models"
)

var (
	ErrOldSystemCompanyUnavailable = errors.New("Choose an active company.")
	ErrOldInvoiceDate              = errors.New("The old invoice must be issued before the go-live date.")
	ErrOldInvoiceDue               = errors.New("The due date must be on or after the issue date.")
	ErrOldInvoiceNumber            = errors.New("Enter the old invoice number using at most 60 characters.")
	ErrOldInvoiceNumberTaken       = errors.New("An invoice already uses this number.")
	ErrOldCreditDate               = errors.New("The old credit must be received before the go-live date.")
	ErrOldSystemReason             = errors.New("Enter a reason.")
	ErrOldSystemMethodUnavailable  = errors.New("The Old system payment method is unavailable for this property.")
)

type OldSystemInvoiceInput struct {
	Number   string
	IssuedOn date.Date
	DueOn    date.Date
	Amount   string
	Reason   string
}

func AddOldSystemInvoice(ctx context.Context, prop *models.Property, actor *models.User, companyID int64, input OldSystemInvoiceInput) (models.ArInvoice, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (models.ArInvoice, error) {
		status, err := lockArCompany(ctx, prop.ID, companyID)
		if err != nil {
			return models.ArInvoice{}, err
		}
		goLive, err := oldSystemPostingDate(ctx, prop, status)
		if err != nil {
			return models.ArInvoice{}, err
		}
		return insertOldSystemInvoice(ctx, prop.ID, companyID, actor, goLive, input)
	})
}

func insertOldSystemInvoice(ctx context.Context, propertyID, companyID int64, actor *models.User, goLive date.Date, input OldSystemInvoiceInput) (models.ArInvoice, error) {
	number, reason := strings.TrimSpace(input.Number), strings.TrimSpace(input.Reason)
	switch {
	case input.IssuedOn.IsZero() || !input.IssuedOn.Before(goLive):
		return models.ArInvoice{}, ErrOldInvoiceDate
	case input.DueOn.IsZero() || input.DueOn.Before(input.IssuedOn):
		return models.ArInvoice{}, ErrOldInvoiceDue
	case number == "" || utf8.RuneCountInString(number) > 60:
		return models.ArInvoice{}, ErrOldInvoiceNumber
	case reason == "":
		return models.ArInvoice{}, ErrOldSystemReason
	}
	amount, err := parseOldSystemAmount(input.Amount)
	if err != nil {
		return models.ArInvoice{}, err
	}
	invoice, err := db.SelectOne[models.ArInvoice](ctx, `
		insert into ar_invoices (property_id, company_id, type, number, issued_on, due_on, amount, reason, status, migrated, created_by)
		values (?, ?, ?, ?, ?, ?, ?, ?, ?, true, ?)
		on conflict (property_id, type, number) where status <> 'void' do nothing
		returning *`, propertyID, companyID, models.ArInvoiceSale, number, input.IssuedOn, input.DueOn, amount, reason, models.ArInvoiceOpen, actor.ID)
	if db.IsNotFound(err) {
		return models.ArInvoice{}, ErrOldInvoiceNumberTaken
	}
	if err != nil {
		return models.ArInvoice{}, err
	}
	return invoice, core.LogActivity(ctx, &propertyID, actor, "city_ledger.old_invoice_added", "company", companyID, map[string]any{
		"ar_invoice_id": invoice.ID, "number": invoice.Number, "amount": invoice.Amount.String(),
		"issued_on": invoice.IssuedOn, "due_on": invoice.DueOn, "reason": reason,
	})
}

type OldSystemCreditInput struct {
	Reference      string
	ReceivedOn     date.Date
	Amount         string
	Reason         string
	IdempotencyKey string
}

func AddOldSystemCredit(ctx context.Context, prop *models.Property, actor *models.User, companyID int64, input OldSystemCreditInput) (ArPaymentResult, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (ArPaymentResult, error) {
		status, err := lockArCompany(ctx, prop.ID, companyID)
		if err != nil {
			return ArPaymentResult{}, err
		}
		key, existing, err := arPaymentRequest(ctx, prop.ID, companyID, input.IdempotencyKey)
		if err != nil {
			return ArPaymentResult{}, err
		}
		if existing != nil {
			if existing.ReceiptNumber != nil {
				return ArPaymentResult{}, ErrArPaymentKeyInUse
			}
			return ArPaymentResult{Payment: *existing, Replayed: true}, nil
		}
		goLive, err := oldSystemPostingDate(ctx, prop, status)
		if err != nil {
			return ArPaymentResult{}, err
		}
		input.IdempotencyKey = key
		return insertOldSystemCredit(ctx, prop, actor, companyID, goLive, input)
	})
}

func insertOldSystemCredit(ctx context.Context, prop *models.Property, actor *models.User, companyID int64, goLive date.Date, input OldSystemCreditInput) (ArPaymentResult, error) {
	reference, reason := trimmedArPaymentText(input.Reference), trimmedArPaymentText(input.Reason)
	switch {
	case input.ReceivedOn.IsZero() || !input.ReceivedOn.Before(goLive):
		return ArPaymentResult{}, ErrOldCreditDate
	case reference == nil:
		return ArPaymentResult{}, ErrArPaymentReferenceRequired
	case utf8.RuneCountInString(*reference) > 100:
		return ArPaymentResult{}, ErrArPaymentReferenceTooLong
	case reason == nil:
		return ArPaymentResult{}, ErrOldSystemReason
	}
	amount, err := parseOldSystemAmount(input.Amount)
	if err != nil {
		return ArPaymentResult{}, err
	}
	methodID, err := db.SelectOne[int64](ctx, `select m.id from payment_methods m
		join transaction_codes c on c.property_id = m.property_id and c.id = m.transaction_code_id
		where m.property_id = ? and m.type = ? and c.system_key = 'old_system_payment' and c.active and c.kind = ?
		for share of m, c`, prop.ID, models.MethodOldSystem, models.TransactionPayment)
	if db.IsNotFound(err) {
		return ArPaymentResult{}, ErrOldSystemMethodUnavailable
	}
	if err != nil {
		return ArPaymentResult{}, err
	}
	payment := models.ArPayment{
		PropertyID: prop.ID, CompanyID: companyID, PaymentMethodID: methodID, Amount: amount,
		ReceivedOn: input.ReceivedOn, Reference: reference, Notes: reason, IdempotencyKey: input.IdempotencyKey, ReceivedBy: actor.ID,
	}
	if err := model.Create(ctx, &payment); err != nil {
		return ArPaymentResult{}, err
	}
	return ArPaymentResult{Payment: payment}, logArPayment(ctx, actor, payment, "city_ledger.old_credit_added", map[string]any{
		"reference": *reference, "amount": amount.String(), "received_on": payment.ReceivedOn, "reason": *reason,
	})
}

func oldSystemPostingDate(ctx context.Context, prop *models.Property, status models.CompanyStatus) (date.Date, error) {
	goLive, open, err := MigrationWindowInfo(ctx, prop)
	if err != nil {
		return date.Date{}, err
	}
	if !open {
		return date.Date{}, ErrMigrationWindowClosed
	}
	if status != models.CompanyActive {
		return date.Date{}, ErrOldSystemCompanyUnavailable
	}
	return goLive, ensureArBusinessDate(ctx, prop)
}

func parseOldSystemAmount(raw string) (numeric.Decimal, error) {
	amount, err := parseArAmount(raw)
	if err != nil || amount.Cmp(numeric.MustParse("9999999999.99")) > 0 {
		return numeric.Decimal{}, ErrAmountInvalid
	}
	return amount, nil
}
