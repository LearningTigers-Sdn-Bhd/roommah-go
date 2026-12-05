package ledger

import (
	"context"

	"go.laravel.com/numeric"

	"app/actions/core"
	"app/models"
)

func PostCurlecStayPayment(ctx context.Context, prop *models.Property, stay models.Stay, amount numeric.Decimal, orderID, ref, key string) (PaymentResult, error) {
	if result, ok, err := FindRecordedPayment(ctx, prop.ID, stay.ID, key); err != nil || ok {
		return result, err
	}
	folio, err := FindOrCreateFolio(ctx, prop, &stay)
	if err != nil {
		return PaymentResult{}, err
	}
	quote := PaymentQuoteResult{BillAmount: amount, TotalToCollect: amount}
	return WritePaymentLedger(ctx, prop, nil, folio, stay.ID, nil, models.PaymentOnline, "Online (Curlec)", quote, RecordPaymentInput{
		Purpose: models.PurposeAdvance, Amount: amount, Reference: core.TrimOptional(&ref), IdempotencyKey: orderID,
	}, prop.BusinessDate, key)
}
