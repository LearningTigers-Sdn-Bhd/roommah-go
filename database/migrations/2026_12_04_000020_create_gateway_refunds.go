package migrations

import (
	"context"

	"go.laravel.com/db"
)

func createGatewayRefunds(ctx context.Context) error {
	_, err := db.Exec(ctx, `
		create table gateway_refunds (
			id bigserial primary key,
			property_id bigint not null references properties(id) on delete cascade,
			folio_id bigint not null references folios(id) on delete restrict,
			payment_id bigint not null references payments(id) on delete restrict,
			gateway_payment_id bigint not null references gateway_payments(id) on delete restrict,
			gateway_refund_id varchar(120) unique,
			idempotency_key varchar(120) not null,
			amount numeric(12,2) not null check (amount > 0),
			status varchar(20) not null default 'pending' check (status in ('pending', 'processed', 'failed')),
			attempts int not null default 0,
			reason varchar(500),
			failure_reason varchar(500),
			requested_by bigint references users(id) on delete set null,
			gateway_payload jsonb,
			created_at timestamptz not null default now(),
			updated_at timestamptz not null default now(),
			unique (property_id, idempotency_key)
		)
	`)
	return err
}
