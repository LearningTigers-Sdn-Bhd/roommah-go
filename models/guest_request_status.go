package models

type GuestRequestStatus string

const (
	GuestRequestOpen       GuestRequestStatus = "open"
	GuestRequestInProgress GuestRequestStatus = "in_progress"
	GuestRequestResolved   GuestRequestStatus = "resolved"
	GuestRequestCancelled  GuestRequestStatus = "cancelled"
)

func (s GuestRequestStatus) Active() bool {
	return s == GuestRequestOpen || s == GuestRequestInProgress
}

func (s GuestRequestStatus) Label() string {
	switch s {
	case GuestRequestOpen:
		return "Open"
	case GuestRequestInProgress:
		return "In progress"
	case GuestRequestResolved:
		return "Resolved"
	case GuestRequestCancelled:
		return "Cancelled"
	default:
		return string(s)
	}
}

func (s GuestRequestStatus) CanTransitionTo(next GuestRequestStatus) bool {
	switch s {
	case GuestRequestOpen:
		return next == GuestRequestInProgress || next == GuestRequestResolved || next == GuestRequestCancelled
	case GuestRequestInProgress:
		return next == GuestRequestOpen || next == GuestRequestResolved || next == GuestRequestCancelled
	case GuestRequestResolved, GuestRequestCancelled:
		return next == GuestRequestOpen
	default:
		return false
	}
}
