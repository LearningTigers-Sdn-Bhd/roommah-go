package migrations

import (
	"context"

	"go.laravel.com/db"
)

func createAIAssistantFoundation(ctx context.Context) error {
	if err := alterPropertySettingsForAI(ctx); err != nil {
		return err
	}
	if err := createAIScopesAndConnectionsTables(ctx); err != nil {
		return err
	}
	if err := createAIUsageTables(ctx); err != nil {
		return err
	}
	return addAINotificationTypes(ctx)
}

func alterPropertySettingsForAI(ctx context.Context) error {
	_, err := db.Unprepared(ctx, `
		alter table property_settings
			add column ai_openai_key_encrypted text,
			add column ai_key_status varchar(20) check (ai_key_status in ('working', 'failing')),
			add column ai_key_checked_at timestamptz,
			add column ai_monthly_cap_micros bigint check (ai_monthly_cap_micros > 0),
			add column ai_cap_warned_at timestamptz,
			add column ai_handover_message text;
	`)
	return err
}

func createAIScopesAndConnectionsTables(ctx context.Context) error {
	_, err := db.Unprepared(ctx, `
		create table property_ai_scopes (
			id bigserial primary key,
			property_id bigint not null references properties(id) on delete cascade,
			scope varchar(40) not null,
			allowed boolean not null default false,
			enabled boolean not null default false,
			created_at timestamptz not null default now(),
			updated_at timestamptz not null default now(),
			unique (property_id, scope)
		);

		create table ai_connections (
			id bigserial primary key,
			property_id bigint not null references properties(id) on delete cascade,
			name varchar(100) not null,
			token_digest varchar(64),
			last_used_at timestamptz,
			revoked_at timestamptz,
			created_at timestamptz not null default now(),
			updated_at timestamptz not null default now()
		);
		create unique index ai_connections_token_digest_unique on ai_connections (token_digest)
			where token_digest is not null;
		create index ai_connections_property_revoked_idx on ai_connections (property_id, revoked_at);
	`)
	return err
}

func createAIUsageTables(ctx context.Context) error {
	_, err := db.Unprepared(ctx, `
		create table ai_threads (
			id varchar(36) primary key,
			property_id bigint not null references properties(id) on delete cascade,
			place varchar(32) not null,
			status varchar(20) not null default 'open' check (status in ('open', 'escalated', 'closed')),
			stay_id bigint references stays(id) on delete set null,
			user_id bigint references users(id) on delete set null,
			ai_connection_id bigint references ai_connections(id) on delete set null,
			external_ref_hash varchar(64),
			channel varchar(20),
			guest_name varchar(100),
			guest_phone_encrypted text,
			language varchar(16),
			escalated_at timestamptz,
			handover_summary text,
			resolved_at timestamptz,
			resolved_by_user_id bigint references users(id) on delete set null,
			last_message_at timestamptz not null default now(),
			created_at timestamptz not null default now(),
			updated_at timestamptz not null default now()
		);
		create index ai_threads_property_status_last_idx on ai_threads (property_id, status, last_message_at);
		create index ai_threads_property_ref_idx on ai_threads (property_id, external_ref_hash)
			where external_ref_hash is not null;

		create table ai_turns (
			id bigserial primary key,
			property_id bigint not null references properties(id) on delete cascade,
			ai_thread_id varchar(36) not null references ai_threads(id) on delete cascade,
			place varchar(32) not null,
			language varchar(16),
			model varchar(80) not null,
			input_tokens integer not null default 0 check (input_tokens >= 0),
			output_tokens integer not null default 0 check (output_tokens >= 0),
			cached_input_tokens integer not null default 0 check (cached_input_tokens >= 0),
			cost_micros bigint not null default 0 check (cost_micros >= 0),
			outcome varchar(24) not null,
			duration_ms integer not null default 0 check (duration_ms >= 0),
			stay_id bigint references stays(id) on delete set null,
			created_at timestamptz not null default now()
		);
		create index ai_turns_property_created_idx on ai_turns (property_id, created_at);
		create index ai_turns_thread_idx on ai_turns (ai_thread_id);

		create table ai_turn_tools (
			id bigserial primary key,
			ai_turn_id bigint not null references ai_turns(id) on delete cascade,
			tool varchar(40) not null,
			succeeded boolean not null
		);
		create index ai_turn_tools_turn_idx on ai_turn_tools (ai_turn_id);
	`)
	return err
}

func addAINotificationTypes(ctx context.Context) error {
	_, err := db.Unprepared(ctx, `
		alter table notification_preferences drop constraint if exists notification_preferences_notification_type_check;
		alter table notification_preferences add constraint notification_preferences_notification_type_check
			check (notification_type in (
				'booking_created', 'cleaning_assigned', 'unit_needs_maintenance',
				'pre_check_in_completed', 'night_audit_completed', 'channel_booking_received',
				'channel_booking_cancelled', 'channel_overbooking', 'channel_alert',
				'door_lock_failed', 'onboarding_reminder', 'accounting_sync_failed',
				'guest_request_opened', 'guest_request_assigned', 'online_refund_needs_attention',
				'ai_key_failing', 'ai_cap_nearly_reached'
			));
	`)
	return err
}
