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

func (p AIPlace) Scope() AIScope {
	switch p {
	case AIPlaceConciergeLobby, AIPlaceConciergeStay:
		return AIScopeConcierge
	case AIPlaceBookingEngine:
		return AIScopeBookingEngine
	case AIPlaceStaff:
		return AIScopeStaff
	default:
		return AIScopeAPI
	}
}

type AIChannel string

const (
	AIChannelWhatsApp  AIChannel = "whatsapp"
	AIChannelInstagram AIChannel = "instagram"
	AIChannelMessenger AIChannel = "messenger"
	AIChannelTelegram  AIChannel = "telegram"
	AIChannelOther     AIChannel = "other"
)

func (c AIChannel) Label() string {
	switch c {
	case AIChannelWhatsApp:
		return "WhatsApp"
	case AIChannelInstagram:
		return "Instagram"
	case AIChannelMessenger:
		return "Messenger"
	case AIChannelTelegram:
		return "Telegram"
	case AIChannelOther:
		return "Other"
	default:
		return string(c)
	}
}
