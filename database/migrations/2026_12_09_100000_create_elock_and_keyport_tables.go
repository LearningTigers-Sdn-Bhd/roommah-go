package migrations

import (
	"context"

	"go.laravel.com/db"
)

func createElockAndKeyportTables(ctx context.Context) error {
	if err := alterDoorLocksForELock(ctx); err != nil {
		return err
	}
	if err := alterAPITokensAndSettingsForKeyport(ctx); err != nil {
		return err
	}
	if err := createKeyportDeviceTables(ctx); err != nil {
		return err
	}
	return createKeyportJobsTable(ctx)
}

func alterDoorLocksForELock(ctx context.Context) error {
	_, err := db.Unprepared(ctx, `
		alter table door_locks
			add column provider varchar(16) not null default 'ttlock',
			add column lock_no varchar(40),
			alter column ttlock_lock_id drop not null;
		alter table door_locks drop constraint if exists door_locks_property_id_ttlock_lock_id_unique;
		drop index if exists door_locks_property_id_ttlock_lock_id_unique;
		create unique index door_locks_property_ttlock_uidx on door_locks (property_id, ttlock_lock_id) where ttlock_lock_id is not null;
		create unique index door_locks_property_lock_no_uidx on door_locks (property_id, lock_no) where lock_no is not null;
		alter table door_locks add constraint door_locks_provider_check check (provider in ('ttlock', 'elock'));
		alter table door_locks add constraint door_locks_provider_shape_check check (
			(provider = 'ttlock' and ttlock_lock_id is not null and lock_no is null) or
			(provider = 'elock' and lock_no is not null and ttlock_lock_id is null)
		);
	`)
	return err
}

func alterAPITokensAndSettingsForKeyport(ctx context.Context) error {
	_, err := db.Unprepared(ctx, `
		alter table api_tokens drop constraint if exists api_tokens_ability_check;
		alter table api_tokens add constraint api_tokens_ability_check
			check (ability in ('ai:chat', 'kiosk:*', 'keyport:agent'));

		alter table property_settings
			add column door_lock_ttlock_enabled boolean not null default true,
			add column door_lock_elock_enabled boolean not null default true;
		alter table property_settings add constraint property_settings_door_lock_providers_check
			check (door_lock_ttlock_enabled or door_lock_elock_enabled);
	`)
	return err
}

func createKeyportDeviceTables(ctx context.Context) error {
	_, err := db.Unprepared(ctx, `
		create table keyport_devices (
			id bigserial primary key,
			public_id varchar(40) not null unique,
			property_id bigint not null references properties(id) on delete cascade,
			api_token_id bigint not null,
			name varchar(80) not null,
			platform varchar(40),
			agent_version varchar(40),
			simulator boolean not null default false,
			client_code_present boolean not null default false,
			last_seen_at timestamptz,
			revoked_at timestamptz,
			created_at timestamptz not null default now(),
			updated_at timestamptz not null default now(),
			unique (property_id, api_token_id),
			foreign key (property_id, api_token_id) references api_tokens(property_id, id)
		);
		create index keyport_devices_property_revoked_idx on keyport_devices (property_id, revoked_at);

		create table keyport_device_readers (
			id bigserial primary key,
			keyport_device_id bigint not null references keyport_devices(id) on delete cascade,
			property_id bigint not null references properties(id) on delete cascade,
			kind varchar(20) not null,
			state varchar(20) not null,
			unique (keyport_device_id, kind)
		);

		create table keyport_pairing_codes (
			id bigserial primary key,
			property_id bigint not null references properties(id) on delete cascade,
			created_by bigint references users(id) on delete set null,
			device_id bigint references keyport_devices(id) on delete set null,
			code_hash varchar(64) not null unique,
			expires_at timestamptz not null,
			used_at timestamptz,
			created_at timestamptz not null default now(),
			updated_at timestamptz not null default now()
		);
		create index keyport_pairing_codes_property_expires_idx on keyport_pairing_codes (property_id, expires_at);
	`)
	return err
}

func createKeyportJobsTable(ctx context.Context) error {
	_, err := db.Unprepared(ctx, `
		create table keyport_jobs (
			id bigserial primary key,
			public_id varchar(40) not null unique,
			property_id bigint not null references properties(id) on delete cascade,
			door_lock_id bigint references door_locks(id) on delete set null,
			stay_id bigint references stays(id) on delete cascade,
			device_id bigint references keyport_devices(id) on delete set null,
			issued_by bigint references users(id) on delete set null,
			type varchar(32) not null check (type in ('guest_card.issue', 'guest_card.rewrite', 'guest_card.erase', 'guest_card.read')),
			status varchar(20) not null default 'pending' check (status in ('pending', 'claimed', 'succeeded', 'failed', 'uncertain', 'cancelled', 'expired')),
			display_room varchar(120) not null,
			display_guest varchar(200) not null,
			lock_no varchar(40) not null,
			check_in_local varchar(32) not null,
			check_out_local varchar(32),
			flags integer not null default 0,
			expected_serial varchar(32),
			serial varchar(32),
			error_code varchar(64),
			error_message varchar(500),
			result_card_lock_no varchar(32),
			result_card_check_out varchar(32),
			result_card_flags integer,
			idempotency_key varchar(160) not null unique,
			expires_at timestamptz not null,
			claimed_at timestamptz,
			lease_until timestamptz,
			finished_at timestamptz,
			created_at timestamptz not null default now(),
			updated_at timestamptz not null default now()
		);
		create index keyport_jobs_property_status_expires_idx on keyport_jobs (property_id, status, expires_at);
		create index keyport_jobs_property_stay_lock_idx on keyport_jobs (property_id, stay_id, door_lock_id);
		create index keyport_jobs_property_status_lease_idx on keyport_jobs (property_id, status, lease_until);
	`)
	return err
}
