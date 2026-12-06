package models

type GuestRequestType string

const (
	GuestRequestHousekeeping GuestRequestType = "housekeeping"
	GuestRequestMaintenance  GuestRequestType = "maintenance"
	GuestRequestComplaint    GuestRequestType = "complaint"
	GuestRequestOther        GuestRequestType = "other"
)

func GuestRequestTypeOptions(checkedOut bool) []EnumOption {
	options := []EnumOption{{Value: string(GuestRequestComplaint), Label: "Complaint"}, {Value: string(GuestRequestOther), Label: "Other"}}
	if checkedOut {
		return options
	}
	return append([]EnumOption{{Value: string(GuestRequestHousekeeping), Label: "Housekeeping"}, {Value: string(GuestRequestMaintenance), Label: "Maintenance"}}, options...)
}

func (t GuestRequestType) Valid() bool {
	return t == GuestRequestHousekeeping || t == GuestRequestMaintenance || t == GuestRequestComplaint || t == GuestRequestOther
}

func (t GuestRequestType) Accepts(status StayStatus) bool {
	return status == StayCheckedIn || (status == StayCheckedOut && (t == GuestRequestComplaint || t == GuestRequestOther))
}
