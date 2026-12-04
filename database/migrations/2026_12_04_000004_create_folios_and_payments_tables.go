package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func createFoliosAndPaymentsTables(ctx context.Context) error {
	if err := createFoliosTable(ctx); err != nil {
		return err
	}
	if err := createFolioLinesTable(ctx); err != nil {
		return err
	}
	if err := addFolioLinesImmutabilityTrigger(ctx); err != nil {
		return err
	}

	return createPaymentsTable(ctx)
}

func createFoliosTable(ctx context.Context) error {
	err := schema.Create(ctx, "folios", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("property_id").Constrained().CascadeOnDelete()
		table.ForeignID("stay_id").Constrained().RestrictOnDelete()
		table.String("number").Length(32)
		table.String("status").Length(20).Default("open")
		table.Timestamp("closed_at").Nullable()
		table.ForeignID("closed_by").Nullable().References("users").NullOnDelete()
		table.Timestamps()

		table.Unique("property_id", "number")
		table.Check("folios_status_check", "status in ('open', 'closed', 'voided')")
		table.Check("folios_closed_by_check", "closed_by is null or closed_at is not null")
	})
	if err != nil {
		return err
	}

	_, err = db.Exec(ctx, "create unique index folios_active_stay_unique on folios (stay_id) where status <> 'voided'")
	return err
}

func createFolioLinesTable(ctx context.Context) error {
	return schema.Create(ctx, "folio_lines", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("folio_id").Constrained().RestrictOnDelete()
		table.String("kind").Length(20)
		table.String("description")
		table.Integer("quantity").Default(1)
		table.Decimal("unit_amount", 12, 2)
		table.Decimal("amount", 12, 2)
		table.Date("posting_date")
		table.Date("service_date")
		table.String("source_type").Length(40).Nullable()
		table.BigInteger("source_id").Nullable()
		table.ForeignID("parent_line_id").Nullable().References("folio_lines").RestrictOnDelete()
		table.ForeignID("reversal_of_id").Nullable().References("folio_lines").RestrictOnDelete()
		table.String("idempotency_key").Length(120).Unique()
		table.ForeignID("user_id").Nullable().Constrained().NullOnDelete()
		table.Timestamp("created_at").UseCurrent()

		table.Index("folio_id", "service_date", "id")
		table.Check("folio_lines_kind_check", "kind in ('charge', 'tax', 'payment', 'refund')")
		table.Check("folio_lines_quantity_check", "quantity >= 1")
		table.Check("folio_lines_service_date_check", "service_date <= posting_date")
		table.Check("folio_lines_source_pair_check", "(source_type is null) = (source_id is null)")
	})
}

func addFolioLinesImmutabilityTrigger(ctx context.Context) error {
	_, err := db.Unprepared(ctx, `
		create or replace function prevent_folio_line_mutation() returns trigger as $$
		begin
			raise exception 'folio_lines is an immutable ledger';
		end;
		$$ language plpgsql;

		create trigger folio_lines_immutable
		before update or delete on folio_lines
		for each row execute function prevent_folio_line_mutation();
	`)

	return err
}

func createPaymentsTable(ctx context.Context) error {
	return schema.Create(ctx, "payments", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("property_id").Constrained().CascadeOnDelete()
		table.ForeignID("folio_id").Constrained().RestrictOnDelete()
		table.String("method").Length(20).Default("cash")
		table.String("purpose").Length(32)
		table.String("status").Length(20).Default("completed")
		table.Decimal("amount", 12, 2)
		table.String("reference").Length(100).Nullable()
		table.String("notes").Length(500).Nullable()
		table.Date("received_on")
		table.String("receipt_number").Length(32)
		table.ForeignID("folio_line_id").Unique().Constrained().RestrictOnDelete()
		table.ForeignID("received_by").Nullable().References("users").NullOnDelete()
		table.Timestamp("received_at")
		table.Timestamps()

		table.Unique("property_id", "receipt_number")
		table.Check("payments_amount_check", "amount > 0")
		table.Check("payments_method_check", "method = 'cash'")
		table.Check("payments_purpose_check", "purpose in ('advance', 'settlement', 'security_deposit')")
		table.Check("payments_status_check", "status = 'completed'")
	})
}
