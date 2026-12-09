package ledger

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions/access"
	"app/actions/core"
	"app/models"
)

var (
	ErrAmountInvalid      = errors.New("amount must be greater than 0.00 with at most 2 decimal places")
	ErrReceivedOnInFuture = errors.New("received date cannot be after the property's current business date")
	ErrPurposeInvalid     = errors.New("payment purpose is invalid")
	ErrMethodNotAvailable = errors.New("payment method is not available for this property")
	ErrReferenceRequired  = errors.New("this payment method requires a reference")
)

type RecordPaymentInput struct {
	verifiedProof   bool
	PaymentMethodID *int64
	Purpose         models.PaymentPurpose
	Amount          numeric.Decimal
	ReceivedOn      *date.Date
	ServiceDate     *date.Date
	ManualBatchID   *int64
	Reference       *string
	Notes           *string
	IdempotencyKey  string
}

type PaymentQuoteResult struct {
	BillAmount     numeric.Decimal
	Surcharge      numeric.Decimal
	SurchargeTax   numeric.Decimal
	TotalToCollect numeric.Decimal
	TaxResult      access.TaxResult
}

type PaymentResult struct {
	Folio                models.Folio
	Payment              models.Payment
	Line                 models.FolioLine
	PendingGatewayRefund *models.GatewayRefund
	Replayed             bool
}

func RecordCashPayment(ctx context.Context, prop *models.Property, actor *models.User, stayID int64, input RecordPaymentInput) (PaymentResult, error) {
	return RecordPayment(ctx, prop, actor, stayID, input)
}

func QuotePayment(ctx context.Context, prop *models.Property, method *models.PaymentMethodConfig, amount numeric.Decimal) (PaymentQuoteResult, error) {
	if amount.Sign() <= 0 || !amount.Equal(amount.Round(2)) {
		return PaymentQuoteResult{}, ErrAmountInvalid
	}
	bill := amount.Round(2)
	zero := numeric.MustParse("0.00")
	if method == nil || method.Type == models.MethodOtaCollected || method.SurchargeType == models.SurchargeNone {
		return PaymentQuoteResult{BillAmount: bill, Surcharge: zero, SurchargeTax: zero, TotalToCollect: bill}, nil
	}

	var fee numeric.Decimal
	switch method.SurchargeType {
	case models.SurchargeFixed:
		fee = method.SurchargeValue.Round(2)
	case models.SurchargePercent:
		fee = bill.Mul(method.SurchargeValue).Div(numeric.FromInt(100), 2).Round(2)
	default:
		fee = zero
	}
	if fee.Sign() <= 0 {
		return PaymentQuoteResult{BillAmount: bill, Surcharge: zero, SurchargeTax: zero, TotalToCollect: bill}, nil
	}

	taxes, err := surchargeTaxes(ctx, prop.ID, method)
	if err != nil {
		return PaymentQuoteResult{}, err
	}
	taxRes, err := access.CalculateTaxes(fee, 1, taxes)
	if err != nil {
		return PaymentQuoteResult{}, err
	}

	surchargeTax := taxRes.Gross.Sub(fee).Round(2)
	total := bill.Add(taxRes.Gross).Round(2)
	return PaymentQuoteResult{
		BillAmount: bill, Surcharge: fee, SurchargeTax: surchargeTax, TotalToCollect: total, TaxResult: taxRes,
	}, nil
}

