package access

import (
	"context"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions/core"
	"app/models"
)

type CompanyBillingInput struct {
	BRN                   *string
	TIN                   *string
	SSTRegistrationNumber *string
	BillingAddressLine1   *string
	BillingAddressLine2   *string
	BillingCity           *string
	BillingStateCode      *string
	BillingPostalCode     *string
	BillingCountryCode    *string
}

func UpdateCompanyBilling(ctx context.Context, prop *models.Property, actor *models.User, companyID int64, input CompanyBillingInput) (models.Company, bool, error) {
	country, err := validateCountryCode(input.BillingCountryCode)
	if err != nil {
		return models.Company{}, false, err
	}
	var changed bool
	updated, err := db.TransactionValue(ctx, func(ctx context.Context) (models.Company, error) {
		company, err := lockCompanyTx(ctx, prop.ID, companyID)
		if err != nil {
			return models.Company{}, err
		}
		if company.ProfileManagedByCompany {
			return company, ErrCompanyManagedBilling
		}
		diff := newCompanyDiff()
		applyCompanyBilling(&company, diff, input, country)
		changed, err = saveCompanyDiffTx(ctx, prop.ID, actor, &company, diff)
		return company, err
	})
	return updated, changed, err
}

func applyCompanyBilling(company *models.Company, diff *companyDiff, input CompanyBillingInput, country *string) {
	diff.setOptString("brn", &company.BRN, core.TrimOptional(input.BRN))
	diff.setOptString("tin", &company.TIN, core.TrimOptional(input.TIN))
	diff.setOptString("sst_registration_number", &company.SSTRegistrationNumber, core.TrimOptional(input.SSTRegistrationNumber))
	diff.setOptString("billing_address_line1", &company.BillingAddressLine1, core.TrimOptional(input.BillingAddressLine1))
	diff.setOptString("billing_address_line2", &company.BillingAddressLine2, core.TrimOptional(input.BillingAddressLine2))
	diff.setOptString("billing_city", &company.BillingCity, core.TrimOptional(input.BillingCity))
	diff.setOptString("billing_state_code", &company.BillingStateCode, core.TrimOptional(input.BillingStateCode))
	diff.setOptString("billing_postal_code", &company.BillingPostalCode, core.TrimOptional(input.BillingPostalCode))
	diff.setOptString("billing_country_code", &company.BillingCountryCode, country)
}

func validateDetailsInput(countryCode string, input CompanyDetailsInput) (string, *string, *string, error) {
	name := strings.TrimSpace(input.Name)
	if name == "" || len([]rune(name)) > 200 {
		return "", nil, nil, ErrCompanyName
	}
	if !input.Type.Valid() {
		return "", nil, nil, ErrCompanyType
	}
	if input.Market != nil && !input.Market.Valid() {
		return "", nil, nil, ErrCompanyMarket
	}
	phone, err := core.NormalizePhone(countryCode, input.ContactPhone)
	if err != nil {
		return "", nil, nil, err
	}
	return name, lowerOptional(input.ContactEmail), phone, nil
}

func validateCreditInput(input CompanyCreditInput) error {
	if err := validateCreditLimitAndTerms(input.CreditLimit, input.PaymentTermsDays); err != nil {
		return err
	}
	if input.PaymentScheduleEnabled != nil {
		settings := models.PropertySetting{AgentDepositPercent: 50, AgentDepositHours: 72, AgentFullPaymentDays: 30}
		check := models.Company{
			AgentDepositPercent:  input.AgentDepositPercent,
			AgentDepositHours:    input.AgentDepositHours,
			AgentFullPaymentDays: input.AgentFullPaymentDays,
		}
		if !core.EffectiveAgentPaymentTerms(settings, check).Valid() {
			return core.ErrAgentPaymentTerms
		}
	}
	return nil
}

func validateCreditLimitAndTerms(limit *numeric.Decimal, terms *int) error {
	if limit != nil && limit.Sign() < 0 {
		return ErrCompanyCreditLimit
	}
	if terms != nil && (*terms < 0 || *terms > 365) {
		return ErrCompanyPaymentTerms
	}
	return nil
}

