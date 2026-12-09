package migrations

import (
	"context"

	"go.laravel.com/db"
)

func createKiosks(ctx context.Context) error {
	_, err := db.Unprepared(ctx, `
		create table kiosks (
			id bigint generated always as identity primary key,
			property_id bigint not null references properties(id),
			api_token_id bigint,
			name varchar(100) not null,
			device_name varchar(150),
			pairing_code_hash varchar(64) unique,
			pairing_expires_at timestamptz,
			paired_at timestamptz,
			last_used_at timestamptz,
			revoked_at timestamptz,
			created_at timestamptz not null default now(),
			updated_at timestamptz not null default now(),
			unique (property_id, id),
			foreign key (property_id, api_token_id) references api_tokens(property_id, id)
		);
		create unique index kiosks_api_token_unique on kiosks(api_token_id) where api_token_id is not null;

		alter table property_settings
			add column kiosk_walk_in_enabled boolean not null default false,
			add column kiosk_idle_timeout_seconds integer not null default 60
				check (kiosk_idle_timeout_seconds between 15 and 600);

		alter table stays
			add column kiosk_checked_in_by_id bigint,
			add column kiosk_checked_in_at timestamptz,
			add column kiosk_walk_in_kiosk_id bigint,
			add column kiosk_walk_in_expires_at timestamptz,
			add column kiosk_walk_in_released_at timestamptz,
			add constraint stays_kiosk_checked_in_fk
				foreign key (property_id, kiosk_checked_in_by_id) references kiosks(property_id, id),
			add constraint stays_kiosk_walk_in_fk
				foreign key (property_id, kiosk_walk_in_kiosk_id) references kiosks(property_id, id);

		create index stays_kiosk_walk_in_expiry_idx on stays(kiosk_walk_in_expires_at)
			where kiosk_walk_in_expires_at is not null and kiosk_walk_in_released_at is null;
	`)
	return err
}
