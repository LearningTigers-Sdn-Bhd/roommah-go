package access

import (
	"context"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions/core"
	"app/models"
)

func SaveCompany(ctx context.Context, prop *models.Property, actor *models.User, id int64, input models.Company) error {
	if err := validateLegacyCompany(input); err != nil {
		return err
	}
	return db.Transaction(ctx, func(ctx context.Context) error {
		var company models.Company
		if id != 0 {
			saved, err := lockCompanyTx(ctx, prop.ID, id)
			if err != nil {
				return err
			}
			company = saved
		} else {
			company.Type = models.CompanyCorporate
		}
		assignLegacyCompany(&company, prop.ID, input)
		event := "company.updated"
		var err error
		if company.ID == 0 {
			event = "company.created"
			err = model.Create(ctx, &company)
		} else {
			err = model.Save(ctx, &company)
		}
		if db.IsUniqueViolation(err) {
			return ErrDuplicateCompany
		}
		if err != nil {
			return err
		}
		return core.LogActivity(ctx, &prop.ID, actor, event, "company", company.ID, map[string]any{"name": company.Name, "status": company.Status})
	})
}

func assignLegacyCompany(company *models.Company, propertyID int64, input models.Company) {
	company.PropertyID, company.Name = propertyID, strings.TrimSpace(input.Name)
	if input.Type.Valid() {
		company.Type = input.Type
	} else if company.Type == "" {
		company.Type = models.CompanyCorporate
	}
	company.ContactEmail = lowerOptional(input.ContactEmail)
	company.Status = input.Status
	company.DirectBillEnabled, company.PaymentScheduleEnabled = input.DirectBillEnabled, input.PaymentScheduleEnabled
	company.AgentDepositPercent, company.AgentDepositHours, company.AgentFullPaymentDays = input.AgentDepositPercent, input.AgentDepositHours, input.AgentFullPaymentDays
}

func validateLegacyCompany(input models.Company) error {
	if strings.TrimSpace(input.Name) == "" {
		return ErrCompanyName
	}
	if !input.Status.Valid() {
		return ErrCompanyStatus
	}
	settings := models.PropertySetting{AgentDepositPercent: 50, AgentDepositHours: 72, AgentFullPaymentDays: 30}
	if !core.EffectiveAgentPaymentTerms(settings, input).Valid() {
		return core.ErrAgentPaymentTerms
	}
	return nil
}
