package einvoice

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"go.laravel.com/cache"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions/core"
	"app/integrations/myinvois"
	"app/models"
)

type documentProcess struct {
	row         models.EInvoiceSubmission
	gateway     myinvois.Gateway
	credentials myinvois.Credentials
	token       string
}

func Process(ctx context.Context, propertyID, id int64, refresh bool) error {
	return withDocument(ctx, propertyID, id, func(ctx context.Context, state documentProcess) error {
		switch state.row.Status {
		case models.EInvoicePreparing:
			return submitPrepared(ctx, state)
		case models.EInvoiceSubmitted:
			return refreshState(ctx, state)
		case models.EInvoiceValid:
			if refresh {
				return refreshState(ctx, state)
			}
		}
		return nil
	})
}

func withDocument(ctx context.Context, propertyID, id int64, action func(context.Context, documentProcess) error) error {
	lock := cache.Lock(fmt.Sprintf("einvoice:%d:%d", propertyID, id), 2*time.Minute)
	ok, err := lock.Acquire(ctx)
	if err != nil || !ok {
		return err
	}
	defer lock.Release(context.WithoutCancel(ctx))
	row, err := Find(ctx, propertyID, id)
	if err != nil {
		return err
	}
	p, err := model.Find[models.Property](ctx, propertyID)
	if err != nil {
		return err
	}
	active, err := Enabled(ctx, &p)
	if err != nil || !active || row.Status == models.EInvoiceRejected || row.Status == models.EInvoiceCancelled {
		return err
	}
	settings, err := Settings(ctx, propertyID)
	if err != nil || !settings.Enabled {
		return err
	}
	gateway, credentials, err := provider(ctx, settings, row.Sandbox)
	if err != nil {
		return err
	}
	token, err := gateway.Login(ctx, credentials)
	if err != nil {
		return flagLoginError(ctx, row, err)
	}
	return action(ctx, documentProcess{row, gateway, credentials, token})
}

func flagLoginError(ctx context.Context, row models.EInvoiceSubmission, err error) error {
	msg := "MyInvois login failed. Check the saved credentials and try again."
	logErr := core.LogActivity(ctx, &row.PropertyID, nil, "einvoice.login_failed", "e_invoice_submission", row.ID, nil)
	return errors.Join(err, setMessage(ctx, row, msg), logErr)
}

func submitPrepared(ctx context.Context, p documentProcess) error {
	snap, err := getSnapshot(ctx, p.row)
	if err != nil {
		return err
	}
	if p.row.SentAt != nil {
		return recoverSubmission(ctx, p, snap)
	}
	if _, err := db.Exec(ctx, "update e_invoice_submissions set sent_at = ?, status_message = null where property_id = ? and id = ?",
		date.Now(ctx), p.row.PropertyID, p.row.ID); err != nil {
		return err
	}
	sent, err := p.gateway.Submit(ctx, p.credentials, p.token, p.row.Number, snap.Document)
	switch {
	case sent.Rejected:
		return reject(ctx, p.row, "MyInvois rejected the submission "+sent.Code+". Check the supplier and buyer details.")
	case myinvois.Definitive(err):
		return reject(ctx, p.row, err.Error())
	case err != nil:
		return errors.Join(err, setMessage(ctx, p.row, "The submission response was lost. Waiting for MyInvois to confirm receipt."))
	}
	return recordAccepted(ctx, p.row, sent.UID, sent.UUID)
}

func recordAccepted(ctx context.Context, row models.EInvoiceSubmission, uid, uuid string) error {
	if err := db.Transaction(ctx, func(ctx context.Context) error {
		if _, err := db.Exec(ctx, `
            update e_invoice_submissions set status = 'submitted', submission_uid = ?, uuid = ?, status_message = null
            where property_id = ? and id = ? and status = 'preparing'
        `, uid, uuid, row.PropertyID, row.ID); err != nil {
			return err
		}
		return core.LogActivity(ctx, &row.PropertyID, nil, "einvoice.submitted", "e_invoice_submission", row.ID,
			map[string]any{"number": row.Number})
	}); err != nil {
		return err
	}
	return ErrOperationPending
}

func recoverSubmission(ctx context.Context, p documentProcess, snap invoiceSnapshot) error {
	doc, err := p.gateway.Find(ctx, p.credentials, p.token, p.row.Number, snap.IssuedAt)
	if err != nil {
		return err
	}
	if doc.UUID != "" {
		return recordStatus(ctx, p.row, doc)
	}
	if date.Now(ctx).Sub(*p.row.SentAt) < 10*time.Minute {
		return ErrOperationPending
	}
	return reject(ctx, p.row, "MyInvois returned no record after reconciliation. You can prepare a new submission.")
}

func refreshState(ctx context.Context, p documentProcess) error {
	if p.row.UUID == nil {
		return ErrOperationPending
	}
	doc, err := p.gateway.Status(ctx, p.credentials, p.token, deref(p.row.SubmissionUID), *p.row.UUID)
	if err != nil {
		return err
	}
	return recordStatus(ctx, p.row, doc)
}

func recordStatus(ctx context.Context, row models.EInvoiceSubmission, doc myinvois.DocumentStatus) error {
	status := models.EInvoiceSubmitted
	switch strings.ToLower(doc.Status) {
	case "valid":
		status = models.EInvoiceValid
	case "invalid":
		return reject(ctx, row, "MyInvois could not validate this document. Review the supplier and buyer details in MyInvois.")
	case "cancelled":
		status = models.EInvoiceCancelled
	case "submitted":
	default:
		return ErrOperationPending
	}
	err := db.Transaction(ctx, func(ctx context.Context) error {
		if _, err := db.Exec(ctx, `
            update e_invoice_submissions set status = ?, uuid = coalesce(nullif(?, ''), uuid),
                submission_uid = coalesce(nullif(?, ''), submission_uid), long_id = coalesce(nullif(?, ''), long_id),
                validated_at = coalesce(?, validated_at), cancelled_at = coalesce(?, cancelled_at), status_message = null
            where property_id = ? and id = ? and status in ('preparing','submitted','valid')
        `, status, doc.UUID, doc.SubmissionUID, doc.LongID, doc.ValidatedAt, doc.CancelledAt, row.PropertyID, row.ID); err != nil {
			return err
		}
		if status == row.Status {
			return nil
		}
		return core.LogActivity(ctx, &row.PropertyID, nil, "einvoice."+string(status), "e_invoice_submission", row.ID, nil)
	})
	if err == nil && status == models.EInvoiceSubmitted {
		return ErrOperationPending
	}
	return err
}

func reject(ctx context.Context, row models.EInvoiceSubmission, message string) error {
	if err := db.Transaction(ctx, func(ctx context.Context) error {
		if _, err := db.Exec(ctx, "update e_invoice_submissions set status = 'rejected', status_message = ? where property_id = ? and id = ?",
			message, row.PropertyID, row.ID); err != nil {
			return err
		}
		return core.LogActivity(ctx, &row.PropertyID, nil, "einvoice.rejected", "e_invoice_submission", row.ID, nil)
	}); err != nil {
		return err
	}
	if prop, err := model.Find[models.Property](ctx, row.PropertyID); err == nil {
		_ = core.NotifyEInvoiceRejected(ctx, &prop, row, message)
	}
	return nil
}

func setMessage(ctx context.Context, row models.EInvoiceSubmission, message string) error {
	_, err := db.Exec(ctx, "update e_invoice_submissions set status_message = ? where property_id = ? and id = ?",
		message, row.PropertyID, row.ID)
	return err
}
