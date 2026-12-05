package einvoice

import (
	"context"
	"fmt"

	"go.laravel.com/db"
	"go.laravel.com/numeric"

	"app/models"
)

func PrepareCredit(ctx context.Context, p *models.Property, actor *models.User, originalID int64,
	amount numeric.Decimal, refunded bool, requestKey string) (models.EInvoiceSubmission, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (models.EInvoiceSubmission, error) {
		if err := lockPropertyTx(ctx, p.ID); err != nil {
			return models.EInvoiceSubmission{}, err
		}
		original, err := lockSubmissionTx(ctx, p.ID, originalID)
		if err != nil {
			return original, err
		}
		return prepareCreditTx(ctx, p, actor, original, amount, refunded, requestKey)
	})
}

func prepareCreditTx(ctx context.Context, p *models.Property, actor *models.User, original models.EInvoiceSubmission,
	amount numeric.Decimal, refunded bool, requestKey string) (models.EInvoiceSubmission, error) {
	key := fmt.Sprintf("note:%d:%s", original.ID, requestKey)
	existing, err := byKey(ctx, p.ID, key)
	if err != nil || existing.ID != 0 {
		return existing, err
	}
	if original.Status != models.EInvoiceValid || original.UUID == nil || original.OriginalID != nil ||
		(original.CancelKey != nil && !original.CancelFailed) {
		return models.EInvoiceSubmission{}, ErrNothingToCredit
	}
	settings, err := submissionSettings(ctx, p)
	if err != nil {
		return models.EInvoiceSubmission{}, err
	}
	if settings.Sandbox != original.Sandbox {
		return models.EInvoiceSubmission{}, ErrUnavailable
	}
	snapshot, err := getSnapshot(ctx, original)
	if err != nil {
		return models.EInvoiceSubmission{}, err
	}
	notes, err := creditedLines(ctx, p.ID, original.ID)
	if err != nil {
		return models.EInvoiceSubmission{}, err
	}
	kind, label := models.EInvoiceCredit, "Credit for "+original.Number
	if refunded {
		kind, label = models.EInvoiceRefund, "Refund for "+original.Number
	}
	snapshot.Lines, err = noteLines(amount, snapshot.Lines, notes, label)
	if err != nil {
		return models.EInvoiceSubmission{}, err
	}
	return createSubmissionTx(ctx, p, settings, actor, models.EInvoiceSubmission{
		OriginalID: &original.ID, Kind: kind, IdempotencyKey: key,
	}, invoiceSpec{Kind: kind, Currency: p.Currency, OriginalUUID: *original.UUID, OriginalNumber: original.Number}, snapshot)
}

func creditedLines(ctx context.Context, propertyID, originalID int64) ([][]saleLine, error) {
	rows, err := db.Select[models.EInvoiceSubmission](ctx, `
        select * from e_invoice_submissions where property_id = ? and original_id = ?
        and status in ('preparing','submitted','valid') order by id
    `, propertyID, originalID)
	if err != nil {
		return nil, err
	}
	notes := make([][]saleLine, len(rows))
	for i, row := range rows {
		snap, err := getSnapshot(ctx, row)
		if err != nil {
			return nil, err
		}
		notes[i] = snap.Lines
	}
	return notes, nil
}

func lockSubmissionTx(ctx context.Context, propertyID, id int64) (models.EInvoiceSubmission, error) {
	return db.SelectOne[models.EInvoiceSubmission](ctx, `
        select * from e_invoice_submissions where property_id = ? and id = ? for update
    `, propertyID, id)
}
