package migrations

import (
	"context"

	"go.laravel.com/db"
)

func createNotificationsAndMailLogsTables(ctx context.Context) error {
	stmts := []string{
		`create table property_guest_emails (
			id bigserial primary key,
			property_id bigint not null references properties(id) on delete cascade,
			kind varchar(40) not null check (kind in ('booking_confirmation', 'pre_arrival', 'check_in_details', 'receipt')),
			subject varchar(200) not null,
			body text not null,
			created_at timestamptz not null default now(),
			updated_at timestamptz not null default now(),
			unique (property_id, kind)
		)`,
		`create table mail_logs (
			id bigserial primary key,
			property_id bigint not null references properties(id) on delete cascade,
			stay_id bigint references stays(id) on delete set null,
			recipient_kind varchar(16) not null check (recipient_kind in ('guest', 'staff')),
			recipient_user_id bigint references users(id) on delete set null,
			email_type varchar(64) not null,
			status varchar(24) not null default 'queued' check (status in ('queued', 'sent', 'failed')),
			idempotency_key varchar(120),
			triggered_by bigint references users(id) on delete set null,
			queued_at timestamptz not null default now(),
			created_at timestamptz not null default now()
		)`,
		`create index mail_logs_property_created_idx on mail_logs (property_id, created_at desc)`,
		`create unique index mail_logs_property_idempotency_unique
			on mail_logs (property_id, idempotency_key)
			where idempotency_key is not null`,
		`create table notification_preferences (
			id bigserial primary key,
			property_id bigint not null references properties(id) on delete cascade,
			user_id bigint not null references users(id) on delete cascade,
			notification_type varchar(64) not null check (notification_type in (
				'booking_created', 'cleaning_assigned', 'unit_needs_maintenance',
				'pre_check_in_completed', 'night_audit_completed'
			)),
			mail_enabled boolean not null default true,
			in_app_enabled boolean not null default true,
			created_at timestamptz not null default now(),
			updated_at timestamptz not null default now(),
			unique (property_id, user_id, notification_type)
		)`,
		`create table staff_notifications (
			id bigserial primary key,
			property_id bigint not null references properties(id) on delete cascade,
			user_id bigint not null references users(id) on delete cascade,
			notification_type varchar(64) not null,
			title varchar(200) not null,
			body varchar(500) not null,
			action_url varchar(255) not null,
			read_at timestamptz,
			created_at timestamptz not null default now()
		)`,
		`create index staff_notifications_user_inbox_idx on staff_notifications (property_id, user_id, read_at, created_at desc)`,
	}
	for _, stmt := range stmts {
		if _, err := db.Exec(ctx, stmt); err != nil {
			return err
		}
	}
	return nil
}
