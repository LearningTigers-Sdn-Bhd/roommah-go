package migrations

import (
	"context"

	"go.laravel.com/db"
)

func createAPIAccessTables(ctx context.Context) error {
	_, err := db.Unprepared(ctx, `
		create table api_tokens (
			id bigint generated always as identity primary key,
			property_id bigint not null references properties(id),
			name varchar(100) not null,
			ability varchar(32) not null check (ability in ('ai:chat', 'kiosk:*')),
			token_digest varchar(64) not null unique,
			expires_at timestamptz,
			revoked_at timestamptz,
			created_at timestamptz not null default now(),
			updated_at timestamptz not null default now(),
			unique (property_id, id)
		);
		create table api_idempotency_keys (
			property_id bigint not null,
			api_token_id bigint not null,
			method varchar(8) not null,
			path_digest varchar(64) not null,
			idempotency_key varchar(100) not null,
			request_digest varchar(64) not null,
			status smallint not null,
			content_type text not null,
			body bytea not null,
			expires_at timestamptz not null,
			primary key (property_id, api_token_id, method, path_digest, idempotency_key),
			foreign key (property_id, api_token_id) references api_tokens(property_id, id)
		);
		create index api_idempotency_keys_expiry on api_idempotency_keys(expires_at);
	`)
	return err
}
