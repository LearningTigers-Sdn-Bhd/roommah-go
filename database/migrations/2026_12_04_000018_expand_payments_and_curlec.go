package migrations

import (
	"context"

	"go.laravel.com/db"
)

func expandPaymentsAndCurlec(ctx context.Context) error {
	if err := alterPaymentsForMethodsAndRefunds(ctx); err != nil {
		return err
	}
	if err := addPaymentsImmutabilityTrigger(ctx); err != nil {
		return err
	}
	if err := createGatewayPaymentsTable(ctx); err != nil {
		return err
	}
	return createGatewayEventsTable(ctx)
}

func alterPaymentsForMethodsAndRefunds(ctx context.Context) error {
	stmts := []string{
		`alter table payments drop constraint if exists payments_method_check`,
		`alter table payments drop constraint if exists payments_property_id_receipt_number_key`,
		`alter table payments alter column receipt_number drop not null`,
		`alter table payments
			add column payment_method_id bigint references payment_methods(id) on delete restrict,
			add column refund_of_id bigint references payments(id) on delete restrict,
			add column refund_number varchar(32),
			add column refund_reason varchar(500),
			add column voided boolean not null default false,
			add column surcharge_line_id bigint references folio_lines(id) on delete restrict`,
		`alter table payments
			add constraint payments_method_check
			check (method in ('cash', 'card', 'bank_transfer', 'e_wallet', 'online', 'ota_collected'))`,
		`alter table payments
			add constraint payments_refund_receipt_check
			check (
				(refund_of_id is null and receipt_number is not null and refund_number is null)
				or (refund_of_id is not null and receipt_number is null and refund_number is not null)
			)`,
		`alter table payments
			add constraint payments_refund_only_fields_check
			check (refund_of_id is not null or (refund_reason is null and voided = false))`,
		`create unique index payments_property_receipt_number_uidx
			on payments (property_id, receipt_number) where receipt_number is not null`,
		`create unique index payments_property_refund_number_uidx
			on payments (property_id, refund_number) where refund_number is not null`,
	}
	for _, stmt := range stmts {
		if _, err := db.Exec(ctx, stmt); err != nil {
			return err
		}
	}
	return nil
}

func addPaymentsImmutabilityTrigger(ctx context.Context) error {
	_, err := db.Unprepared(ctx, `
		create or replace function prevent_payment_mutation() returns trigger as $$
		begin
			raise exception 'payments is an immutable ledger';
		end;
		$$ language plpgsql;

		create trigger payments_immutable
		before update or delete on payments
		for each row execute function prevent_payment_mutation();
	`)
	return err
}

func createGatewayPaymentsTable(ctx context.Context) error {
	_, err := db.Exec(ctx, `
		create table gateway_payments (
			id bigserial primary key,
			property_id bigint not null references properties(id) on delete cascade,
			stay_id bigint not null references stays(id) on delete restrict,
			folio_id bigint references folios(id) on delete restrict,
			gateway_account varchar(64) not null default 'primary',
			mode varchar(16) not null default 'test' check (mode = 'test'),
			order_id varchar(120) not null unique,
			gateway_payment_id varchar(120) unique,
			amount numeric(12,2) not null check (amount > 0),
			status varchar(20) not null default 'created' check (status in ('created', 'paid', 'failed')),
			gateway_payload jsonb,
			created_by bigint references users(id) on delete set null,
			created_at timestamptz not null default now(),
			updated_at timestamptz not null default now()
		)
	`)
	return err
}

func createGatewayEventsTable(ctx context.Context) error {
	_, err := db.Exec(ctx, `
		create table gateway_events (
			id bigserial primary key,
			gateway_account varchar(64) not null default 'primary',
			mode varchar(16) not null default 'test' check (mode = 'test'),
			event_id varchar(120) not null unique,
			event_type varchar(80) not null,
			payload jsonb not null,
			processed_at timestamptz,
			created_at timestamptz not null default now(),
			updated_at timestamptz not null default now()
		)
	`)
	return err
}