func validateCountryCode(raw *string) (*string, error) {
	trimmed := core.TrimOptional(raw)
	if trimmed == nil {
		return nil, nil
	}
	code, ok := core.FindCountryCode(*trimmed)
	if !ok {
		return nil, core.ErrInvalidCountry
	}
	return &code, nil
}

func lowerOptional(s *string) *string {
	trimmed := core.TrimOptional(s)
	if trimmed == nil {
		return nil
	}
	lower := strings.ToLower(*trimmed)
	return &lower
}

func roundOptionalDecimal(d *numeric.Decimal) *numeric.Decimal {
	if d == nil {
		return nil
	}
	rounded := d.Round(2)
	return &rounded
}

type companyDiff struct {
	old  map[string]any
	next map[string]any
}

func newCompanyDiff() *companyDiff {
	return &companyDiff{old: map[string]any{}, next: map[string]any{}}
}

func (d *companyDiff) empty() bool {
	return len(d.next) == 0
}

func (d *companyDiff) setString(field string, dst *string, next string) {
	if *dst != next {
		d.old[field], d.next[field] = *dst, next
		*dst = next
	}
}

func (d *companyDiff) setOptString(field string, dst **string, next *string) {
	if optStringEqual(*dst, next) {
		return
	}
	d.old[field], d.next[field] = optStringValue(*dst), optStringValue(next)
	*dst = next
}

func (d *companyDiff) setType(field string, dst *models.CompanyType, next models.CompanyType) {
	if *dst != next {
		d.old[field], d.next[field] = string(*dst), string(next)
		*dst = next
	}
}

func (d *companyDiff) setMarket(field string, dst **models.CompanyMarket, next *models.CompanyMarket) {
	if (*dst == nil && next == nil) || (*dst != nil && next != nil && **dst == *next) {
		return
	}
	var oldVal, nextVal any
	if *dst != nil {
		oldVal = string(**dst)
	}
	if next != nil {
		nextVal = string(*next)
	}
	d.old[field], d.next[field] = oldVal, nextVal
	*dst = next
}

func (d *companyDiff) setBool(field string, dst *bool, next bool) {
	if *dst != next {
		d.old[field], d.next[field] = *dst, next
		*dst = next
	}
}

func (d *companyDiff) setOptInt(field string, dst **int, next *int) {
	if (*dst == nil && next == nil) || (*dst != nil && next != nil && **dst == *next) {
		return
	}
	var oldVal, nextVal any
	if *dst != nil {
		oldVal = **dst
	}
	if next != nil {
		nextVal = *next
	}
	d.old[field], d.next[field] = oldVal, nextVal
	*dst = next
}

func (d *companyDiff) setOptDecimal(field string, dst **numeric.Decimal, next *numeric.Decimal) {
	rounded := roundOptionalDecimal(next)
	if (*dst == nil && rounded == nil) || (*dst != nil && rounded != nil && (*dst).Cmp(*rounded) == 0) {
		return
	}
	var oldVal, nextVal any
	if *dst != nil {
		oldVal = (*dst).String()
	}
	if rounded != nil {
		nextVal = rounded.String()
	}
	d.old[field], d.next[field] = oldVal, nextVal
	*dst = rounded
}

func saveCompanyDiffTx(ctx context.Context, propertyID int64, actor *models.User, company *models.Company, diff *companyDiff) (bool, error) {
	if diff.empty() {
		return false, nil
	}
	if err := model.Save(ctx, company); err != nil {
		if db.IsUniqueViolation(err) {
			return false, ErrDuplicateCompany
		}
		return false, err
	}
	err := core.LogActivity(ctx, &propertyID, actor, "company.updated", "company", company.ID, map[string]any{
		"old": diff.old, "attributes": diff.next,
	})
	return true, err
}

func optStringEqual(a, b *string) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}

func optStringValue(s *string) any {
	if s == nil {
		return nil
	}
	return *s
}
