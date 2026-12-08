package access

import (
	"context"
	"errors"
	"regexp"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions/core"
	"app/models"
)

var (
	ErrDuplicateCompany      = errors.New("Another company already uses this name.")
	ErrCompanyName           = errors.New("Enter a name.")
	ErrCompanyType           = errors.New("Choose a valid company type.")
	ErrCompanyMarket         = errors.New("Choose local or international.")
	ErrCompanyStatus         = errors.New("Select an active or suspended company status.")
	ErrCompanyCreditLimit    = errors.New("Enter a non-negative credit limit with at most two decimal places.")
	ErrCompanyPaymentTerms   = errors.New("Enter payment terms between 0 and 365 days.")
	ErrCompanyManagedBilling = errors.New("The company manages these details in the company portal.")
)

var moneyPattern = regexp.MustCompile(`^\d+(\.\d{1,2})?$`)

type CreateCompanyInput struct {
	Name               string
	Type               models.CompanyType
	Market             *models.CompanyMarket
	ContactEmail       *string
	ContactPhone       *string
	DirectBillEnabled  bool
	PaysCollectedTaxes bool
	CreditLimit        *numeric.Decimal
	PaymentTermsDays   *int
}

type CompanyDetailsInput struct {
	Name         string
	Type         models.CompanyType
	Market       *models.CompanyMarket
	ContactEmail *string
	ContactPhone *string
}

type CompanyCreditInput struct {
	DirectBillEnabled      bool
	PaysCollectedTaxes     bool
	CreditLimit            *numeric.Decimal
	PaymentTermsDays       *int
	PaymentScheduleEnabled *bool
	AgentDepositPercent    *int
	AgentDepositHours      *int
	AgentFullPaymentDays   *int
}

func ListCompanies(ctx context.Context, propertyID int64) ([]models.Company, error) {
	return db.Select[models.Company](ctx,
		"select * from companies where property_id = ? order by lower(name), id", propertyID)
}

func FindCompany(ctx context.Context, propertyID, companyID int64) (models.Company, error) {
	return model.Query[models.Company]().
		WhereEq("property_id", propertyID).
		WhereEq("id", companyID).
		First(ctx)
}

func CreateCompany(ctx context.Context, prop *models.Property, actor *models.User, input CreateCompanyInput) (models.Company, error) {
	company, err := buildNewCompany(prop, input)
	if err != nil {
		return models.Company{}, err
	}
	return db.TransactionValue(ctx, func(ctx context.Context) (models.Company, error) {
		return insertCompanyTx(ctx, prop.ID, actor, company)
	})
}

func UpdateCompanyDetails(ctx context.Context, prop *models.Property, actor *models.User, companyID int64, input CompanyDetailsInput) (models.Company, bool, error) {
	name, email, phone, err := validateDetailsInput(prop.CountryCode, input)
	if err != nil {
		return models.Company{}, false, err
	}
	var changed bool
	updated, err := db.TransactionValue(ctx, func(ctx context.Context) (models.Company, error) {
		company, err := lockCompanyTx(ctx, prop.ID, companyID)
		if err != nil {
			return models.Company{}, err
		}
		diff := newCompanyDiff()
		diff.setString("name", &company.Name, name)
		diff.setType("type", &company.Type, input.Type)
		diff.setMarket("market", &company.Market, input.Market)
		diff.setOptString("contact_email", &company.ContactEmail, email)
		diff.setOptString("contact_phone", &company.ContactPhone, phone)
		changed, err = saveCompanyDiffTx(ctx, prop.ID, actor, &company, diff)
		return company, err
	})
	return updated, changed, err
}

func UpdateCompanyCredit(ctx context.Context, prop *models.Property, actor *models.User, companyID int64, input CompanyCreditInput) (models.Company, bool, error) {
	if err := validateCreditInput(input); err != nil {
		return models.Company{}, false, err
	}
	var changed bool
	updated, err := db.TransactionValue(ctx, func(ctx context.Context) (models.Company, error) {
		company, err := lockCompanyTx(ctx, prop.ID, companyID)
		if err != nil {
			return models.Company{}, err
		}
		diff := newCompanyDiff()
		diff.setBool("direct_bill_enabled", &company.DirectBillEnabled, input.DirectBillEnabled)
		diff.setBool("pays_collected_taxes", &company.PaysCollectedTaxes, input.PaysCollectedTaxes)
		diff.setOptDecimal("credit_limit", &company.CreditLimit, input.CreditLimit)
		diff.setOptInt("payment_terms_days", &company.PaymentTermsDays, input.PaymentTermsDays)
		if input.PaymentScheduleEnabled != nil {
			diff.setBool("payment_schedule_enabled", &company.PaymentScheduleEnabled, *input.PaymentScheduleEnabled)
			diff.setOptInt("agent_deposit_percent", &company.AgentDepositPercent, input.AgentDepositPercent)
			diff.setOptInt("agent_deposit_hours", &company.AgentDepositHours, input.AgentDepositHours)
			diff.setOptInt("agent_full_payment_days", &company.AgentFullPaymentDays, input.AgentFullPaymentDays)
		}
		changed, err = saveCompanyDiffTx(ctx, prop.ID, actor, &company, diff)
		return company, err
	})
	return updated, changed, err
}

