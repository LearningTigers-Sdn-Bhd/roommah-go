package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func createCataloguesTables(ctx context.Context) error {
	if err := createTransactionCodesTables(ctx); err != nil {
		return err
	}
	if err := createChargeItemsTable(ctx); err != nil {
		return err
	}
	if err := createTaxTransactionCodesTable(ctx); err != nil {
		return err
	}
	if err := createPaymentMethodsTable(ctx); err != nil {
		return err
	}

	return createUnitRevenuePoliciesTable(ctx)
}

func createTransactionCodesTables(ctx context.Context) error {
	err := schema.Create(ctx, "transaction_codes", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("property_id").Constrained().CascadeOnDelete()
		table.String("system_key").Length(40).Nullable()
		table.String("code").Length(32)
		table.String("name").Length(120)
		table.String("kind").Length(20)
		table.String("category").Length(32)
		table.String("gl_account_code").Length(40).Nullable()
		table.Boolean("is_system").Default(false)
		table.Boolean("active").Default(true)
		table.Timestamps()

		table.Unique("property_id", "code")
		table.Check("transaction_codes_kind_check", "kind in ('charge', 'payment', 'adjustment', 'tax')")
	})
	if err != nil {
		return err
	}
	if _, err := db.Exec(ctx, "create unique index transaction_codes_property_system_key_unique on transaction_codes (property_id, system_key) where system_key is not null"); err != nil {
		return err
	}

	return schema.Create(ctx, "transaction_code_versions", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("transaction_code_id").Constrained().CascadeOnDelete()
		table.String("code").Length(32)
		table.String("name").Length(120)
		table.ForeignID("changed_by").Nullable().References("users").NullOnDelete()
		table.Timestamp("created_at").UseCurrent()
	})
}

func createChargeItemsTable(ctx context.Context) error {
	return schema.Create(ctx, "charge_items", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("property_id").Constrained().CascadeOnDelete()
		table.ForeignID("transaction_code_id").Unique().Constrained().RestrictOnDelete()
		table.String("name").Length(120)
		table.String("description").Length(255).Nullable()
		table.Decimal("default_amount", 12, 2).Nullable()
		table.String("charging_unit").Length(24).Default("per_item")
		table.Boolean("allow_override").Default(true)
		table.Boolean("auto_add").Default(false)
		table.Integer("position").Default(0)
		table.Boolean("active").Default(true)
		table.Timestamps()

		table.Check("charge_items_default_amount_check", "default_amount is null or default_amount > 0")
		table.Check("charge_items_override_check", "default_amount is not null or allow_override = true")
		table.Check("charge_items_auto_add_check", "not auto_add or default_amount is not null")
		table.Check("charge_items_unit_check", "charging_unit in ('per_item', 'per_night', 'per_stay', 'per_guest', 'per_guest_night')")
	})
}

func createTaxTransactionCodesTable(ctx context.Context) error {
	err := schema.Alter(ctx, "taxes", func(table *schema.Blueprint) {
		table.ForeignID("transaction_code_id").Nullable().Constrained().RestrictOnDelete()
		table.Boolean("foreign_guests_only").Default(false)
		table.Boolean("collect_at_check_in").Default(false)
		table.Boolean("can_be_waived").Default(false)
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "tax_transaction_codes", func(table *schema.Blueprint) {
		table.ForeignID("tax_id").Constrained().CascadeOnDelete()
		table.ForeignID("transaction_code_id").Constrained().CascadeOnDelete()

		table.Primary("tax_id", "transaction_code_id")
	})
}

func createPaymentMethodsTable(ctx context.Context) error {
	return schema.Create(ctx, "payment_methods", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("property_id").Constrained().CascadeOnDelete()
		table.ForeignID("transaction_code_id").Unique().Constrained().RestrictOnDelete()
		table.String("name").Length(120)
		table.String("type").Length(24)
		table.String("surcharge_type").Length(16).Default("none")
		table.Decimal("surcharge_value", 12, 2).Default("0.00")
		table.ForeignID("surcharge_charge_item_id").Nullable().References("charge_items").RestrictOnDelete()
		table.Boolean("requires_reference").Default(false)
		table.Integer("position").Default(0)
		table.Boolean("active").Default(true)
		table.Timestamps()

		table.Check("payment_methods_type_check", "type in ('cash', 'card', 'bank_transfer', 'e_wallet', 'ota_collected', 'direct_bill')")
		table.Check("payment_methods_surcharge_type_check", "surcharge_type in ('none', 'fixed', 'percent')")
		table.Check("payment_methods_surcharge_value_check", "surcharge_value >= 0")
	})
}

func createUnitRevenuePoliciesTable(ctx context.Context) error {
	return schema.Create(ctx, "unit_revenue_policies", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("property_id").Constrained().CascadeOnDelete()
		table.String("policy_type").Length(24)
		table.String("charge_type").Length(16).Default("free")
		table.Decimal("charge_value", 12, 2).Default("0.00")
		table.String("description").Length(500).Nullable()
		table.Timestamps()

		table.Unique("property_id", "policy_type")
		table.Check("unit_revenue_policies_type_check", "policy_type in ('no_show', 'cancellation', 'early_departure', 'late_checkout')")
		table.Check("unit_revenue_policies_charge_check", "charge_type in ('free', 'percent', 'fixed', 'nights')")
		table.Check("unit_revenue_policies_value_check", "charge_value >= 0")
	})
}
