package models

type GuestRequestType string

const (
	GuestRequestHousekeeping GuestRequestType = "housekeeping"
	GuestRequestMaintenance  GuestRequestType = "maintenance"
	GuestRequestComplaint    GuestRequestType = "complaint"
	GuestRequestOther        GuestRequestType = "other"
	GuestRequestCheckOut     GuestRequestType = "check_out"
	GuestRequestRefund       GuestRequestType = "refund"
)

func GuestRequestTypeOptions(checkedOut bool) []EnumOption {
	options := []EnumOption{{Value: string(GuestRequestComplaint), Label: "Complaint"}, {Value: string(GuestRequestOther), Label: "Other"}}
	if checkedOut {
		return options
	}
	return append([]EnumOption{{Value: string(GuestRequestHousekeeping), Label: "Housekeeping"}, {Value: string(GuestRequestMaintenance), Label: "Maintenance"}}, options...)
}

func (t GuestRequestType) Valid() bool {
	return t == GuestRequestHousekeeping || t == GuestRequestMaintenance || t == GuestRequestComplaint ||
		t == GuestRequestOther || t == GuestRequestCheckOut || t == GuestRequestRefund
}

func (t GuestRequestType) Accepts(status StayStatus) bool {
	if t == GuestRequestRefund {
		return status == StayCheckedOut
	}
	return status == StayCheckedIn || (status == StayCheckedOut && (t == GuestRequestComplaint || t == GuestRequestOther))
}

func StaffGuestRequestTypeOptions() []EnumOption {
	return append(GuestRequestTypeOptions(false), EnumOption{Value: string(GuestRequestCheckOut), Label: "Check-out"},
		EnumOption{Value: string(GuestRequestRefund), Label: "Refund"})
}
