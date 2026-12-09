package models

import "time"

type NotificationType string

const (
	NotifPortalBookingCreated        NotificationType = "portal_booking_created"
	NotifPortalBookingCancelled      NotificationType = "portal_booking_cancelled"
	NotifPortalCancellationRequested NotificationType = "portal_cancellation_requested"
	NotifPaymentSlipReceived         NotificationType = "payment_slip_received"
	NotifSupportCorrection           NotificationType = "support_money_correction"
	NotifAccountingSyncFailed        NotificationType = "accounting_sync_failed"
	NotifOnboardingReminder          NotificationType = "onboarding_reminder"
	NotifBookingCreated              NotificationType = "booking_created"
	NotifCleaningAssigned            NotificationType = "cleaning_assigned"
	NotifUnitNeedsMaintenance        NotificationType = "unit_needs_maintenance"
	NotifPreCheckInCompleted         NotificationType = "pre_check_in_completed"
	NotifNightAuditCompleted         NotificationType = "night_audit_completed"
	NotifChannelBookingReceived      NotificationType = "channel_booking_received"
	NotifChannelBookingCancelled     NotificationType = "channel_booking_cancelled"
	NotifNearbyPlaceRemoved          NotificationType = "nearby_place_removed"
	NotifChannelOverbooking          NotificationType = "channel_overbooking"
	NotifChannelAlert                NotificationType = "channel_alert"
	NotifDoorLockFailed              NotificationType = "door_lock_failed"
	NotifGuestRequestOpened          NotificationType = "guest_request_opened"
	NotifGuestRequestAssigned        NotificationType = "guest_request_assigned"
	NotifWebhookEndpointDisabled     NotificationType = "webhook_endpoint_disabled"
	NotifOnlineRefundAttention       NotificationType = "online_refund_needs_attention"
	NotifAIKeyFailing                NotificationType = "ai_key_failing"
	NotifAICapNearlyReached          NotificationType = "ai_cap_nearly_reached"
	NotifAIThreadEscalated           NotificationType = "ai_thread_escalated"
)

func AllNotificationTypes() []NotificationType {
	return []NotificationType{
		NotifBookingCreated,
		NotifCleaningAssigned,
		NotifUnitNeedsMaintenance,
		NotifPreCheckInCompleted,
		NotifNightAuditCompleted,
		NotifChannelBookingReceived,
		NotifChannelBookingCancelled,
		NotifChannelOverbooking,
		NotifChannelAlert,
		NotifDoorLockFailed,
		NotifOnboardingReminder,
		NotifAccountingSyncFailed,
		NotifGuestRequestOpened,
		NotifGuestRequestAssigned,
		NotifOnlineRefundAttention,
		NotifWebhookEndpointDisabled,
		NotifAIKeyFailing,
		NotifAICapNearlyReached,
		NotifAIThreadEscalated,
	}
}

func IsValidNotificationType(t NotificationType) bool {
	for _, valid := range AllNotificationTypes() {
		if valid == t {
			return true
		}
	}
	return false
}

func (t NotificationType) Label() string {
	switch t {
	case NotifPortalBookingCreated:
		return "Company booked a stay"
	case NotifPortalBookingCancelled:
		return "Company cancelled a booking"
	case NotifPortalCancellationRequested:
		return "Company requested cancellation"
	case NotifPaymentSlipReceived:
		return "Company submitted a payment slip"
	case NotifGuestRequestOpened:
		return "Guest submitted a request"
	case NotifGuestRequestAssigned:
		return "Guest request assigned"
	case NotifBookingCreated:
		return "New booking created"
	case NotifCleaningAssigned:
		return "Cleaning task assigned"
	case NotifUnitNeedsMaintenance:
		return "Unit needs maintenance"
	case NotifPreCheckInCompleted:
		return "Guest completed pre-check-in"
	case NotifNightAuditCompleted:
		return "Night audit completed"
	case NotifChannelBookingReceived:
		return "Channel booking received"
	case NotifChannelBookingCancelled:
		return "Channel booking cancelled"
	case NotifNearbyPlaceRemoved:
		return "Nearby place removed"
	case NotifChannelOverbooking:
		return "Channel overbooking alert"
	case NotifChannelAlert:
		return "Channel sync alert"
	case NotifDoorLockFailed:
		return "Door lock passcode failed"
	case NotifAccountingSyncFailed:
		return "Bukku journal could not be pushed"
	case NotifOnboardingReminder:
		return "Property setup reminder"
	case NotifWebhookEndpointDisabled:
		return "Webhook endpoint disabled"
	case NotifOnlineRefundAttention:
		return "Online refund needs attention"
	case NotifAIKeyFailing:
		return "AI key stopped working"
	case NotifAICapNearlyReached:
		return "AI monthly cap nearly reached"
	case NotifAIThreadEscalated:
		return "Chat handed over"
	default:
		return string(t)
	}
}

func (t NotificationType) Description() string {
	switch t {
	case NotifGuestRequestOpened:
		return "Sent to eligible staff when a guest submits a request."
	case NotifGuestRequestAssigned:
		return "Sent to the staff member assigned to a request."
	case NotifBookingCreated:
		return "Sent to operations staff when a new stay is booked."
	case NotifCleaningAssigned:
		return "Sent to a cleaner when a turnover task is assigned to them."
	case NotifUnitNeedsMaintenance:
		return "Sent to staff who can block units when maintenance is flagged."
	case NotifPreCheckInCompleted:
		return "Sent to staff when a guest completes online pre-check-in and signs the card."
	case NotifNightAuditCompleted:
		return "Sent to night audit operators when a business date closes."
	case NotifChannelBookingReceived:
		return "Sent to reservations staff when an OTA booking arrives via Channex."
	case NotifChannelBookingCancelled:
		return "Sent to reservations staff when an OTA booking is cancelled."
	case NotifNearbyPlaceRemoved:
		return "Shown to the property owner when a nearby place is removed."
	case NotifChannelOverbooking:
		return "Sent to reservations staff when an OTA booking arrives with no free unit."
	case NotifChannelAlert:
		return "Sent to reservations staff when an OTA booking has an unmapped room or rate."
	case NotifAccountingSyncFailed:
		return "Sent to accounting managers when a daily journal needs attention."
	case NotifOnboardingReminder:
		return "Sent to property owners when setup has stalled."
	case NotifDoorLockFailed:
		return "Sent to staff with lock access when issuing or revoking a TTLock passcode fails."
	case NotifWebhookEndpointDisabled:
		return "Sent to property owners when an outgoing webhook endpoint is turned off automatically."
	case NotifOnlineRefundAttention:
		return "Sent to staff who can refund when Curlec refuses an online refund."
	case NotifAIKeyFailing:
		return "Sent to settings managers when OpenAI refuses the property's API key."
	case NotifAICapNearlyReached:
		return "Sent once a month to settings managers when AI spend reaches 80% of the monthly cap."
	case NotifAIThreadEscalated:
		return "Sent to reservations staff when a guest chat is handed over."
	default:
		return ""
	}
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
