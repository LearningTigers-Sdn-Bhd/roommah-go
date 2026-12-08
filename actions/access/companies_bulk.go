package access

import (
	"context"
	"fmt"
	"net/mail"
	"strconv"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"

	"app/actions/core"
	"app/models"
)

const MaxCompanyBulkRows = 200

type CompanyBulkRow struct {
	PortalEmail            string `json:"portal_email"`
	PortalCancelCutoffDays string `json:"portal_cancel_cutoff_days"`
	Name                   string `json:"name"`
	Type                   string `json:"type"`
	Market                 string `json:"market"`
	ContactEmail           string `json:"contact_email"`
	ContactPhone           string `json:"contact_phone"`
	CreditLimit            string `json:"credit_limit"`
	PaymentTermsDays       string `json:"payment_terms_days"`
	DirectBillEnabled      bool   `json:"direct_bill_enabled"`
	BRN                    string `json:"brn"`
	TIN                    string `json:"tin"`
	SSTRegistrationNumber  string `json:"sst_registration_number"`
	BillingAddressLine1    string `json:"billing_address_line1"`
	BillingAddressLine2    string `json:"billing_address_line2"`
	BillingCity            string `json:"billing_city"`
	BillingPostalCode      string `json:"billing_postal_code"`
	BillingStateCode       string `json:"billing_state_code"`
	BillingCountryCode     string `json:"billing_country_code"`
}

type InvalidCompanyRows struct {
	Fields validation.Errors
}

func (e *InvalidCompanyRows) Error() string {
	return "check the highlighted company rows"
}

func BulkCreateCompanies(ctx context.Context, prop *models.Property, actor *models.User, rows []CompanyBulkRow) ([]models.Company, error) {
	created, err := BulkCreateCompaniesWithPortal(ctx, prop, actor, rows)
	if err != nil {
		return nil, err
	}
	companies := make([]models.Company, 0, len(created))
	for _, result := range created {
		companies = append(companies, result.Company)
	}
	return companies, nil
}

func BulkCreateCompaniesWithPortal(ctx context.Context, prop *models.Property, actor *models.User, rows []CompanyBulkRow) ([]CompanyCreated, error) {
	if len(rows) == 0 {
		return nil, invalidCompanyField("rows", "Add at least one company.")
	}
	if len(rows) > MaxCompanyBulkRows {
		return nil, invalidCompanyField("rows", fmt.Sprintf("Add at most %d companies at once.", MaxCompanyBulkRows))
	}
	return db.TransactionValue(ctx, func(ctx context.Context) ([]CompanyCreated, error) {
		existing, err := existingCompanyNamesTx(ctx, prop.ID)
		if err != nil {
			return nil, err
		}
		prepared, errs := prepareBulkCompanies(prop, rows, existing)
		if len(errs) > 0 {
			return nil, &InvalidCompanyRows{Fields: errs}
		}
		logins, err := prepareBulkPortalLogins(ctx, rows)
		if err != nil {
			return nil, err
		}
		created := make([]CompanyCreated, 0, len(prepared))
		for i, company := range prepared {
			saved, err := insertCompanyTx(ctx, prop.ID, actor, company)
			if err != nil {
				return nil, err
			}
			if logins[i].email == nil && logins[i].cutoff == nil {
				created = append(created, CompanyCreated{Company: saved})
				continue
			}
			credential, err := setCompanyPortalTx(ctx, prop, actor, &saved, logins[i].email, logins[i].cutoff)
			if err != nil {
				return nil, bulkCompanyPortalError(i, err)
			}
			created = append(created, CompanyCreated{Company: saved, Credential: credential})
		}
		return created, nil
	})
}

func invalidCompanyField(field, message string) *InvalidCompanyRows {
	var errs validation.Errors
	errs.Add(field, message)
	return &InvalidCompanyRows{Fields: errs}
}

func existingCompanyNamesTx(ctx context.Context, propertyID int64) (map[string]bool, error) {
	names, err := db.Select[string](ctx, "select lower(name) from companies where property_id = ?", propertyID)
	if err != nil {
		return nil, err
	}
	set := make(map[string]bool, len(names))
	for _, n := range names {
		set[n] = true
	}
	return set, nil
}

func prepareBulkCompanies(prop *models.Property, rows []CompanyBulkRow, existing map[string]bool) ([]models.Company, validation.Errors) {
	seen := make(map[string]bool, len(rows))
	var errs validation.Errors
	out := make([]models.Company, 0, len(rows))
	for i, row := range rows {
		out = append(out, validateBulkRow(prop, i, row, seen, existing, &errs))
	}
	return out, errs
}

