package models

import "time"

type NotificationType string

const (
	NotifBookingCreated       NotificationType = "booking_created"
	NotifCleaningAssigned     NotificationType = "cleaning_assigned"
	NotifUnitNeedsMaintenance NotificationType = "unit_needs_maintenance"
	NotifPreCheckInCompleted  NotificationType = "pre_check_in_completed"
	NotifNightAuditCompleted  NotificationType = "night_audit_completed"
)

func AllNotificationTypes() []NotificationType {
	return []NotificationType{
		NotifBookingCreated,
		NotifCleaningAssigned,
		NotifUnitNeedsMaintenance,
		NotifPreCheckInCompleted,
		NotifNightAuditCompleted,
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
	default:
		return string(t)
	}
}

func (t NotificationType) Description() string {
	switch t {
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
