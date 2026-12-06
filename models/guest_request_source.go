package models

type GuestRequestSource string

const (
	GuestRequestInPerson GuestRequestSource = "in_person"
	GuestRequestPhone    GuestRequestSource = "phone"
	GuestRequestMessage  GuestRequestSource = "message"
	GuestRequestGuestApp GuestRequestSource = "guest_app"
)

func GuestRequestSourceOptions() []EnumOption {
	return []EnumOption{
		{Value: string(GuestRequestInPerson), Label: "In person"},
		{Value: string(GuestRequestPhone), Label: "Phone"},
		{Value: string(GuestRequestMessage), Label: "Message"},
	}
}
