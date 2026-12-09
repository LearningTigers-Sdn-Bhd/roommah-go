package migrations

import (
	"context"

	"go.laravel.com/db"
)

func createOutgoingWebhooks(ctx context.Context) error {
	_, err := db.Exec(ctx, `
		alter table stays add column webhook_welcome_at timestamptz;
		create table webhook_endpoints (
			id bigserial primary key,
			property_id bigint not null references properties(id) on delete cascade,
			name varchar(120) not null,
			url varchar(2048) not null,
			secret text not null,
			is_active boolean not null,
			failing_since timestamptz,
			disabled_at timestamptz,
			disabled_reason text,
			created_at timestamptz not null,
			updated_at timestamptz not null,
			unique (property_id, id)
		);
		create table webhook_endpoint_events (
			id bigserial primary key,
			webhook_endpoint_id bigint not null references webhook_endpoints(id) on delete cascade,
			event varchar(40) not null check (event in (
				'booking.created', 'booking.updated', 'booking.cancelled', 'booking.no_show',
				'stay.checked_in', 'stay.checked_out', 'stay.welcome_ready',
				'payment.received', 'payment.refunded', 'folio.closed',
				'guest.created', 'guest.updated', 'guest.merged', 'guest.anonymized',
				'room.cleaned', 'room.maintenance_flagged', 'night_audit.completed', 'channel.alert', 'ai.escalated'
			)),
			unique (webhook_endpoint_id, event)
		);
		create table webhook_deliveries (
			id bigserial primary key,
			property_id bigint not null,
			webhook_endpoint_id bigint not null,
			event varchar(40) not null,
			event_id varchar(40) not null,
			source_key text,
			body text not null,
			destination varchar(2048) not null,
			is_test boolean not null,
			status varchar(12) not null check (status in ('pending', 'retrying', 'delivered', 'refused', 'failed')),
			attempts int not null default 0,
			series_attempts int not null default 0,
			response_status int,
			error text,
			next_attempt_at timestamptz,
			delivered_at timestamptz,
			created_at timestamptz not null,
			updated_at timestamptz not null,
			foreign key (property_id, webhook_endpoint_id) references webhook_endpoints(property_id, id) on delete cascade,
			unique (webhook_endpoint_id, event_id)
		);
		create index webhook_deliveries_source on webhook_deliveries (property_id, event, source_key) where source_key is not null;
		create index webhook_deliveries_property_latest on webhook_deliveries (property_id, id desc);
		create index webhook_deliveries_due on webhook_deliveries (next_attempt_at, id) where next_attempt_at is not null;
		create index webhook_deliveries_created on webhook_deliveries (created_at);
		create table webhook_delivery_attempts (
			id bigserial primary key,
			webhook_delivery_id bigint not null references webhook_deliveries(id) on delete cascade,
			attempt int not null,
			response_status int,
			error text,
			duration_ms bigint not null,
			attempted_at timestamptz not null,
			unique (webhook_delivery_id, attempt)
		)
	`)
	return err
}
