package models

import "slices"

type WebhookEvent string

const (
	WebhookBookingCreated         WebhookEvent = "booking.created"
	WebhookBookingUpdated         WebhookEvent = "booking.updated"
	WebhookBookingCancelled       WebhookEvent = "booking.cancelled"
	WebhookBookingNoShow          WebhookEvent = "booking.no_show"
	WebhookStayCheckedIn          WebhookEvent = "stay.checked_in"
	WebhookStayCheckedOut         WebhookEvent = "stay.checked_out"
	WebhookStayWelcomeReady       WebhookEvent = "stay.welcome_ready"
	WebhookPaymentReceived        WebhookEvent = "payment.received"
	WebhookPaymentRefunded        WebhookEvent = "payment.refunded"
	WebhookFolioClosed            WebhookEvent = "folio.closed"
	WebhookGuestCreated           WebhookEvent = "guest.created"
	WebhookGuestUpdated           WebhookEvent = "guest.updated"
	WebhookGuestMerged            WebhookEvent = "guest.merged"
	WebhookGuestAnonymized        WebhookEvent = "guest.anonymized"
	WebhookRoomCleaned            WebhookEvent = "room.cleaned"
	WebhookRoomMaintenanceFlagged WebhookEvent = "room.maintenance_flagged"
	WebhookNightAuditCompleted    WebhookEvent = "night_audit.completed"
	WebhookChannelAlert           WebhookEvent = "channel.alert"
	WebhookAIEscalated            WebhookEvent = "ai.escalated"
)

type WebhookEventOption struct {
	Value WebhookEvent `json:"value"`
	Label string       `json:"label"`
	Group string       `json:"group"`
}

var webhookEventOptions = []WebhookEventOption{
	{WebhookBookingCreated, "Booking created", "Booking"},
	{WebhookBookingUpdated, "Booking updated", "Booking"},
	{WebhookBookingCancelled, "Booking cancelled", "Booking"},
	{WebhookBookingNoShow, "Booking no-show", "Booking"},
	{WebhookStayCheckedIn, "Checked in", "Stay"},
	{WebhookStayCheckedOut, "Checked out", "Stay"},
	{WebhookStayWelcomeReady, "Welcome ready", "Stay"},
	{WebhookPaymentReceived, "Payment received", "Payment"},
	{WebhookPaymentRefunded, "Payment refunded", "Payment"},
	{WebhookFolioClosed, "Folio closed", "Payment"},
	{WebhookGuestCreated, "Guest created", "Guest"},
	{WebhookGuestUpdated, "Guest updated", "Guest"},
	{WebhookGuestMerged, "Guests merged", "Guest"},
	{WebhookGuestAnonymized, "Guest anonymized", "Guest"},
	{WebhookRoomCleaned, "Unit cleaned", "Housekeeping"},
	{WebhookRoomMaintenanceFlagged, "Unit needs maintenance", "Housekeeping"},
	{WebhookNightAuditCompleted, "Night audit completed", "Operations"},
	{WebhookChannelAlert, "Channel alert", "Operations"},
	{WebhookAIEscalated, "AI chat handed over", "AI assistant"},
}

func WebhookEventOptions() []WebhookEventOption { return slices.Clone(webhookEventOptions) }

func (e WebhookEvent) Valid() bool {
	return slices.ContainsFunc(webhookEventOptions, func(o WebhookEventOption) bool { return o.Value == e })
}
