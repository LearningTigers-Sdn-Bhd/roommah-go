package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func createUnitOwnersTables(ctx context.Context) error {
	if _, err := db.Exec(ctx, "create extension if not exists btree_gist"); err != nil {
		return err
	}
	if err := alterUsersAndSettingsForUnitOwners(ctx); err != nil {
		return err
	}
	if err := createUnitOwnersTable(ctx); err != nil {
		return err
	}
	if err := createUnitOwnerUsersTable(ctx); err != nil {
		return err
	}
	if err := createUnitOwnershipTables(ctx); err != nil {
		return err
	}

	return createUnitOwnerBankAccountsTable(ctx)
}

func alterUsersAndSettingsForUnitOwners(ctx context.Context) error {
	if err := schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.Boolean("is_unit_owner").Default(false)
		table.Check("users_unit_owner_not_staff_check", "not (is_unit_owner and (property_id is not null or is_admin))")
	}); err != nil {
		return err
	}

	if err := schema.Alter(ctx, "property_settings", func(table *schema.Blueprint) {
		table.Boolean("unit_owner_show_amounts").Default(false)
		table.String("owner_revenue_base").Length(20).Default("before_ota")
		table.Decimal("owner_default_management_fee_percent", 5, 2).Default("30.00")

		table.Check("property_settings_owner_revenue_base_check", "owner_revenue_base in ('before_ota', 'after_ota')")
		table.Check("property_settings_owner_default_fee_check", "owner_default_management_fee_percent >= 0 and owner_default_management_fee_percent <= 100")
	}); err != nil {
		return err
	}

	return schema.Alter(ctx, "booking_sources", func(table *schema.Blueprint) {
		table.Decimal("ota_commission_percent", 5, 2).Default("0.00")

		table.Check("booking_sources_ota_commission_range_check", "ota_commission_percent >= 0 and ota_commission_percent <= 100")
		table.Check("booking_sources_ota_commission_type_check", "type = 'ota' or ota_commission_percent = 0")
	})
}

func createUnitOwnersTable(ctx context.Context) error {
	err := schema.Create(ctx, "unit_owners", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("property_id").Constrained().CascadeOnDelete()
		table.String("kind").Length(16).Default("individual")
		table.String("name").Length(120)
		table.String("identity_number").Length(40).Nullable()
		table.String("gender").Length(16).Nullable()
		table.String("phone").Length(40).Nullable()
		table.String("email").Length(255).Nullable()
		table.String("address").Length(500).Nullable()
		table.String("registration_number").Length(60).Nullable()
		table.String("pic_name").Length(120).Nullable()
		table.String("pic_identity_number").Length(40).Nullable()
		table.String("pic_gender").Length(16).Nullable()
		table.String("pic_phone").Length(40).Nullable()
		table.String("pic_email").Length(255).Nullable()
		table.String("notes").Length(500).Nullable()
		table.Timestamp("archived_at").Nullable()
		table.Timestamps()

		table.Check("unit_owners_kind_check", "kind in ('individual', 'company')")
		table.Check("unit_owners_company_fields_check", "kind = 'company' or (registration_number is null and pic_name is null and pic_identity_number is null and pic_gender is null and pic_phone is null and pic_email is null)")
		table.Check("unit_owners_name_check", "name = btrim(name) and name <> ''")
		table.Check("unit_owners_gender_check", "gender is null or gender in ('male', 'female')")
		table.Check("unit_owners_pic_gender_check", "pic_gender is null or pic_gender in ('male', 'female')")
	})
	if err != nil {
		return err
	}

	_, err = db.Exec(ctx, "create unique index unit_owners_active_name_unique on unit_owners (property_id, lower(name)) where archived_at is null")
	return err
}

func createUnitOwnerUsersTable(ctx context.Context) error {
	err := schema.Create(ctx, "unit_owner_users", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("property_id").Constrained().CascadeOnDelete()
		table.ForeignID("unit_owner_id").Constrained().RestrictOnDelete()
		table.ForeignID("user_id").Constrained().RestrictOnDelete()
		table.String("status").Length(16)
		table.ForeignID("invited_by").Nullable().References("users").NullOnDelete()
		table.Timestamp("last_sent_at").Nullable()
		table.Timestamp("accepted_at").Nullable()
		table.Timestamp("revoked_at").Nullable()
		table.Timestamps()

		table.Index("user_id")
		table.Check("unit_owner_users_status_check", "status in ('pending', 'active', 'revoked')")
		table.Check("unit_owner_users_active_check", "status <> 'active' or accepted_at is not null")
		table.Check("unit_owner_users_revoked_check", "status <> 'revoked' or revoked_at is not null")
	})
	if err != nil {
		return err
	}

	if _, err := db.Exec(ctx, "create unique index unit_owner_users_open_owner_unique on unit_owner_users (unit_owner_id) where status in ('pending', 'active')"); err != nil {
		return err
	}
	_, err = db.Exec(ctx, "create unique index unit_owner_users_open_user_property_unique on unit_owner_users (property_id, user_id) where status in ('pending', 'active')")
	return err
}

func createUnitOwnershipTables(ctx context.Context) error {
	err := schema.Create(ctx, "unit_ownership_periods", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("property_id").Constrained().CascadeOnDelete()
		table.ForeignID("unit_id").Constrained().RestrictOnDelete()
		table.Date("starts_on")
		table.Date("ends_on").Nullable()
		table.Decimal("management_fee_percent", 5, 2).Default("30.00")
		table.Timestamps()

		table.Index("property_id", "unit_id")
		table.Check("unit_ownership_periods_dates_check", "ends_on is null or ends_on >= starts_on")
		table.Check("unit_ownership_periods_fee_check", "management_fee_percent >= 0 and management_fee_percent <= 100")
	})
	if err != nil {
		return err
	}

	if _, err := db.Exec(ctx, `
		alter table unit_ownership_periods
		add constraint unit_ownership_periods_no_overlap
		exclude using gist (unit_id with =, daterange(starts_on, ends_on, '[]') with &&)
	`); err != nil {
		return err
	}

	return schema.Create(ctx, "unit_ownership_shares", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("property_id").Constrained().CascadeOnDelete()
		table.ForeignID("period_id").References("unit_ownership_periods").CascadeOnDelete()
		table.ForeignID("unit_id").Constrained().RestrictOnDelete()
		table.ForeignID("unit_owner_id").Constrained().RestrictOnDelete()
		table.Decimal("share_percent", 5, 2)
		table.Timestamps()

		table.Unique("period_id", "unit_owner_id")
		table.Index("property_id", "unit_owner_id")
		table.Check("unit_ownership_shares_percent_check", "share_percent > 0 and share_percent <= 100")
	})
}

func createUnitOwnerBankAccountsTable(ctx context.Context) error {
	return schema.Create(ctx, "unit_owner_bank_accounts", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("property_id").Constrained().CascadeOnDelete()
		table.ForeignID("unit_owner_id").Unique().Constrained().RestrictOnDelete()
		table.String("bank_name").Length(120)
		table.String("account_name").Length(120)
		table.Text("account_number_encrypted")
		table.String("account_number_last4").Length(8)
		table.String("swift_code").Length(16).Nullable()
		table.ForeignID("updated_by").Nullable().References("users").NullOnDelete()
		table.Timestamps()

		table.Index("property_id", "unit_owner_id")
	})
}
