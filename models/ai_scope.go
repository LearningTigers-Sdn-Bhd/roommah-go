package models

import "time"

type AIScopeKind string

const (
	AIScopeKindPlace      AIScopeKind = "place"
	AIScopeKindCapability AIScopeKind = "capability"
)

type AIScope string

const (
	AIScopeConcierge     AIScope = "concierge"
	AIScopeBookingEngine AIScope = "booking-engine"
	AIScopeStaff         AIScope = "staff"
	AIScopeAPI           AIScope = "api"
	AIScopeUnitQuotes    AIScope = "unit-quotes"
	AIScopeStayDetails   AIScope = "stay-details"
	AIScopeGuestRequests AIScope = "guest-requests"
	AIScopeDailyNumbers  AIScope = "daily-numbers"
	AIScopeHowTo         AIScope = "how-to"
)

func AllAIScopes() []AIScope {
	return []AIScope{
		AIScopeConcierge,
		AIScopeBookingEngine,
		AIScopeStaff,
		AIScopeAPI,
		AIScopeUnitQuotes,
		AIScopeStayDetails,
		AIScopeGuestRequests,
		AIScopeDailyNumbers,
		AIScopeHowTo,
	}
}

func ParseAIScope(raw string) (AIScope, bool) {
	for _, scope := range AllAIScopes() {
		if string(scope) == raw {
			return scope, true
		}
	}
	return "", false
}

func (s AIScope) Label() string {
	switch s {
	case AIScopeConcierge:
		return "Concierge page"
	case AIScopeBookingEngine:
		return "Booking website"
	case AIScopeStaff:
		return "Staff (Ask Roommah)"
	case AIScopeAPI:
		return "Chat API (n8n)"
	case AIScopeUnitQuotes:
		return "Unit quotes"
	case AIScopeStayDetails:
		return "Stay details"
	case AIScopeGuestRequests:
		return "Guest requests"
	case AIScopeDailyNumbers:
		return "Daily numbers"
	case AIScopeHowTo:
		return "How-to"
	default:
		return string(s)
	}
}

func (s AIScope) Description() string {
	switch s {
	case AIScopeConcierge:
		return "Guests chat from the property guide and their stay link."
	case AIScopeBookingEngine:
		return "Visitors chat on the booking website."
	case AIScopeStaff:
		return "Staff ask how-to questions and today's numbers."
	case AIScopeAPI:
		return "n8n or another tool sends guest messages, for example from WhatsApp."
	case AIScopeUnitQuotes:
		return "Checks free units and prices, and sends a link to book."
	case AIScopeStayDetails:
		return "Tells a guest their dates, unit and balance due."
	case AIScopeGuestRequests:
		return "Sends cleaning, maintenance and complaint requests for a guest."
	case AIScopeDailyNumbers:
		return "Arrivals, departures, in-house and unpaid counts for staff."
	case AIScopeHowTo:
		return "Answers from the Roommah user guide."
	default:
		return ""
	}
}

func (s AIScope) Kind() AIScopeKind {
	switch s {
	case AIScopeConcierge, AIScopeBookingEngine, AIScopeStaff, AIScopeAPI:
		return AIScopeKindPlace
	default:
		return AIScopeKindCapability
	}
}

func (s AIScope) IsAdminOnly() bool {
	return s == AIScopeAPI
}

func (s AIScope) RequiredScope() *AIScope {
	switch s {
	case AIScopeStayDetails, AIScopeGuestRequests:
		return new(AIScopeConcierge)
	case AIScopeDailyNumbers, AIScopeHowTo:
		return new(AIScopeStaff)
	default:
		return nil
	}
}

func (s AIScope) Note() string {
	if parent := s.RequiredScope(); parent != nil {
		return "Works only while " + parent.Label() + " is on."
	}
	return ""
}

type PropertyAIScope struct {
	ID         int64     `json:"id"`
	PropertyID int64     `json:"property_id"`
	Scope      AIScope   `json:"scope"`
	Allowed    bool      `json:"allowed" db:",default"`
	Enabled    bool      `json:"enabled" db:",default"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

func (PropertyAIScope) TableName() string {
	return "property_ai_scopes"
}
