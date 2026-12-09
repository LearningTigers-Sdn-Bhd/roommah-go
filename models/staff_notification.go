package models

import "time"

type NotificationType string

const (
	NotifBookingCreated              NotificationType = "booking_created"
	NotifOnlineBookingReceived       NotificationType = "online_booking_received"
	NotifOnlineBookingCancelled      NotificationType = "online_booking_cancelled"
	NotifPreCheckInCompleted         NotificationType = "pre_check_in_completed"
	NotifSelfCheckedIn               NotificationType = "self_checked_in"
	NotifWalkInBooked                NotificationType = "walk_in_booked"
	NotifChannelBookingReceived      NotificationType = "channel_booking_received"
	NotifChannelBookingCancelled     NotificationType = "channel_booking_cancelled"
	NotifChannelOverbooking          NotificationType = "channel_overbooking"
	NotifChannelAlert                NotificationType = "channel_alert"
	NotifPortalBookingCreated        NotificationType = "portal_booking_created"
	NotifPortalBookingCancelled      NotificationType = "portal_booking_cancelled"
	NotifPortalCancellationRequested NotificationType = "portal_cancellation_requested"
	NotifPaymentSlipReceived         NotificationType = "payment_slip_received"
	NotifCleaningAssigned            NotificationType = "cleaning_assigned"
	NotifUnitNeedsMaintenance        NotificationType = "unit_needs_maintenance"
	NotifGuestRequestOpened          NotificationType = "guest_request_opened"
	NotifGuestRequestAssigned        NotificationType = "guest_request_assigned"
	NotifAIThreadEscalated           NotificationType = "ai_thread_escalated"
	NotifAIKeyFailing                NotificationType = "ai_key_failing"
	NotifAICapNearlyReached          NotificationType = "ai_cap_nearly_reached"
	NotifNightAuditCompleted         NotificationType = "night_audit_completed"
	NotifNightAuditExceptions        NotificationType = "night_audit_exceptions"
	NotifNightAuditFailed            NotificationType = "night_audit_failed"
	NotifOnlineRefundAttention       NotificationType = "online_refund_needs_attention"
	NotifEInvoiceRejected            NotificationType = "einvoice_rejected"
	NotifAccountingSyncFailed        NotificationType = "accounting_sync_failed"
	NotifDoorLockFailed              NotificationType = "door_lock_failed"
	NotifOnboardingReminder          NotificationType = "onboarding_reminder"
	NotifGoLiveApproved              NotificationType = "go_live_approved"
	NotifGoLiveRejected              NotificationType = "go_live_rejected"
	NotifWebhookEndpointDisabled     NotificationType = "webhook_endpoint_disabled"
	NotifSupportCorrection           NotificationType = "support_money_correction"
	NotifNearbyPlaceRemoved          NotificationType = "nearby_place_removed"
)

func AllNotificationTypes() []NotificationType {
	return []NotificationType{
		NotifBookingCreated,
		NotifOnlineBookingReceived,
		NotifOnlineBookingCancelled,
		NotifPreCheckInCompleted,
		NotifSelfCheckedIn,
		NotifWalkInBooked,
		NotifChannelBookingReceived,
		NotifChannelBookingCancelled,
		NotifChannelOverbooking,
		NotifChannelAlert,
		NotifPortalBookingCreated,
		NotifPortalBookingCancelled,
		NotifPortalCancellationRequested,
		NotifPaymentSlipReceived,
		NotifCleaningAssigned,
		NotifUnitNeedsMaintenance,
		NotifGuestRequestOpened,
		NotifGuestRequestAssigned,
		NotifAIThreadEscalated,
		NotifAIKeyFailing,
		NotifAICapNearlyReached,
		NotifNightAuditCompleted,
		NotifNightAuditExceptions,
		NotifNightAuditFailed,
		NotifOnlineRefundAttention,
		NotifEInvoiceRejected,
		NotifAccountingSyncFailed,
		NotifDoorLockFailed,
		NotifOnboardingReminder,
		NotifGoLiveApproved,
		NotifGoLiveRejected,
		NotifWebhookEndpointDisabled,
		NotifSupportCorrection,
		NotifNearbyPlaceRemoved,
	}
}

func IsValidNotificationType(t NotificationType) bool {
	_, ok := notificationTypeRegistry[t]
	return ok
}

type NotificationPreference struct {
	ID               int64            `json:"id"`
	PropertyID       int64            `json:"property_id"`
	UserID           int64            `json:"user_id"`
	NotificationType NotificationType `json:"notification_type"`
	MailEnabled      bool             `json:"mail_enabled" db:",default"`
	InAppEnabled     bool             `json:"in_app_enabled" db:",default"`
	CreatedAt        time.Time        `json:"created_at"`
	UpdatedAt        time.Time        `json:"updated_at"`
}

type StaffNotification struct {
	ID               int64            `json:"id"`
	PropertyID       int64            `json:"property_id"`
	UserID           int64            `json:"user_id"`
	NotificationType NotificationType `json:"notification_type"`
	Title            string           `json:"title"`
	Body             string           `json:"body"`
	ActionURL        string           `json:"action_url"`
	ReadAt           *time.Time       `json:"read_at"`
	CreatedAt        time.Time        `json:"created_at"`
}
