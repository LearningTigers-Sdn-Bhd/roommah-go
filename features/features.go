package features

import (
	"context"

	"go.laravel.com/feature"

	"app/models"
)

func defaultOff(_ context.Context, _ *models.Property) (bool, error) {
	return false, nil
}

var (
	ChannelManager        = feature.Define("channel-manager", defaultOff)
	DoorLocks             = feature.Define("door-locks", defaultOff)
	BookingEngine         = feature.Define("booking-engine", defaultOff)
	EInvoicing            = feature.Define("e-invoicing", defaultOff)
	AccountingIntegration = feature.Define("accounting-integration", defaultOff)
	BedRoomTypes          = feature.Define("bed-room-types", defaultOff)
	AiAssistant           = feature.Define("ai-assistant", defaultOff)
	Kiosks                = feature.Define("kiosks", defaultOff)
)

var All = []feature.Definition{
	ChannelManager,
	DoorLocks,
	BookingEngine,
	EInvoicing,
	AccountingIntegration,
	BedRoomTypes,
	AiAssistant,
	Kiosks,
}

type Info struct {
	Name        string
	Label       string
	Description string
	Flag        *feature.Flag[*models.Property, bool]
}

func Catalog() []Info {
	return []Info{
		{Name: "channel-manager", Label: "Channel manager", Description: "Sync availability, rates, and OTA bookings via Channex.", Flag: ChannelManager},
		{Name: "door-locks", Label: "Door locks", Description: "Generate self check-in TTLock passcodes per stay.", Flag: DoorLocks},
		{Name: "booking-engine", Label: "Booking website", Description: "Direct booking microsite and online payment holds.", Flag: BookingEngine},
		{Name: "e-invoicing", Label: "E-invoicing", Description: "LHDN MyInvois submission for closed folios.", Flag: EInvoicing},
		{Name: "accounting-integration", Label: "Accounting sync", Description: "Daily journal export to accounting providers.", Flag: AccountingIntegration},
		{Name: "bed-room-types", Label: "Dorm beds", Description: "Sell shared dorm units per bed with bed-level housekeeping and channel sync.", Flag: BedRoomTypes},
		{Name: "ai-assistant", Label: "AI assistant", Description: "Guest and staff AI assistant using the property's own OpenAI key.", Flag: AiAssistant},
		{Name: "kiosks", Label: "Kiosks", Description: "Self check-in kiosks, pairing codes, walk-in holds and PIN delivery.", Flag: Kiosks},
	}
}

func Lookup(name string) (Info, bool) {
	for _, info := range Catalog() {
		if info.Name == name {
			return info, true
		}
	}

	return Info{}, false
}
