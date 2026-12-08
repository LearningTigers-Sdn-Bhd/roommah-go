package access

import (
	"context"

	"go.laravel.com/db"

	"app/actions/core"
	"app/models"
)

type CompanyPortalProfile struct {
	CompanyBillingInput
	ContactEmail     *string
	ContactPhone     *string
	ManagedByCompany bool
}

func UpdateCompanyPortalProfile(ctx context.Context, prop *models.Property, actor *models.User, companyID int64, input CompanyPortalProfile) error {
	country, err := validateCountryCode(input.BillingCountryCode)
	if err != nil {
		return err
	}
	phone, err := core.NormalizePhone(prop.CountryCode, input.ContactPhone)
	if err != nil {
		return err
	}
	return db.Transaction(ctx, func(ctx context.Context) error {
		company, err := lockCompanyTx(ctx, prop.ID, companyID)
		if err != nil {
			return err
		}
		_, err = db.SelectOne[int64](ctx, `select id from company_users
			where property_id = ? and company_id = ? and user_id = ? and status = ?`,
			prop.ID, company.ID, actor.ID, models.CompanyUserActive)
		if err != nil {
			return err
		}
		diff := newCompanyDiff()
		diff.setOptString("contact_email", &company.ContactEmail, lowerOptional(input.ContactEmail))
		diff.setOptString("contact_phone", &company.ContactPhone, phone)
		diff.setBool("profile_managed_by_company", &company.ProfileManagedByCompany, input.ManagedByCompany)
		applyCompanyBilling(&company, diff, input.CompanyBillingInput, country)
		_, err = saveCompanyDiffTx(ctx, prop.ID, actor, &company, diff)
		return err
	})
}
