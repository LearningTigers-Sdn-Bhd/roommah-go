package ledger

import (
	"context"
	"strings"

	"go.laravel.com/db"

	"app/actions/core"
	"app/models"
)

func RefundGroupPayment(ctx context.Context, prop *models.Property, actor *models.User, groupID, folioID, paymentID int64, input RefundPaymentInput) (PaymentResult, error) {
	if input.Amount.Sign() <= 0 || !input.Amount.Equal(input.Amount.Round(2)) {
		return PaymentResult{}, ErrAmountInvalid
	}
	return db.TransactionValue(ctx, func(ctx context.Context) (PaymentResult, error) {
		if err := core.RequireSupportMoneyCorrection(ctx, prop.ID); err != nil {
			return PaymentResult{}, err
		}
		if err := EnsureBusinessDateOpen(ctx, prop.ID, prop.BusinessDate); err != nil {
			return PaymentResult{}, err
		}
		orig, err := db.SelectOne[models.Payment](ctx, "select * from payments where property_id = ? and folio_id = ? and id = ? for update", prop.ID, folioID, paymentID)
		if err != nil {
			return PaymentResult{}, err
		}
		if orig.RefundOfID != nil || orig.Status != models.PaymentCompleted || orig.Method == models.PaymentOnline {
			return PaymentResult{}, ErrNotRefundable
		}
		folio, err := lockGroupFolio(ctx, prop.ID, groupID, folioID)
		if err != nil {
			return PaymentResult{}, err
		}
		key := "refund:" + strings.TrimSpace(input.IdempotencyKey)
		if replay, exists, err := recordedFolioPayment(ctx, prop.ID, folio, key); err != nil || exists {
			return replay, err
		}
		if folio.Status != models.FolioOpen {
			return PaymentResult{}, ErrFolioNotOpen
		}
		return refundOnFolioTx(ctx, prop, actor, folio, orig, input, key)
	})
}
