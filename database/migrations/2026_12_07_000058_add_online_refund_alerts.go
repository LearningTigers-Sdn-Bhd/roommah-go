package migrations

import (
	"context"

	"go.laravel.com/db"
)

func addOnlineRefundAlerts(ctx context.Context) error {
	_, err := db.Unprepared(ctx, `
		alter table notification_preferences drop constraint notification_preferences_notification_type_check;
		alter table notification_preferences add constraint notification_preferences_notification_type_check
			check (notification_type in (
				'booking_created', 'cleaning_assigned', 'unit_needs_maintenance',
				'pre_check_in_completed', 'night_audit_completed', 'channel_booking_received',
				'channel_booking_cancelled', 'channel_overbooking', 'channel_alert',
				'door_lock_failed', 'onboarding_reminder', 'accounting_sync_failed',
				'guest_request_opened', 'guest_request_assigned', 'online_refund_needs_attention'
			));
	`)
	return err
}