func SuspendCompany(ctx context.Context, prop *models.Property, actor *models.User, companyID int64) (models.Company, bool, error) {
	return transitionCompanyStatus(ctx, prop.ID, actor, companyID, models.CompanySuspended, "company.suspended")
}

func ReactivateCompany(ctx context.Context, prop *models.Property, actor *models.User, companyID int64) (models.Company, bool, error) {
	return transitionCompanyStatus(ctx, prop.ID, actor, companyID, models.CompanyActive, "company.reactivated")
}

func ParseCreditLimit(raw *string) (*numeric.Decimal, error) {
	trimmed := core.TrimOptional(raw)
	if trimmed == nil {
		return nil, nil
	}
	if !moneyPattern.MatchString(*trimmed) {
		return nil, ErrCompanyCreditLimit
	}
	d, err := numeric.Parse(*trimmed)
	if err != nil || d.Sign() < 0 {
		return nil, ErrCompanyCreditLimit
	}
	rounded := d.Round(2)
	return &rounded, nil
}

func transitionCompanyStatus(ctx context.Context, propertyID int64, actor *models.User, companyID int64, target models.CompanyStatus, event string) (models.Company, bool, error) {
	var changed bool
	company, err := db.TransactionValue(ctx, func(ctx context.Context) (models.Company, error) {
		locked, err := lockCompanyTx(ctx, propertyID, companyID)
		if err != nil {
			return models.Company{}, err
		}
		previous := locked.Status
		if !previous.CanTransitionTo(target) {
			return locked, nil
		}
		locked.Status = target
		if err := model.Save(ctx, &locked); err != nil {
			return models.Company{}, err
		}
		changed = true
		return locked, core.LogActivity(ctx, &propertyID, actor, event, "company", locked.ID, map[string]any{
			"from": string(previous), "to": string(target),
		})
	})
	return company, changed, err
}

func buildNewCompany(prop *models.Property, input CreateCompanyInput) (models.Company, error) {
	name, email, phone, err := validateDetailsInput(prop.CountryCode, CompanyDetailsInput{
		Name: input.Name, Type: input.Type, Market: input.Market, ContactEmail: input.ContactEmail, ContactPhone: input.ContactPhone,
	})
	if err != nil {
		return models.Company{}, err
	}
	if err := validateCreditLimitAndTerms(input.CreditLimit, input.PaymentTermsDays); err != nil {
		return models.Company{}, err
	}
	return models.Company{
		PropertyID: prop.ID, Name: name, Type: input.Type, Market: input.Market,
		ContactEmail: email, ContactPhone: phone, Status: models.CompanyActive,
		DirectBillEnabled: input.DirectBillEnabled, PaysCollectedTaxes: input.PaysCollectedTaxes,
		CreditLimit: roundOptionalDecimal(input.CreditLimit), PaymentTermsDays: input.PaymentTermsDays,
		PaymentScheduleEnabled: true,
	}, nil
}

func insertCompanyTx(ctx context.Context, propertyID int64, actor *models.User, company models.Company) (models.Company, error) {
	if err := model.Create(ctx, &company); err != nil {
		if db.IsUniqueViolation(err) {
			return models.Company{}, ErrDuplicateCompany
		}
		return models.Company{}, err
	}
	err := core.LogActivity(ctx, &propertyID, actor, "company.created", "company", company.ID, map[string]any{
		"name": company.Name, "type": string(company.Type),
	})
	return company, err
}

func lockCompanyTx(ctx context.Context, propertyID, companyID int64) (models.Company, error) {
	return db.SelectOne[models.Company](ctx, "select * from companies where property_id = ? and id = ? for update", propertyID, companyID)
}
