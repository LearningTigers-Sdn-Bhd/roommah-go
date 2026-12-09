package ledger

import (
	"context"
	"errors"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions/core"
	"app/models"
)

var (
	ErrNotRefundable           = errors.New("only a completed non-refund payment can be refunded")
	ErrRefundExceedsPayment    = errors.New("refund amount exceeds the remaining refundable amount")
	ErrOtherMethodNotAllowed   = errors.New("you can only refund to the original payment method")
	ErrRefundReasonRequired    = errors.New("a reason is required when refunding to another method")
	ErrRefundMethodMismatch    = errors.New("only a cash payment can be refunded in cash")
	ErrVoidHasRefund           = errors.New("this payment already has a refund and cannot be voided")
	ErrVoidNotSameDay          = errors.New("only a payment posted on the current business date can be voided")
	ErrOnlineRefundOnly        = errors.New("online payments can only be refunded through Curlec")
	ErrOnlinePaymentCannotVoid = errors.New("online payments cannot be voided; issue a refund through Curlec instead")
)

type RefundPaymentInput struct {
	Amount           numeric.Decimal
	TargetMethodID   *int64
	Reason           *string
	Reference        *string
	Notes            *string
	ServiceDate      *date.Date
	ManualBatchID    *int64
	IdempotencyKey   string
	AllowOtherMethod bool
	Void             bool
}

func VoidPayment(ctx context.Context, prop *models.Property, actor *models.User, stayID, paymentID int64, key string, notes *string) (PaymentResult, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (PaymentResult, error) {
		orig, err := lockPaymentForStay(ctx, prop.ID, stayID, paymentID)
		if err != nil {
			return PaymentResult{}, err
		}
		if orig.Method == models.PaymentOnline {
			return PaymentResult{}, ErrOnlinePaymentCannotVoid
		}
		return executeRefundTx(ctx, prop, actor, stayID, orig, RefundPaymentInput{
			Amount: orig.Amount, Notes: notes, IdempotencyKey: key, Void: true,
		})
	})
}

func RefundPayment(ctx context.Context, prop *models.Property, actor *models.User, stayID, paymentID int64, input RefundPaymentInput) (PaymentResult, error) {
	if input.Amount.Sign() <= 0 || !input.Amount.Equal(input.Amount.Round(2)) {
		return PaymentResult{}, ErrAmountInvalid
	}

	orig, err := findPaymentForStay(ctx, prop.ID, stayID, paymentID)
	if err != nil {
		return PaymentResult{}, err
	}
	if orig.Method == models.PaymentOnline {
		return requestOnlineRefund(ctx, prop, actor, stayID, paymentID, input)
	}

	return db.TransactionValue(ctx, func(ctx context.Context) (PaymentResult, error) {
		locked, err := lockPaymentForStay(ctx, prop.ID, stayID, paymentID)
		if err != nil {
			return PaymentResult{}, err
		}
		return executeRefundTx(ctx, prop, actor, stayID, locked, input)
	})
}

func executeRefundTx(
	ctx context.Context,
	prop *models.Property,
	actor *models.User,
	stayID int64,
	orig models.Payment,
	input RefundPaymentInput,
) (PaymentResult, error) {
	if err := core.RequireSupportMoneyCorrection(ctx, prop.ID); err != nil {
		return PaymentResult{}, err
	}
	if err := EnsureBusinessDateOpen(ctx, prop.ID, prop.BusinessDate); err != nil {
		return PaymentResult{}, err
	}
	if orig.RefundOfID != nil || orig.Status != models.PaymentCompleted {
		return PaymentResult{}, ErrNotRefundable
	}

	lineKey := "refund:" + strings.TrimSpace(input.IdempotencyKey)
	if replayed, ok, err := FindRecordedPayment(ctx, prop.ID, stayID, lineKey); err != nil || ok {
		return replayed, err
	}

	folio, err := lockActiveFolio(ctx, prop.ID, stayID)
	if err != nil {
		return PaymentResult{}, err
	}
	if folio.ID != orig.FolioID || folio.Status != models.FolioOpen {
		return PaymentResult{}, ErrFolioNotOpen
	}
	return refundOnFolioTx(ctx, prop, actor, folio, orig, input, lineKey)
}

func refundOnFolioTx(ctx context.Context, prop *models.Property, actor *models.User, folio models.Folio, orig models.Payment, input RefundPaymentInput, lineKey string) (PaymentResult, error) {
	refundedSoFar, err := db.SelectOne[numeric.Decimal](
		ctx, "select coalesce(sum(amount), 0) from payments where property_id = ? and refund_of_id = ?", prop.ID, orig.ID,
	)
	if err != nil {
		return PaymentResult{}, err
	}
	if input.Void {
		if err := validateSameDayVoid(ctx, prop, orig, refundedSoFar); err != nil {
			return PaymentResult{}, err
		}
	}
	remaining, err := RemainingRefundableAmountTx(ctx, orig)
	if err != nil {
		return PaymentResult{}, err
	}
	if input.Amount.Round(2).Cmp(remaining) > 0 {
		return PaymentResult{}, ErrRefundExceedsPayment
	}

	methodID, methodKind, reason, err := resolveRefundMethod(ctx, prop.ID, orig, input)
	if err != nil {
		return PaymentResult{}, err
	}

	return writeRefundLedger(ctx, prop, actor, folio, orig, methodID, methodKind, reason, input, lineKey)
}