func validateBulkRow(prop *models.Property, idx int, row CompanyBulkRow, seen, existing map[string]bool, errs *validation.Errors) models.Company {
	prefix := fmt.Sprintf("rows.%d.", idx)
	name := validateBulkName(prefix, row.Name, seen, existing, errs)
	cType, ok := models.ParseCompanyType(row.Type)
	if !ok {
		errs.Add(prefix+"type", ErrCompanyType.Error())
	}
	market := validateBulkMarket(prefix, row.Market, errs)
	email := validateBulkEmail(prefix, row.ContactEmail, errs)
	phone, err := core.NormalizePhone(prop.CountryCode, optOf(row.ContactPhone))
	if err != nil {
		errs.Add(prefix+"contact_phone", err.Error())
	}
	limit, err := ParseCreditLimit(optOf(row.CreditLimit))
	if err != nil {
		errs.Add(prefix+"credit_limit", err.Error())
	}
	terms := validateBulkTerms(prefix, row.PaymentTermsDays, errs)
	country, err := validateCountryCode(optOf(row.BillingCountryCode))
	if err != nil {
		errs.Add(prefix+"billing_country_code", err.Error())
	}
	return buildBulkCompanyModel(prop.ID, name, cType, market, email, phone, limit, terms, country, row)
}

func validateBulkName(prefix, raw string, seen, existing map[string]bool, errs *validation.Errors) string {
	name := strings.TrimSpace(raw)
	lower := strings.ToLower(name)
	switch {
	case name == "":
		errs.Add(prefix+"name", "Enter a name.")
	case len([]rune(name)) > 200:
		errs.Add(prefix+"name", "Name must be at most 200 characters.")
	case seen[lower]:
		errs.Add(prefix+"name", "This name is in the list twice.")
	case existing[lower]:
		errs.Add(prefix+"name", "Another company already uses this name.")
	default:
		seen[lower] = true
	}
	return name
}

func validateBulkMarket(prefix, raw string, errs *validation.Errors) *models.CompanyMarket {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return nil
	}
	parsed, ok := models.ParseCompanyMarket(trimmed)
	if !ok {
		errs.Add(prefix+"market", ErrCompanyMarket.Error())
		return nil
	}
	return &parsed
}

func validateBulkEmail(prefix, raw string, errs *validation.Errors) *string {
	trimmed := strings.ToLower(strings.TrimSpace(raw))
	if trimmed == "" {
		return nil
	}
	addr, err := mail.ParseAddress(trimmed)
	if err != nil || addr.Address != trimmed || len(trimmed) > 255 {
		errs.Add(prefix+"contact_email", "Enter a valid email address.")
		return nil
	}
	return &trimmed
}

func validateBulkTerms(prefix, raw string, errs *validation.Errors) *int {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return nil
	}
	days, err := strconv.Atoi(trimmed)
	if err != nil || days < 0 || days > 365 {
		errs.Add(prefix+"payment_terms_days", ErrCompanyPaymentTerms.Error())
		return nil
	}
	return &days
}

func buildBulkCompanyModel(propertyID int64, name string, cType models.CompanyType, market *models.CompanyMarket, email, phone *string, limit *numeric.Decimal, terms *int, country *string, row CompanyBulkRow) models.Company {
	return models.Company{
		PropertyID: propertyID, Name: name, Type: cType, Market: market,
		ContactEmail: email, ContactPhone: phone, Status: models.CompanyActive,
		DirectBillEnabled: row.DirectBillEnabled, PaymentScheduleEnabled: true,
		CreditLimit: limit, PaymentTermsDays: terms,
		BRN: core.TrimOptional(optOf(row.BRN)), TIN: core.TrimOptional(optOf(row.TIN)),
		SSTRegistrationNumber: core.TrimOptional(optOf(row.SSTRegistrationNumber)),
		BillingAddressLine1:   core.TrimOptional(optOf(row.BillingAddressLine1)),
		BillingAddressLine2:   core.TrimOptional(optOf(row.BillingAddressLine2)),
		BillingCity:           core.TrimOptional(optOf(row.BillingCity)),
		BillingPostalCode:     core.TrimOptional(optOf(row.BillingPostalCode)),
		BillingStateCode:      core.TrimOptional(optOf(row.BillingStateCode)),
		BillingCountryCode:    country,
	}
}

func optOf(s string) *string {
	if strings.TrimSpace(s) == "" {
		return nil
	}
	return &s
}
