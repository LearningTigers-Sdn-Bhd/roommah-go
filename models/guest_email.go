package models

import "time"

type GuestEmailKind string

const (
	EmailBookingConfirmation GuestEmailKind = "booking_confirmation"
	EmailBookingCancellation GuestEmailKind = "booking_cancellation"
	EmailPreArrival          GuestEmailKind = "pre_arrival"
	EmailCheckInDetails      GuestEmailKind = "check_in_details"
	EmailReceipt             GuestEmailKind = "receipt"
)

func AllGuestEmailKinds() []GuestEmailKind {
	return []GuestEmailKind{
		EmailBookingConfirmation,
		EmailBookingCancellation,
		EmailPreArrival,
		EmailCheckInDetails,
		EmailReceipt,
	}
}

func IsValidGuestEmailKind(k GuestEmailKind) bool {
	for _, valid := range AllGuestEmailKinds() {
		if valid == k {
			return true
		}
	}
	return false
}

func (k GuestEmailKind) Label() string {
	switch k {
	case EmailBookingCancellation:
		return "Booking cancellation"
	case EmailBookingConfirmation:
		return "Booking confirmation"
	case EmailPreArrival:
		return "Pre-arrival reminder"
	case EmailCheckInDetails:
		return "Check-in details"
	case EmailReceipt:
		return "Payment receipt"
	default:
		return string(k)
	}
}

func (k GuestEmailKind) SentWhen() string {
	switch k {
	case EmailBookingCancellation:
		return "Queued when a guest cancels an online booking."
	case EmailBookingConfirmation:
		return "Queued when a booking is created or resent by staff."
	case EmailPreArrival:
		return "Queued the day before arrival or sent by staff with the pre-check-in link."
	case EmailCheckInDetails:
		return "Queued on check-in or sent by staff before arrival."
	case EmailReceipt:
		return "Queued when a payment is recorded, on check-out, or resent by staff."
	default:
		return ""
	}
}

func (k GuestEmailKind) DefaultSubject() string {
	switch k {
	case EmailBookingCancellation:
		return "Booking cancelled: {reference} at {property_name}"
	case EmailBookingConfirmation:
		return "Booking confirmed: {reference} at {property_name}"
	case EmailPreArrival:
		return "Prepare for your stay at {property_name} ({reference})"
	case EmailCheckInDetails:
		return "Your check-in details for {property_name} ({reference})"
	case EmailReceipt:
		return "Receipt for your stay at {property_name} ({reference})"
	default:
		return "Update for {reference}"
	}
}

func (k GuestEmailKind) DefaultBody() string {
	switch k {
	case EmailBookingCancellation:
		return "Hello {guest_name},\n\nYour booking {reference} at {property_name} is cancelled. Your expected refund is {amount}."
	case EmailBookingConfirmation:
		return "Hello {guest_name},\n\nYour booking {reference} at {property_name} is confirmed for {arrival_date} to {departure_date}.\n\nWe look forward to hosting you."
	case EmailPreArrival:
		return "Hello {guest_name},\n\nYour stay at {property_name} starts on {arrival_date}. Please complete your online pre-check-in before you arrive."
	case EmailCheckInDetails:
		return "Hello {guest_name},\n\nWelcome to {property_name}. Your unit {unit_name} is ready for your stay from {arrival_date} to {departure_date}."
	case EmailReceipt:
		return "Hello {guest_name},\n\nThank you for your payment of {amount} for booking {reference} at {property_name}."
	default:
		return "Hello {guest_name},"
	}
}

func GuestEmailPlaceholders() []string {
	return []string{
		"{guest_name}",
		"{property_name}",
		"{reference}",
		"{unit_name}",
		"{arrival_date}",
		"{departure_date}",
		"{amount}",
		"{door_code}",
	}
}

type PropertyGuestEmail struct {
	ID         int64          `json:"id"`
	PropertyID int64          `json:"property_id"`
	Kind       GuestEmailKind `json:"kind"`
	Subject    string         `json:"subject"`
	Body       string         `json:"body"`
	CreatedAt  time.Time      `json:"created_at"`
	UpdatedAt  time.Time      `json:"updated_at"`
}

type MailLogStatus string

const (
	MailLogQueued MailLogStatus = "queued"
	MailLogSent   MailLogStatus = "sent"
	MailLogFailed MailLogStatus = "failed"
)

type MailRecipientKind string

const (
	RecipientGuest MailRecipientKind = "guest"
	RecipientStaff MailRecipientKind = "staff"
)

// MailLog intentionally stores no guest personal data (no raw email, guest name, phone, or document number).
type MailLog struct {
	ID              int64             `json:"id"`
	PropertyID      int64             `json:"property_id"`
	StayID          *int64            `json:"stay_id"`
	RecipientKind   MailRecipientKind `json:"recipient_kind"`
	RecipientUserID *int64            `json:"recipient_user_id"`
	EmailType       string            `json:"email_type"`
	Status          MailLogStatus     `json:"status" db:",default"`
	IdempotencyKey  *string           `json:"idempotency_key"`
	TriggeredBy     *int64            `json:"triggered_by"`
	QueuedAt        time.Time         `json:"queued_at"`
	CreatedAt       time.Time         `json:"created_at"`
}