func validateSameDayVoid(ctx context.Context, prop *models.Property, orig models.Payment, refunded numeric.Decimal) error {
	if refunded.Sign() > 0 {
		return ErrVoidHasRefund
	}
	line, err := model.Find[models.FolioLine](ctx, orig.FolioLineID)
	if err != nil {
		return err
	}
	if line.PostingDate != prop.BusinessDate {
		return ErrVoidNotSameDay
	}
	return nil
}

func resolveRefundMethod(
	ctx context.Context,
	propertyID int64,
	orig models.Payment,
	input RefundPaymentInput,
) (*int64, models.PaymentMethod, *string, error) {
	if input.TargetMethodID == nil || (orig.PaymentMethodID != nil && *input.TargetMethodID == *orig.PaymentMethodID) {
		return orig.PaymentMethodID, orig.Method, nil, nil
	}

	cfg, err := model.Query[models.PaymentMethodConfig]().
		WhereEq("id", *input.TargetMethodID).
		WhereEq("property_id", propertyID).
		WhereEq("active", true).
		First(ctx)
	if db.IsNotFound(err) || (err == nil && !cfg.Type.AddableByStaff()) {
		return nil, "", nil, ErrMethodNotAvailable
	}
	if err != nil {
		return nil, "", nil, err
	}
	if models.PaymentMethod(cfg.Type) == orig.Method && orig.PaymentMethodID == nil {
		return new(cfg.ID), models.PaymentMethod(cfg.Type), nil, nil
	}
	if !input.AllowOtherMethod {
		return nil, "", nil, ErrOtherMethodNotAllowed
	}
	reason := core.TrimOptional(input.Reason)
	if reason == nil {
		return nil, "", nil, ErrRefundReasonRequired
	}
	if cfg.Type == models.MethodCash && orig.Method != models.PaymentCash {
		return nil, "", nil, ErrRefundMethodMismatch
	}
	return new(cfg.ID), models.PaymentMethod(cfg.Type), reason, nil
}

func writeRefundLedger(
	ctx context.Context,
	prop *models.Property,
	actor *models.User,
	folio models.Folio,
	orig models.Payment,
	methodID *int64,
	methodKind models.PaymentMethod,
	reason *string,
	input RefundPaymentInput,
	lineKey string,
) (PaymentResult, error) {
	refundNo, err := core.NextFinancialDocumentNumber(ctx, prop, "refunds")
	if err != nil {
		return PaymentResult{}, err
	}

	var userID *int64
	if actor != nil {
		userID = new(actor.ID)
	}

	amt := input.Amount.Round(2)
	desc := "Refund"
	if input.Void {
		desc = "Void payment"
	}

	serviceDate := prop.BusinessDate
	if input.ServiceDate != nil && !input.ServiceDate.IsZero() {
		serviceDate = *input.ServiceDate
	}

	line := models.FolioLine{
		FolioID: folio.ID, Kind: models.TransactionRefund, Description: desc,
		Quantity: 1, UnitAmount: amt, Amount: amt,
		PostingDate: prop.BusinessDate, ServiceDate: serviceDate,
		ManualBatchID: input.ManualBatchID, IdempotencyKey: lineKey, UserID: userID,
	}
	if err := model.Create(ctx, &line); err != nil {
		return PaymentResult{}, err
	}

	refund := models.Payment{
		PropertyID: prop.ID, FolioID: folio.ID, PaymentMethodID: methodID,
		Method: methodKind, Purpose: orig.Purpose, Status: models.PaymentCompleted,
		Amount: amt, Reference: core.TrimOptional(input.Reference), Notes: core.TrimOptional(input.Notes),
		ReceivedOn: prop.BusinessDate, RefundOfID: new(orig.ID), RefundNumber: &refundNo,
		RefundReason: reason, Voided: input.Void, FolioLineID: line.ID,
		ReceivedBy: userID, ReceivedAt: date.Now(ctx),
	}
	if err := model.Create(ctx, &refund); err != nil {
		return PaymentResult{}, err
	}

	return PaymentResult{Folio: folio, Payment: refund, Line: line}, recordRefundEffects(ctx, prop, actor, folio, refund)
}

func recordRefundEffects(ctx context.Context, prop *models.Property, actor *models.User, folio models.Folio, refund models.Payment) error {
	activity, kind := "payment.refunded", models.SupportRefund
	if refund.Voided {
		activity, kind = "payment.voided", models.SupportPaymentVoid
	} else if err := recordPaymentWebhook(ctx, prop, folio, refund, models.WebhookPaymentRefunded); err != nil {
		return err
	}
	if err := core.LogActivity(ctx, new(prop.ID), actor, activity, "payment", refund.ID, map[string]any{
		"refund_number": refund.RefundNumber, "refund_of_id": refund.RefundOfID,
		"method": string(refund.Method), "amount": refund.Amount.String(), "reason": refund.RefundReason,
	}); err != nil {
		return err
	}
	return core.RecordSupportCorrection(ctx, prop, &folio, kind, refund.Amount)
}

func findPaymentForStay(ctx context.Context, propertyID, stayID, paymentID int64) (models.Payment, error) {
	return db.SelectOne[models.Payment](ctx, `
		select p.* from payments p
		join folios f on f.id = p.folio_id
		where p.id = ? and p.property_id = ? and f.stay_id = ?
	`, paymentID, propertyID, stayID)
}

func lockPaymentForStay(ctx context.Context, propertyID, stayID, paymentID int64) (models.Payment, error) {
	return db.SelectOne[models.Payment](ctx, `
		select p.* from payments p
		join folios f on f.id = p.folio_id
		where p.id = ? and p.property_id = ? and f.stay_id = ?
		for update of p
	`, paymentID, propertyID, stayID)
}
