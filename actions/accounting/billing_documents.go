package accounting

import (
	"context"
	"errors"

	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/integrations/bukku"
	"app/models"
)

func (s *billingSync) prepareDocument(ctx context.Context, target billingTarget) (models.AccountingDocument, error) {
	if target.invoiceID == nil && target.paymentID == nil {
		return models.AccountingDocument{}, nil
	}
	row, err := db.SelectOne[models.AccountingDocument](ctx, `
		select * from accounting_documents where property_id = ? and provider = ? and idempotency_key = ?
	`, s.property.ID, billingProvider, target.key())
	if db.IsNotFound(err) {
		if !target.wanted {
			return models.AccountingDocument{}, nil
		}
		row, err = s.newDocument(ctx, target)
	}
	if err != nil {
		return models.AccountingDocument{}, err
	}
	if row.Status == models.AccountingDocumentVoided && !target.wanted {
		return models.AccountingDocument{}, nil
	}
	if row.CompanyDigest != nil && *row.CompanyDigest != s.digest {
		return models.AccountingDocument{}, s.failDocument(ctx, row, errBillingDestination, false)
	}
	if row.SentAt != nil && row.ExternalID == nil {
		row, err = s.recoverDocument(ctx, target, row)
		if err != nil || row.ID == 0 {
			return models.AccountingDocument{}, err
		}
	}
	return s.prepareKnownDocument(ctx, target, row)
}

func (s *billingSync) prepareKnownDocument(ctx context.Context, target billingTarget, row models.AccountingDocument) (models.AccountingDocument, error) {
	empty := models.AccountingDocument{}
	if row.ExternalID != nil {
		replace := target.kind == models.AccountingReceipt && (row.PayloadHash == nil || *row.PayloadHash != target.hash(s.property.Currency))
		if target.wanted && !replace && row.VoidRequestedAt == nil {
			if row.Status == models.AccountingDocumentFailed {
				return empty, s.savePushedDocument(ctx, row, *row.ExternalID)
			}
			return empty, nil
		}
		if target.wanted && row.VoidRequestedAt == nil {
			if _, err := s.accountID(ctx, target); err != nil {
				return empty, s.failDocument(ctx, row, err, false)
			}
		}
		if ok, err := s.voidDocument(ctx, row); !ok || err != nil {
			return empty, err
		}
	} else if !target.wanted {
		return empty, s.saveVoidedDocument(ctx, row)
	}
	if !target.wanted {
		return empty, nil
	}
	return row, nil
}

func (s *billingSync) createDocument(ctx context.Context, target billingTarget, row models.AccountingDocument) error {
	account, err := s.accountID(ctx, target)
	if err != nil {
		return s.failDocument(ctx, row, err, false)
	}
	customer, err := s.customer(ctx, target.companyID)
	if err != nil {
		var issue billingIssue
		if !errors.As(err, &issue) && !errors.Is(err, errBillingDestination) && !errors.Is(err, errBillingCustomerUnconfirmed) {
			return err
		}
		return s.failDocument(ctx, row, err, false)
	}
	ref, err := target.reference(customer)
	if err != nil {
		return s.failDocument(ctx, row, err, false)
	}
	if err := s.markDocumentSent(ctx, row, target.hash(s.property.Currency)); err != nil {
		return err
	}
	external, err := s.gateway.CreateSale(ctx, s.credentials, target.kind, target.sale(ref, s.property.Currency, account))
	if err != nil {
		return s.failDocument(ctx, row, safeBillingError(err), bukku.Definitive(err))
	}
	if err := s.savePushedDocument(ctx, row, external); err != nil {
		return err
	}
	s.result.Changed++
	return nil
}

func (s *billingSync) recoverDocument(ctx context.Context, target billingTarget, row models.AccountingDocument) (models.AccountingDocument, error) {
	customer, err := s.existingCustomer(ctx, target.companyID)
	if err != nil {
		return models.AccountingDocument{}, err
	}
	if customer.ExternalID == nil || customer.CompanyDigest != s.digest {
		return models.AccountingDocument{}, s.failDocument(ctx, row, errBillingUnconfirmed, false)
	}
	ref, err := target.reference(*customer.ExternalID)
	if err != nil {
		return models.AccountingDocument{}, s.failDocument(ctx, row, err, false)
	}
	external, err := s.gateway.FindSale(ctx, s.credentials, target.kind, ref)
	if err != nil || external == "" {
		return models.AccountingDocument{}, s.failDocument(ctx, row, errBillingUnconfirmed, false)
	}
	if err := s.savePushedDocument(ctx, row, external); err != nil {
		return models.AccountingDocument{}, err
	}
	s.result.Changed++
	row.Status, row.ExternalID = models.AccountingDocumentPushed, &external
	return row, nil
}

func (s *billingSync) voidDocument(ctx context.Context, row models.AccountingDocument) (bool, error) {
	_, err := db.SelectOne[int64](ctx, `
		update accounting_documents set void_requested_at = coalesce(void_requested_at, ?), updated_at = ?
		where property_id = ? and id = ? and exists (
			select 1 from accounting_connections where property_id = ? and push_company_billing and enabled and updated_at = ?)
		returning id
	`, date.Now(ctx), date.Now(ctx), row.PropertyID, row.ID, s.property.ID, s.connection.UpdatedAt)
	if db.IsNotFound(err) {
		return false, errBillingDestination
	}
	if err != nil {
		return false, err
	}
	if err := s.gateway.VoidSale(ctx, s.credentials, row.Kind, *row.ExternalID); err != nil {
		return false, s.failDocument(ctx, row, safeBillingError(err), false)
	}
	if err := s.saveVoidedDocument(ctx, row); err != nil {
		return false, err
	}
	s.result.Changed++
	return true, nil
}
