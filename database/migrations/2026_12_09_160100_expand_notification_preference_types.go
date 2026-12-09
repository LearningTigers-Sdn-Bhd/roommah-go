package migrations

import (
	"context"

	"go.laravel.com/db"
)

func expandNotificationPreferenceTypes(ctx context.Context) error {
	_, err := db.Unprepared(ctx, `
		alter table notification_preferences drop constraint if exists notification_preferences_notification_type_check;
		alter table notification_preferences add constraint notification_preferences_notification_type_check
			check (notification_type in (
				'booking_created', 'online_booking_received', 'online_booking_cancelled',
				'pre_check_in_completed', 'self_checked_in', 'walk_in_booked',
				'channel_booking_received', 'channel_booking_cancelled', 'channel_overbooking', 'channel_alert',
				'portal_booking_created', 'portal_booking_cancelled', 'portal_cancellation_requested', 'payment_slip_received',
				'cleaning_assigned', 'unit_needs_maintenance',
				'guest_request_opened', 'guest_request_assigned',
				'ai_thread_escalated', 'ai_key_failing', 'ai_cap_nearly_reached',
				'night_audit_completed', 'night_audit_exceptions', 'night_audit_failed',
				'online_refund_needs_attention', 'einvoice_rejected', 'accounting_sync_failed',
				'door_lock_failed', 'onboarding_reminder', 'go_live_approved', 'go_live_rejected',
				'webhook_endpoint_disabled', 'support_money_correction', 'nearby_place_removed'
			));
	`)
	return err
}
