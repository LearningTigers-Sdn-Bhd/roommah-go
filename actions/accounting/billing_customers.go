package accounting

import (
	"context"
	"fmt"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/integrations/bukku"
	"app/models"
)

type billingCustomerResult struct {
	id  string
	err error
}

func (s *billingSync) customer(ctx context.Context, companyID int64) (string, error) {
	if previous, ok := s.customers[companyID]; ok {
		return previous.id, previous.err
	}
	id, err := s.ensureCustomer(ctx, companyID)
	s.customers[companyID] = billingCustomerResult{id, err}
	return id, err
}

func (s *billingSync) existingCustomer(ctx context.Context, companyID int64) (models.AccountingCustomer, error) {
	return model.Query[models.AccountingCustomer]().WhereEq("property_id", s.property.ID).
		WhereEq("company_id", companyID).WhereEq("provider", billingProvider).First(ctx)
}

func (s *billingSync) ensureCustomer(ctx context.Context, companyID int64) (string, error) {
	row, err := s.existingCustomer(ctx, companyID)
	if err != nil && !db.IsNotFound(err) {
		return "", err
	}
	if row.ID != 0 && row.CompanyDigest != s.digest && (row.SentAt != nil || row.ExternalID != nil) {
		return "", errBillingDestination
	}
	if row.ExternalID != nil {
		return *row.ExternalID, nil
	}
	code := fmt.Sprintf("RMH-%d", companyID)
	if row.SentAt != nil {
		return s.recoverCustomer(ctx, companyID, code)
	}
	company, err := model.Query[models.Company]().WhereEq("property_id", s.property.ID).Find(ctx, companyID)
	if err != nil {
		return "", err
	}
	if len(code) > 15 {
		return "", billingIssue("This Roommah customer code exceeds Bukku's 15-character limit.")
	}
	if err := s.markCustomerSent(ctx, companyID); err != nil {
		return "", err
	}
	external, err := s.gateway.CreateCustomer(ctx, s.credentials, billingCustomer(company, code))
	if err == nil {
		return s.saveCustomer(ctx, companyID, external)
	}
	if !bukku.Definitive(err) {
		return "", safeBillingError(err)
	}
	_, clearErr := db.Exec(ctx, `
		update accounting_customers set sent_at = null, updated_at = ?
		where property_id = ? and company_id = ? and provider = ?
	`, date.Now(ctx), s.property.ID, companyID, billingProvider)
	if clearErr != nil {
		return "", clearErr
	}
	return "", safeBillingError(err)
}

func (s *billingSync) markCustomerSent(ctx context.Context, companyID int64) error {
	now := date.Now(ctx)
	_, err := db.SelectOne[int64](ctx, `
		insert into accounting_customers (property_id, company_id, provider, company_digest, sent_at, updated_at)
		select property_id, ?, ?, ?, ?, ? from accounting_connections
		where property_id = ? and push_company_billing and enabled and updated_at = ?
		on conflict (company_id, provider) do update set
			sent_at = excluded.sent_at, company_digest = excluded.company_digest, updated_at = excluded.updated_at
		where accounting_customers.property_id = excluded.property_id and accounting_customers.sent_at is null
			and accounting_customers.external_id is null
		returning id
	`, companyID, billingProvider, s.digest, now, now, s.property.ID, s.connection.UpdatedAt)
	if db.IsNotFound(err) {
		return errBillingDestination
	}
	return err
}

func (s *billingSync) recoverCustomer(ctx context.Context, companyID int64, code string) (string, error) {
	external, err := s.gateway.FindCustomer(ctx, s.credentials, code)
	if err != nil || external == "" {
		return "", errBillingCustomerUnconfirmed
	}
	return s.saveCustomer(ctx, companyID, external)
}

func (s *billingSync) saveCustomer(ctx context.Context, companyID int64, external string) (string, error) {
	_, err := db.Exec(ctx, `
		update accounting_customers set external_id = ?, updated_at = ?
		where property_id = ? and company_id = ? and provider = ? and company_digest = ?
	`, external, date.Now(ctx), s.property.ID, companyID, billingProvider, s.digest)
	return external, err
}

func billingCustomer(company models.Company, code string) bukku.Customer {
	customer := bukku.Customer{Code: code, Name: billingDescription(company.Name),
		Entity: "MALAYSIAN_COMPANY", Types: []string{"customer"}}
	if company.BillingCountryCode != nil && *company.BillingCountryCode != "" && !strings.EqualFold(*company.BillingCountryCode, "MY") {
		customer.Entity = "FOREIGN_COMPANY"
	}
	if company.ContactEmail != nil && *company.ContactEmail != "" {
		customer.Emails = []string{*company.ContactEmail}
	}
	if company.ContactPhone != nil {
		phone := strings.NewReplacer("+", "", " ", "", "-", "", "(", "", ")", "").Replace(*company.ContactPhone)
		if phone != "" && len(phone) <= 20 && strings.Trim(phone, "0123456789") == "" {
			customer.Phones = []string{phone}
		}
	}
	return customer
}
