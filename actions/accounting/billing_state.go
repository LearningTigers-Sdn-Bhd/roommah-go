package accounting

import (
	"context"
	"errors"

	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/integrations/bukku"
	"app/models"
)

type billingIssue string

func (e billingIssue) Error() string { return string(e) }

func safeBillingError(err error) billingIssue {
	var apiErr *bukku.APIError
	if errors.As(err, &apiErr) {
		return billingIssue(apiErr.Error())
	}
	return billingIssue("Bukku could not complete the company billing operation.")
}

func (s *billingSync) newDocument(ctx context.Context, target billingTarget) (models.AccountingDocument, error) {
	return db.SelectOne[models.AccountingDocument](ctx, `
		insert into accounting_documents (property_id, provider, ar_invoice_id, ar_payment_id, kind, idempotency_key, status)
		values (?, ?, ?, ?, ?, ?, 'pending') returning *
	`, s.property.ID, billingProvider, target.invoiceID, target.paymentID, target.kind, target.key())
}

func (s *billingSync) markDocumentSent(ctx context.Context, row models.AccountingDocument, hash string) error {
	now := date.Now(ctx)
	_, err := db.SelectOne[int64](ctx, `
		update accounting_documents
		set status = 'pending', sent_at = ?, company_digest = ?, payload_hash = ?, error = null, updated_at = ?
		where property_id = ? and id = ? and sent_at is null and external_id is null and exists (
			select 1 from accounting_connections where property_id = ? and push_company_billing and enabled and updated_at = ?)
		returning id
	`, now, s.digest, hash, now, row.PropertyID, row.ID, s.property.ID, s.connection.UpdatedAt)
	if db.IsNotFound(err) {
		return errBillingDestination
	}
	return err
}

func (s *billingSync) savePushedDocument(ctx context.Context, row models.AccountingDocument, external string) error {
	now := date.Now(ctx)
	_, err := db.Exec(ctx, `
		update accounting_documents set status = 'pushed', external_id = ?, error = null, updated_at = ?,
			attempts = attempts + 1, pushed_at = ?, voided_at = null
		where property_id = ? and id = ?
	`, external, now, now, row.PropertyID, row.ID)
	return err
}

func (s *billingSync) saveVoidedDocument(ctx context.Context, row models.AccountingDocument) error {
	now := date.Now(ctx)
	_, err := db.Exec(ctx, `
		update accounting_documents set status = 'voided', external_id = null, sent_at = null, void_requested_at = null,
			error = null, voided_at = ?, updated_at = ?, attempts = attempts + 1
		where property_id = ? and id = ?
	`, now, now, row.PropertyID, row.ID)
	return err
}

func (s *billingSync) failDocument(ctx context.Context, row models.AccountingDocument, cause error, definitive bool) error {
	_, err := db.Exec(ctx, `
		update accounting_documents set status = 'failed', error = ?, attempts = attempts + 1, updated_at = ?,
			sent_at = case when ? then null else sent_at end,
			company_digest = case when ? and pushed_at is null then null else company_digest end
		where property_id = ? and id = ?
	`, cause.Error(), date.Now(ctx), definitive, definitive, row.PropertyID, row.ID)
	if err == nil {
		s.result.Failed++
	}
	return err
}
