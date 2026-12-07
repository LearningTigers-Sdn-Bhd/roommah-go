package ledger

import (
	"context"
	"fmt"

	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions/core"
	"app/models"
)

func recordOldSystemDepositTx(ctx context.Context, prop *models.Property, actor *models.User, stay models.Stay, reference string, amount numeric.Decimal) error {
	if amount.IsZero() {
		return nil
	}
	if err := EnsureBusinessDateOpen(ctx, prop.ID, prop.BusinessDate); err != nil {
		return err
	}
	folio, err := FindOrCreateFolio(ctx, prop, &stay)
	if err != nil {
		return err
	}
	if folio.Status != models.FolioOpen {
		return ErrFolioNotOpen
	}
	var actorID *int64
	if actor != nil {
		actorID = &actor.ID
	}
	line := models.FolioLine{
		FolioID: folio.ID, Kind: models.TransactionPayment, Description: "Paid in old system · " + reference,
		Quantity: 1, UnitAmount: amount, Amount: amount.Neg(),
		PostingDate: prop.BusinessDate, ServiceDate: prop.BusinessDate, UserID: actorID,
		IdempotencyKey: fmt.Sprintf("old-system:arrival:%d", stay.ID),
	}
	if err := model.Create(ctx, &line); err != nil {
		return err
	}
	payment := models.Payment{
		PropertyID: prop.ID, FolioID: folio.ID, Method: models.PaymentOldSystem, Purpose: models.PurposeAdvance,
		Status: models.PaymentCompleted, Amount: amount, Reference: &reference, ReceivedOn: prop.BusinessDate,
		FolioLineID: line.ID, ReceivedAt: date.Now(ctx), ReceivedBy: actorID,
	}
	if err := model.Create(ctx, &payment); err != nil {
		return err
	}
	return core.LogActivity(ctx, &prop.ID, actor, "payment.old_system_recorded", "payment", payment.ID, map[string]any{
		"reference": reference, "amount": amount,
	})
}
