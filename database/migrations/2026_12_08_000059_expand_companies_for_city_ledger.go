package migrations

import (
	"context"

	"go.laravel.com/db"

	"app/models"
)

func expandCompaniesForCityLedger(ctx context.Context) error {
	if _, err := db.Unprepared(ctx, `
		alter table companies
			add column type varchar(20) not null default 'corporate' check (type in ('corporate', 'travel_agent', 'government')),
			add column market varchar(20) check (market in ('local', 'international')),
			add column brn varchar(60),
			add column tin varchar(60),
			add column sst_registration_number varchar(60),
			add column contact_phone varchar(40),
			add column billing_address_line1 varchar(200),
			add column billing_address_line2 varchar(200),
			add column billing_city varchar(100),
			add column billing_state_code varchar(60),
			add column billing_postal_code varchar(20),
			add column billing_country_code char(2),
			add column credit_limit numeric(12,2) check (credit_limit >= 0),
			add column payment_terms_days int check (payment_terms_days between 0 and 365),
			add column pays_collected_taxes boolean not null default false,
			add column portal_cancel_cutoff_days int check (portal_cancel_cutoff_days >= 0),
			add column profile_managed_by_company boolean not null default false,
			add constraint companies_name_not_blank check (length(btrim(name)) > 0);
	`); err != nil {
		return err
	}

	grants := map[models.DefaultRole][]models.Permission{
		models.RoleOwner:      {models.PermCompanyView, models.PermCompanyManage},
		models.RoleManager:    {models.PermCompanyView, models.PermCompanyManage},
		models.RoleOperations: {models.PermCompanyView},
		models.RoleFinance:    {models.PermCompanyView, models.PermCompanyManage},
	}
	for role, perms := range grants {
		for _, perm := range perms {
			if _, err := db.Exec(ctx, `
				insert into role_permissions (role_id, permission)
				select r.id, ? from roles r where r.default_role = ?
				on conflict (role_id, permission) do nothing
			`, string(perm), string(role)); err != nil {
				return err
			}
		}
	}
	return nil
}
