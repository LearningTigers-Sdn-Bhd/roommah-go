package migrations

import (
	"context"

	"go.laravel.com/db"
)

func createOnboardingReminderClaims(ctx context.Context) error {
	_, err := db.Unprepared(ctx, `
		create table onboarding_reminder_claims (
			property_id bigint not null references properties(id) on delete cascade,
			kind varchar(8) not null check (kind in ('24h', '72h')),
			local_day date not null,
			created_at timestamptz not null,
			primary key (property_id, kind, local_day)
		);

		alter table notification_preferences drop constraint notification_preferences_notification_type_check;
		alter table notification_preferences add constraint notification_preferences_notification_type_check
			check (notification_type in (
				'booking_created', 'cleaning_assigned', 'unit_needs_maintenance',
				'pre_check_in_completed', 'night_audit_completed',
				'channel_booking_received', 'channel_booking_cancelled',
				'channel_overbooking', 'channel_alert', 'door_lock_failed', 'onboarding_reminder'
			));
	`)
	return err
}
