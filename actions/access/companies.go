package access

import (
	"context"
	"errors"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions/core"
	"app/models"
)

var (
	ErrDuplicateCompany = errors.New("A company with that name already exists.")
	ErrCompanyName      = errors.New("Enter the company name.")
	ErrCompanyStatus    = errors.New("Select an active or suspended company status.")
)

func SaveCompany(ctx context.Context, prop *models.Property, actor *models.User, id int64, input models.Company) error {
	if err := validateCompany(input); err != nil {
		return err
	}
	return db.Transaction(ctx, func(ctx context.Context) error {
		var company models.Company
		if id != 0 {
			saved, err := db.SelectOne[models.Company](ctx, "select * from companies where property_id = ? and id = ? for update", prop.ID, id)
			if err != nil {
				return err
			}
			company = saved
		}
		assignCompany(&company, prop.ID, input)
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

func assignCompany(company *models.Company, propertyID int64, input models.Company) {
	company.PropertyID, company.Name = propertyID, strings.TrimSpace(input.Name)
	company.ContactEmail = core.TrimOptional(input.ContactEmail)
	company.Status = input.Status
	company.DirectBillEnabled, company.PaysCollectedTaxes, company.PaymentScheduleEnabled = input.DirectBillEnabled, input.PaysCollectedTaxes, input.PaymentScheduleEnabled
	company.AgentDepositPercent, company.AgentDepositHours, company.AgentFullPaymentDays = input.AgentDepositPercent, input.AgentDepositHours, input.AgentFullPaymentDays
}

func validateCompany(input models.Company) error {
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
