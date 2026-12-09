package models

type AIPlace string

const (
	AIPlaceConciergeLobby AIPlace = "concierge-lobby"
	AIPlaceConciergeStay  AIPlace = "concierge-stay"
	AIPlaceBookingEngine  AIPlace = "booking-engine"
	AIPlaceStaff          AIPlace = "staff"
	AIPlaceAPI            AIPlace = "api"
)

func (p AIPlace) Label() string {
	switch p {
	case AIPlaceConciergeLobby:
		return "Concierge lobby"
	case AIPlaceConciergeStay:
		return "Concierge stay"
	case AIPlaceBookingEngine:
		return "Booking website"
	case AIPlaceStaff:
		return "Staff"
	case AIPlaceAPI:
		return "Chat API"
	default:
		return string(p)
	}
}
