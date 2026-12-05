package einvoice

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/actions/core"
	"app/integrations/myinvois"
	"app/models"
)

func ReserveCancellation(ctx context.Context, p *models.Property, actor *models.User, id int64, reason string) error {
	reason = strings.TrimSpace(reason)
	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := lockPropertyTx(ctx, p.ID); err != nil {
			return err
		}
		row, err := lockSubmissionTx(ctx, p.ID, id)
		if err != nil {
			return err
		}
		if row.Status == models.EInvoiceCancelled || (row.CancelKey != nil && !row.CancelFailed) {
			return nil
		}
		if reason == "" || len(reason) > 300 || !CanCancel(ctx, row) {
			return ErrNothingToCancel
		}
		settings, err := submissionSettings(ctx, p)
		if err != nil {
			return err
		}
		if settings.Sandbox != row.Sandbox {
			return ErrUnavailable
		}
		return reserveCancellationTx(ctx, row, actor, reason)
	})
}

func reserveCancellationTx(ctx context.Context, row models.EInvoiceSubmission, actor *models.User, reason string) error {
	hasNotes, err := db.SelectOne[bool](ctx, `
        select exists (select 1 from e_invoice_submissions
           where property_id = ? and original_id = ? and status in ('preparing','submitted','valid'))
    `, row.PropertyID, row.ID)
	if err != nil {
		return err
	}
	if hasNotes {
		return ErrNothingToCancel
	}
	if _, err := db.Exec(ctx, `
        update e_invoice_submissions set cancel_key = ?, cancel_reason = ?, cancel_actor_id = ?, cancel_failed = false
        where property_id = ? and id = ?
    `, fmt.Sprintf("cancel:%d", row.ID), reason, actor.ID, row.PropertyID, row.ID); err != nil {
		return err
	}
	return core.LogActivity(ctx, &row.PropertyID, actor, "einvoice.cancellation_queued", "e_invoice_submission", row.ID, nil)
}

func CanCancel(ctx context.Context, row models.EInvoiceSubmission) bool {
	return row.Status == models.EInvoiceValid && row.UUID != nil &&
		row.ValidatedAt != nil && date.Now(ctx).Before(row.ValidatedAt.Add(72*time.Hour))
}

func Cancel(ctx context.Context, propertyID, id int64) error {
	return withDocument(ctx, propertyID, id, func(ctx context.Context, process documentProcess) error {
		row := process.row
		if row.CancelKey == nil || row.CancelFailed || row.Status != models.EInvoiceValid {
			return nil
		}
		doc, err := process.gateway.Status(ctx, process.credentials, process.token, "", deref(row.UUID))
		if err != nil {
			return err
		}
		if strings.EqualFold(doc.Status, "cancelled") {
			return recordStatus(ctx, row, doc)
		}
		if !CanCancel(ctx, row) {
			return failCancellation(ctx, row, ErrNothingToCancel)
		}
		err = process.gateway.Cancel(ctx, process.credentials, process.token, *row.UUID, deref(row.CancelReason))
		if err == nil {
			doc.Status, doc.CancelledAt = "Cancelled", new(date.Now(ctx))
			return recordStatus(ctx, row, doc)
		}
		if myinvois.Definitive(err) {
			return reconcileCancellation(ctx, process, err)
		}
		return errors.Join(err, setMessage(ctx, row, "Waiting for MyInvois to confirm cancellation."))
	})
}

func reconcileCancellation(ctx context.Context, p documentProcess, refusal error) error {
	doc, err := p.gateway.Status(ctx, p.credentials, p.token, "", deref(p.row.UUID))
	if err != nil {
		return err
	}
	if strings.EqualFold(doc.Status, "cancelled") {
		return recordStatus(ctx, p.row, doc)
	}
	return failCancellation(ctx, p.row, refusal)
}

func failCancellation(ctx context.Context, s models.EInvoiceSubmission, err error) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if _, saveErr := db.Exec(ctx, "update e_invoice_submissions set cancel_failed = true, status_message = ? where property_id = ? and id = ?",
			err.Error(), s.PropertyID, s.ID); saveErr != nil {
			return saveErr
		}
		return core.LogActivity(ctx, &s.PropertyID, nil, "einvoice.cancellation_failed", "e_invoice_submission", s.ID, nil)
	})
}