func RecordPayment(ctx context.Context, prop *models.Property, actor *models.User, stayID int64, input RecordPaymentInput) (PaymentResult, error) {
	if err := validatePaymentInput(prop, input); err != nil {
		return PaymentResult{}, err
	}

	receivedOn := prop.BusinessDate
	if input.ReceivedOn != nil && !input.ReceivedOn.IsZero() {
		receivedOn = *input.ReceivedOn
	}

	res, err := db.TransactionValue(ctx, func(ctx context.Context) (PaymentResult, error) {
		if err := EnsureBusinessDateOpen(ctx, prop.ID, prop.BusinessDate); err != nil {
			return PaymentResult{}, err
		}
		stay, err := LockStay(ctx, prop.ID, stayID)
		if err != nil {
			return PaymentResult{}, err
		}

		lineKey := "payment:" + strings.TrimSpace(input.IdempotencyKey)
		if replayed, ok, err := FindRecordedPayment(ctx, prop.ID, stay.ID, lineKey); err != nil || ok {
			return replayed, err
		}

		methodCfg, methodKind, methodLabel, err := resolvePaymentMethod(ctx, prop.ID, input)
		if err != nil {
			return PaymentResult{}, err
		}
		quote, err := QuotePayment(ctx, prop, methodCfg, input.Amount)
		if err != nil {
			return PaymentResult{}, err
		}

		folio, err := FindOrCreateFolio(ctx, prop, &stay)
		if err != nil {
			return PaymentResult{}, err
		}
		if folio.Status != models.FolioOpen {
			return PaymentResult{}, ErrFolioNotOpen
		}

		return WritePaymentLedger(ctx, prop, actor, folio, stay.ID, methodCfg, methodKind, methodLabel, quote, input, receivedOn, lineKey)
	})
	if err != nil {
		return PaymentResult{}, err
	}
	if !res.Replayed {
		key := fmt.Sprintf("payment_receipt:%d", res.Payment.ID)
		_, _ = QueueGuestEmail(ctx, prop, actor, stayID, models.EmailReceipt, GuestEmailOptions{
			Amount:         prop.Currency + " " + res.Payment.Amount.Round(2).String(),
			IdempotencyKey: &key,
			SkipIfNoEmail:  true,
		})
	}
	return res, nil
}

