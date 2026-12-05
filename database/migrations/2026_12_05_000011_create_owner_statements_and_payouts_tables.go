package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func upCreateOwnerStatementsAndPayoutsTables(ctx context.Context) error {
	if err := createOwnerStatementsTable(ctx); err != nil {
		return err
	}
	if err := addOwnerStatementsImmutabilityTrigger(ctx); err != nil {
		return err
	}
	if err := createOwnerPayoutsTable(ctx); err != nil {
		return err
	}
	return addOwnerPayoutsImmutabilityTrigger(ctx)
}

func createOwnerStatementsTable(ctx context.Context) error {
	if err := schema.Create(ctx, "owner_statements", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("property_id").Constrained().CascadeOnDelete()
		table.ForeignID("unit_owner_id").Constrained().RestrictOnDelete()
		table.String("number").Length(40)
		table.Date("month")
		table.SmallInteger("revision").Default(1)
		table.String("status").Length(20).Default("issued")
		table.String("revenue_base").Length(20).Default("before_ota")
		table.Decimal("total_revenue", 12, 2).Default(0)
		table.Decimal("ota_commission_total", 12, 2).Default(0)
		table.Decimal("total_costs", 12, 2).Default(0)
		table.Decimal("total_net", 12, 2).Default(0)
		table.Decimal("management_fee_amount", 12, 2).Default(0)
		table.Decimal("owner_amount", 12, 2).Default(0)
		table.Decimal("ledger_payments_total", 12, 2).Default(0)
		table.Decimal("ledger_refunds_total", 12, 2).Default(0)
		table.JSONB("snapshot")
		table.Timestamp("issued_at")
		table.ForeignID("issued_by").Nullable().References("users").NullOnDelete()
		table.Timestamp("superseded_at").Nullable()
		table.ForeignID("superseded_by_id").Nullable().References("owner_statements").RestrictOnDelete()
		table.Timestamp("archived_at").Nullable()
		table.ForeignID("archived_by").Nullable().References("users").NullOnDelete()
		table.Timestamps()

		table.Unique("property_id", "number")
		table.Unique("property_id", "unit_owner_id", "month", "revision")
		table.Index("property_id", "month", "status")
		table.Check("owner_statements_month_first_day", "extract(day from month) = 1")
		table.Check("owner_statements_revision_pos", "revision >= 1")
		table.Check("owner_statements_status_check", "status in ('issued', 'superseded', 'archived')")
	}); err != nil {
		return err
	}

	_, err := db.Unprepared(ctx, `
		create unique index owner_statements_one_issued_per_owner_month
		on owner_statements (property_id, unit_owner_id, month)
		where status = 'issued';
	`)
	return err
}

func addOwnerStatementsImmutabilityTrigger(ctx context.Context) error {
	_, err := db.Unprepared(ctx, `
		create or replace function prevent_owner_statement_mutation() returns trigger as $$
		begin
			if tg_op = 'DELETE' then
				raise exception 'owner_statements is immutable and cannot be deleted';
			end if;

			if new.property_id is distinct from old.property_id
				or new.unit_owner_id is distinct from old.unit_owner_id
				or new.number is distinct from old.number
				or new.month is distinct from old.month
				or new.revision is distinct from old.revision
				or new.revenue_base is distinct from old.revenue_base
				or new.total_revenue is distinct from old.total_revenue
				or new.ota_commission_total is distinct from old.ota_commission_total
				or new.total_costs is distinct from old.total_costs
				or new.total_net is distinct from old.total_net
				or new.management_fee_amount is distinct from old.management_fee_amount
				or new.owner_amount is distinct from old.owner_amount
				or new.ledger_payments_total is distinct from old.ledger_payments_total
				or new.ledger_refunds_total is distinct from old.ledger_refunds_total
				or new.snapshot is distinct from old.snapshot
				or new.issued_at is distinct from old.issued_at
				or new.issued_by is distinct from old.issued_by then
				raise exception 'issued owner_statements figures and snapshot are immutable';
			end if;

			if old.status = 'issued' and new.status = 'superseded' then
				return new;
			end if;
			if old.status = 'superseded' and new.status = 'superseded'
				and old.superseded_by_id is null and new.superseded_by_id is not null
				and new.archived_at is not distinct from old.archived_at then
				return new;
			end if;
			if old.status in ('issued', 'superseded') and new.status = 'archived'
				and new.archived_at is not null then
				return new;
			end if;

			raise exception 'invalid owner_statements status transition from % to %', old.status, new.status;
		end;
		$$ language plpgsql;

		create trigger owner_statements_immutable
		before update or delete on owner_statements
		for each row execute function prevent_owner_statement_mutation();
	`)
	return err
}

func createOwnerPayoutsTable(ctx context.Context) error {
	return schema.Create(ctx, "owner_payouts", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("property_id").Constrained().CascadeOnDelete()
		table.ForeignID("unit_owner_id").Constrained().RestrictOnDelete()
		table.ForeignID("owner_statement_id").Constrained().RestrictOnDelete()
		table.Date("month")
		table.String("number").Length(40)
		table.Decimal("amount", 12, 2)
		table.Date("paid_on")
		table.String("method").Length(20)
		table.String("reference").Length(120).Nullable()
		table.String("notes").Length(500).Nullable()
		table.JSONB("bank_snapshot").Nullable()
		table.String("idempotency_key").Length(120).Unique()
		table.ForeignID("recorded_by").Nullable().References("users").NullOnDelete()
		table.Timestamp("created_at").UseCurrent()

		table.Unique("property_id", "number")
		table.Index("property_id", "unit_owner_id", "month")
		table.Check("owner_payouts_month_first_day", "extract(day from month) = 1")
		table.Check("owner_payouts_amount_pos", "amount > 0")
		table.Check("owner_payouts_method_check", "method in ('bank_transfer', 'cash', 'cheque', 'other')")
	})
}

func addOwnerPayoutsImmutabilityTrigger(ctx context.Context) error {
	_, err := db.Unprepared(ctx, `
		create or replace function prevent_owner_payout_mutation() returns trigger as $$
		begin
			raise exception 'owner_payouts is an immutable ledger';
		end;
		$$ language plpgsql;

		create trigger owner_payouts_immutable
		before update or delete on owner_payouts
		for each row execute function prevent_owner_payout_mutation();
	`)
	return err
}
