package actions

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/models"
)

var (
	ErrAmountInvalid      = errors.New("amount must be greater than 0.00 with at most 2 decimal places")
	ErrReceivedOnInFuture = errors.New("received date cannot be after the property's current business date")
	ErrPurposeInvalid     = errors.New("payment purpose is invalid")
)

type RecordPaymentInput struct {
	Purpose        models.PaymentPurpose
	Amount         numeric.Decimal
	ReceivedOn     *date.Date
	Reference      *string
	Notes          *string
	IdempotencyKey string
}

type PaymentResult struct {
	Folio    models.Folio
	Payment  models.Payment
	Line     models.FolioLine
	Replayed bool
}

func RecordCashPayment(ctx context.Context, prop *models.Property, actor *models.User, stayID int64, input RecordPaymentInput) (PaymentResult, error) {
	if err := validatePaymentInput(prop, input); err != nil {
		return PaymentResult{}, err
	}

	receivedOn := prop.BusinessDate
	if input.ReceivedOn != nil && !input.ReceivedOn.IsZero() {
		receivedOn = *input.ReceivedOn
	}

	return db.TransactionValue(ctx, func(ctx context.Context) (PaymentResult, error) {
		stay, err := lockStay(ctx, prop.ID, stayID)
		if err != nil {
			return PaymentResult{}, err
		}

		lineKey := "payment:" + strings.TrimSpace(input.IdempotencyKey)
		if replayed, ok, err := findRecordedPayment(ctx, prop.ID, stay.ID, lineKey); err != nil || ok {
			return replayed, err
		}

		folio, err := FindOrCreateFolio(ctx, prop, &stay)
		if err != nil {
			return PaymentResult{}, err
		}
		if folio.Status != models.FolioOpen {
			return PaymentResult{}, ErrFolioNotOpen
		}

		return writeCashPayment(ctx, prop, actor, folio, input, receivedOn, lineKey)
	})
}

func validatePaymentInput(prop *models.Property, input RecordPaymentInput) error {
	if input.Amount.Sign() <= 0 || !input.Amount.Equal(input.Amount.Round(2)) {
		return ErrAmountInvalid
	}
	if input.ReceivedOn != nil && !input.ReceivedOn.IsZero() && input.ReceivedOn.After(prop.BusinessDate) {
		return ErrReceivedOnInFuture
	}
	switch input.Purpose {
	case models.PurposeAdvance, models.PurposeSettlement, models.PurposeSecurityDeposit:
		return nil
	default:
		return ErrPurposeInvalid
	}
}

func findRecordedPayment(ctx context.Context, propertyID, stayID int64, lineKey string) (PaymentResult, bool, error) {
	line, err := model.Query[models.FolioLine]().WhereEq("idempotency_key", lineKey).First(ctx)
	if db.IsNotFound(err) {
		return PaymentResult{}, false, nil
	}
	if err != nil {
		return PaymentResult{}, false, err
	}

	folio, err := model.Query[models.Folio]().WhereEq("id", line.FolioID).WhereEq("property_id", propertyID).WhereEq("stay_id", stayID).First(ctx)
	if err != nil {
		return PaymentResult{}, false, err
	}

	payment, err := model.Query[models.Payment]().WhereEq("folio_line_id", line.ID).First(ctx)
	if err != nil {
		return PaymentResult{}, false, err
	}

	return PaymentResult{Folio: folio, Payment: payment, Line: line, Replayed: true}, true, nil
}

func writeCashPayment(
	ctx context.Context,
	prop *models.Property,
	actor *models.User,
	folio models.Folio,
	input RecordPaymentInput,
	receivedOn date.Date,
	lineKey string,
) (PaymentResult, error) {
	count, err := db.SelectOne[int64](ctx, "select count(*) from payments where property_id = ?", prop.ID)
	if err != nil {
		return PaymentResult{}, err
	}

	var userID *int64
	if actor != nil {
		userID = new(actor.ID)
	}

	amount := input.Amount.Round(2)
	line := models.FolioLine{
		FolioID:        folio.ID,
		Kind:           models.TransactionPayment,
		Description:    models.PaymentCash.Label(),
		Quantity:       1,
		UnitAmount:     amount,
		Amount:         amount.Neg().Round(2),
		PostingDate:    prop.BusinessDate,
		ServiceDate:    prop.BusinessDate,
		IdempotencyKey: lineKey,
		UserID:         userID,
	}
	if err := model.Create(ctx, &line); err != nil {
		return PaymentResult{}, err
	}

	payment := models.Payment{
		PropertyID:    prop.ID,
		FolioID:       folio.ID,
		Method:        models.PaymentCash,
		Purpose:       input.Purpose,
		Status:        models.PaymentCompleted,
		Amount:        amount,
		Reference:     trimOptional(input.Reference),
		Notes:         trimOptional(input.Notes),
		ReceivedOn:    receivedOn,
		ReceiptNumber: fmt.Sprintf("RCP-%s-%05d", prop.Code, count+1),
		FolioLineID:   line.ID,
		ReceivedBy:    userID,
		ReceivedAt:    date.Now(ctx),
	}
	if err := model.Create(ctx, &payment); err != nil {
		return PaymentResult{}, err
	}

	return PaymentResult{Folio: folio, Payment: payment, Line: line, Replayed: false}, nil
}

func trimOptional(s *string) *string {
	if s == nil {
		return nil
	}
	trimmed := strings.TrimSpace(*s)
	if trimmed == "" {
		return nil
	}
	return &trimmed
}