func resolvePaymentMethod(ctx context.Context, propertyID int64, input RecordPaymentInput) (*models.PaymentMethodConfig, models.PaymentMethod, string, error) {
	if input.PaymentMethodID == nil {
		return nil, models.PaymentCash, models.PaymentCash.Label(), nil
	}

	cfg, err := model.Query[models.PaymentMethodConfig]().
		WhereEq("id", *input.PaymentMethodID).
		WhereEq("property_id", propertyID).
		WhereEq("active", true).
		First(ctx)
	if db.IsNotFound(err) {
		return nil, "", "", ErrMethodNotAvailable
	}
	if err != nil {
		return nil, "", "", err
	}
	if cfg.Type == models.MethodDirectBill || cfg.Type == models.MethodOldSystem {
		return nil, "", "", ErrMethodNotAvailable
	}
	if cfg.RequiresReference && !input.verifiedProof && core.TrimOptional(input.Reference) == nil {
		return nil, "", "", ErrReferenceRequired
	}
	return &cfg, models.PaymentMethod(cfg.Type), cfg.Name, nil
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

func FindRecordedPayment(ctx context.Context, propertyID, stayID int64, lineKey string) (PaymentResult, bool, error) {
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

func WritePaymentLedger(
	ctx context.Context,
	prop *models.Property,
	actor *models.User,
	folio models.Folio,
	stayID int64,
	methodCfg *models.PaymentMethodConfig,
	methodKind models.PaymentMethod,
	methodLabel string,
	quote PaymentQuoteResult,
	input RecordPaymentInput,
	receivedOn date.Date,
	lineKey string,
) (PaymentResult, error) {
	receiptNo, err := core.NextFinancialDocumentNumber(ctx, prop, "payments")
	if err != nil {
		return PaymentResult{}, err
	}

	var userID, methodID *int64
	if actor != nil {
		userID = new(actor.ID)
	}
	if methodCfg != nil {
		methodID = new(methodCfg.ID)
	}

	serviceDate := prop.BusinessDate
	if input.ServiceDate != nil && !input.ServiceDate.IsZero() {
		serviceDate = *input.ServiceDate
	}

	sourceType, sourceID := paymentSurchargeSource(folio, stayID)
	surchargeLineID, err := writeSurchargeLines(ctx, prop, userID, folio.ID, sourceType, sourceID, methodCfg, quote, lineKey, serviceDate, input.ManualBatchID)
	if err != nil {
		return PaymentResult{}, err
	}

	collected := quote.TotalToCollect.Round(2)
	line := models.FolioLine{
		FolioID: folio.ID, Kind: models.TransactionPayment, Description: methodLabel,
		Quantity: 1, UnitAmount: collected, Amount: collected.Neg().Round(2),
		PostingDate: prop.BusinessDate, ServiceDate: serviceDate,
		ManualBatchID: input.ManualBatchID, IdempotencyKey: lineKey, UserID: userID,
	}
	if err := model.Create(ctx, &line); err != nil {
		return PaymentResult{}, err
	}

	payment := models.Payment{
		PropertyID: prop.ID, FolioID: folio.ID, PaymentMethodID: methodID,
		Method: methodKind, Purpose: input.Purpose, Status: models.PaymentCompleted,
		Amount: collected, Reference: core.TrimOptional(input.Reference), Notes: core.TrimOptional(input.Notes),
		ReceivedOn: receivedOn, ReceiptNumber: &receiptNo, FolioLineID: line.ID,
		SurchargeLineID: surchargeLineID, ReceivedBy: userID, ReceivedAt: date.Now(ctx),
	}
	if err := model.Create(ctx, &payment); err != nil {
		return PaymentResult{}, err
	}

	if err := recordPaymentWebhook(ctx, prop, folio, payment, models.WebhookPaymentReceived); err != nil {
		return PaymentResult{}, err
	}
	err = core.LogActivity(ctx, new(prop.ID), actor, "payment.recorded", "payment", payment.ID, map[string]any{
		"receipt_number": receiptNo, "method": string(methodKind), "amount": collected.String(),
	})
	return PaymentResult{Folio: folio, Payment: payment, Line: line}, err
}

func paymentSurchargeSource(folio models.Folio, stayID int64) (string, int64) {
	if folio.EventID != nil {
		return "event", *folio.EventID
	}
	return "stay", stayID
}

func writeSurchargeLines(
	ctx context.Context,
	prop *models.Property,
	userID *int64,
	folioID int64,
	sourceType string,
	sourceID int64,
	methodCfg *models.PaymentMethodConfig,
	quote PaymentQuoteResult,
	lineKey string,
	serviceDate date.Date,
	manualBatchID *int64,
) (*int64, error) {
	if quote.Surcharge.Sign() <= 0 {
		return nil, nil
	}
	surchargeKey := lineKey + ":surcharge"
	var itemID *int64
	desc := "Payment surcharge"
	if methodCfg != nil {
		itemID = methodCfg.SurchargeChargeItemID
		desc = methodCfg.Name + " surcharge"
	}

	charge := models.FolioLine{
		FolioID: folioID, ChargeItemID: itemID, Kind: models.TransactionCharge,
		Description: desc, Quantity: 1, UnitAmount: quote.Surcharge.Round(2),
		Amount: quote.TaxResult.Net.Round(2), PostingDate: prop.BusinessDate, ServiceDate: serviceDate,
		SourceType: &sourceType, SourceID: new(sourceID), ManualBatchID: manualBatchID, IdempotencyKey: surchargeKey, UserID: userID,
	}
	if err := model.Create(ctx, &charge); err != nil {
		return nil, err
	}

	for _, comp := range quote.TaxResult.Taxes {
		taxLine := models.FolioLine{
			FolioID: folioID, TaxID: new(comp.TaxID), Kind: models.TransactionTax, Description: comp.Name,
			Quantity: 1, UnitAmount: comp.Amount.Round(2), Amount: comp.Amount.Round(2),
			PostingDate: prop.BusinessDate, ServiceDate: serviceDate,
			ParentLineID: new(charge.ID), ManualBatchID: manualBatchID, IdempotencyKey: fmt.Sprintf("%s:tax:%d", surchargeKey, comp.TaxID), UserID: userID,
		}
		if err := model.Create(ctx, &taxLine); err != nil {
			return nil, err
		}
	}
	return new(charge.ID), nil
}

// surchargeTaxes follows the method's surcharge charge item, or the FEE code when it has none.
func surchargeTaxes(ctx context.Context, propertyID int64, method *models.PaymentMethodConfig) ([]models.Tax, error) {
	if method.SurchargeChargeItemID == nil {
		return ItemTaxes(ctx, propertyID, nil)
	}
	item, err := model.Query[models.ChargeItem]().WhereEq("property_id", propertyID).WhereEq("id", *method.SurchargeChargeItemID).First(ctx)
	if err != nil {
		return nil, err
	}
	return ItemTaxes(ctx, propertyID, &item)
}
