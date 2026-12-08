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
	ErrArPaymentMethodUnavailable = errors.New("Choose an active payment method for this property.")
	ErrArPaymentReferenceRequired = errors.New("Enter a reference for this payment method.")
	ErrArPaymentReferenceTooLong  = errors.New("Use at most 100 characters for the payment reference.")
	ErrArPaymentDateInFuture      = errors.New("The received date must be on or before the current business date.")
	ErrArPaymentKeyInvalid        = errors.New("Enter a payment request key of at most 120 characters.")
	ErrArPaymentKeyInUse          = errors.New("This payment request key belongs to another company.")
)

type ArPaymentInput struct {
	PaymentMethodID int64
	Amount          string
	ReceivedOn      date.Date
	Reference       string
	Notes           string
	IdempotencyKey  string
	Allocate        bool
}

type ArPaymentResult struct {
	Payment     models.ArPayment
	Allocations []models.ArAllocation
	Replayed    bool
}

func RecordArPayment(ctx context.Context, prop *models.Property, actor *models.User, companyID int64, input ArPaymentInput) (ArPaymentResult, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (ArPaymentResult, error) {
		if _, err := db.SelectOne[int64](ctx, "select id from companies where property_id = ? and id = ? for update", prop.ID, companyID); err != nil {
			return ArPaymentResult{}, err
		}
		key := strings.TrimSpace(input.IdempotencyKey)
		if key == "" || utf8.RuneCountInString(key) > 120 {
			return ArPaymentResult{}, ErrArPaymentKeyInvalid
		}
		// A property-wide key can be submitted concurrently for different companies.
		if _, err := db.Exec(ctx, "select pg_advisory_xact_lock(hashtextextended(?, ?))", "ar-payment:"+key, prop.ID); err != nil {
			return ArPaymentResult{}, err
		}
		existing, err := db.SelectOne[models.ArPayment](ctx, "select * from ar_payments where property_id = ? and idempotency_key = ?", prop.ID, key)
		if err == nil {
			if existing.CompanyID != companyID {
				return ArPaymentResult{}, ErrArPaymentKeyInUse
			}
			return ArPaymentResult{Payment: existing, Replayed: true}, nil
		}
		if !db.IsNotFound(err) {
			return ArPaymentResult{}, err
		}
		input.IdempotencyKey = key
		return recordArPaymentTx(ctx, prop, actor, companyID, input)
	})
}

func recordArPaymentTx(ctx context.Context, prop *models.Property, actor *models.User, companyID int64, input ArPaymentInput) (ArPaymentResult, error) {
	payment, err := prepareArPayment(ctx, prop, actor, companyID, input)
	if err != nil {
		return ArPaymentResult{}, err
	}
	number, err := core.NextFinancialDocumentNumber(ctx, prop, "payments")
	if err != nil {
		return ArPaymentResult{}, err
	}
	payment.ReceiptNumber = &number
	if err := model.Create(ctx, &payment); err != nil {
		return ArPaymentResult{}, err
	}
	if err := logArPayment(ctx, actor, payment, "ar_payment.recorded", map[string]any{
		"payment_method_id": payment.PaymentMethodID, "amount": payment.Amount.String(), "received_on": payment.ReceivedOn,
	}); err != nil {
		return ArPaymentResult{}, err
	}
	result := ArPaymentResult{Payment: payment}
	if input.Allocate {
		result.Allocations, err = autoAllocateArPaymentTx(ctx, actor, payment)
	}
	return result, err
}

func prepareArPayment(ctx context.Context, prop *models.Property, actor *models.User, companyID int64, input ArPaymentInput) (models.ArPayment, error) {
	if err := ensureArBusinessDate(ctx, prop); err != nil {
		return models.ArPayment{}, err
	}
	method, err := db.SelectOne[models.PaymentMethodConfig](ctx, `select * from payment_methods
		where property_id = ? and id = ? and active for share`, prop.ID, input.PaymentMethodID)
	if db.IsNotFound(err) || (err == nil && !method.Type.AddableByStaff()) {
		return models.ArPayment{}, ErrArPaymentMethodUnavailable
	}
	if err != nil {
		return models.ArPayment{}, err
	}
	amount, err := parseArAmount(input.Amount)
	if err != nil || amount.Cmp(numeric.MustParse("9999999999.99")) > 0 {
		return models.ArPayment{}, ErrAmountInvalid
	}
	reference := trimmedArPaymentText(input.Reference)
	if method.RequiresReference && reference == nil {
		return models.ArPayment{}, ErrArPaymentReferenceRequired
	}
	if reference != nil && utf8.RuneCountInString(*reference) > 100 {
		return models.ArPayment{}, ErrArPaymentReferenceTooLong
	}
	receivedOn := input.ReceivedOn
	if receivedOn.IsZero() {
		receivedOn = prop.BusinessDate
	}
	if receivedOn.After(prop.BusinessDate) {
		return models.ArPayment{}, ErrArPaymentDateInFuture
	}
	return models.ArPayment{
		PropertyID: prop.ID, CompanyID: companyID, PaymentMethodID: method.ID,
		Amount: amount, ReceivedOn: receivedOn, Reference: reference, Notes: trimmedArPaymentText(input.Notes),
		IdempotencyKey: input.IdempotencyKey, ReceivedBy: actor.ID,
	}, nil
}

func trimmedArPaymentText(raw string) *string {
	value := strings.TrimSpace(raw)
	if value == "" {
		return nil
	}
	return &value
}

func logArPayment(ctx context.Context, actor *models.User, payment models.ArPayment, event string, data map[string]any) error {
	data["ar_payment_id"] = payment.ID
	data["receipt_number"] = payment.ReceiptNumber
	if err := core.LogActivity(ctx, &payment.PropertyID, actor, event, "company", payment.CompanyID, data); err != nil {
		return err
	}
	return queueCompanyBillingAfterCommit(ctx, payment.PropertyID)
}
