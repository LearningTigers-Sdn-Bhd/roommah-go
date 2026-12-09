package migrations

import (
	"context"

	"go.laravel.com/db"
)

func createAIMessages(ctx context.Context) error {
	_, err := db.Unprepared(ctx, `
		alter table ai_threads
			add column status varchar(16) not null default 'open' check (status in ('open', 'escalated', 'closed')),
			add column stay_id bigint references stays(id) on delete set null,
			add column user_id bigint references users(id) on delete set null,
			add column escalated_at timestamptz,
			add column handover_summary text,
			add column resolved_at timestamptz,
			add column resolved_by_user_id bigint references users(id) on delete set null,
			add column last_message_at timestamptz not null default now();
		update ai_threads t set last_message_at = usage.latest_turn
			from (select property_id, ai_thread_id, max(created_at) as latest_turn from ai_turns group by property_id, ai_thread_id) usage
			where t.property_id = usage.property_id and t.id = usage.ai_thread_id;
		create index ai_threads_property_status_activity_idx
			on ai_threads (property_id, status, last_message_at desc);
		create index ai_threads_property_handover_idx on ai_threads (property_id, escalated_at)
			where status = 'escalated' and place <> 'staff';

		create table ai_messages (
			id bigserial primary key,
			property_id bigint not null,
			ai_thread_id varchar(36) not null,
			role varchar(16) not null check (role in ('user', 'assistant', 'provider')),
			content text not null default '',
			raw_payload jsonb,
			created_at timestamptz not null default now(),
			foreign key (property_id, ai_thread_id) references ai_threads(property_id, id) on delete cascade
		);
		create index ai_messages_thread_idx on ai_messages (property_id, ai_thread_id, id);
		create index ai_messages_property_created_idx on ai_messages (property_id, created_at);
	`)
	if err != nil {
		return err
	}
	_, err = db.Unprepared(ctx, `
		alter table notification_preferences drop constraint if exists notification_preferences_notification_type_check;
		alter table notification_preferences add constraint notification_preferences_notification_type_check
			check (notification_type in (
				'booking_created', 'cleaning_assigned', 'unit_needs_maintenance',
				'pre_check_in_completed', 'night_audit_completed', 'channel_booking_received',
				'channel_booking_cancelled', 'channel_overbooking', 'channel_alert',
				'door_lock_failed', 'onboarding_reminder', 'accounting_sync_failed',
				'guest_request_opened', 'guest_request_assigned', 'online_refund_needs_attention',
				'webhook_endpoint_disabled', 'ai_key_failing', 'ai_cap_nearly_reached', 'ai_thread_escalated'
			));
	`)
	return err
}
