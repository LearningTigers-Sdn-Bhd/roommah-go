package ledger

import (
	"errors"
	"fmt"
)

// FacilityError is a refusal of a facility or event action. Code is stable for tests and the UI; Message is shown to staff.
type FacilityError struct {
	Code    string
	Message string
}

func (e *FacilityError) Error() string { return e.Message }

func facilityRefusal(code, format string, args ...any) error {
	return &FacilityError{Code: code, Message: fmt.Sprintf(format, args...)}
}

// FacilityRefusalCode is the refusal code of err, or "" when err is not a facility refusal.
func FacilityRefusalCode(err error) string {
	var refusal *FacilityError
	if errors.As(err, &refusal) {
		return refusal.Code
	}
	return ""
}

func errFacilityFull(name string) error {
	return facilityRefusal("facility_full", "%s is fully booked at that time. Pick another time or fewer places.", name)
}

var (
	errEventNotOpen        = facilityRefusal("event_not_open", "This event is completed or cancelled. Its bookings and details cannot change.")
	errBookingOutsideEvent = facilityRefusal("booking_outside_event", "Pick a date inside the event's dates, or change the event's dates first.")
	errFacilityFolioClosed = facilityRefusal("folio_not_open", "The folio is closed. Reopen it first, then try again.")
	errFolioNotOfOwner     = facilityRefusal("folio_not_of_owner", "Charge to an open folio of this reservation.")
	errStayNotLive         = facilityRefusal("stay_not_live", "This reservation is not confirmed or in house, so it takes no bookings.")
	errBookingCancelled    = facilityRefusal("facility_booking_cancelled", "This booking is cancelled. Book again instead.")
	errBookingPosted       = facilityRefusal("facility_booking_posted", "This booking is already on the folio. Only its notes and children can change. Cancel it and book again to change the rest.")
	errBookingAlreadyOn    = facilityRefusal("facility_booking_already_posted", "This booking is already on the folio.")
	errBookingTentative    = facilityRefusal("facility_booking_tentative", "This booking is Tentative. Confirm its event first, then post it.")
	errBookingTimes        = facilityRefusal("times_invalid", "Enter a start and end time on the same day, with the end after the start.")
	errFacilityNotFound    = facilityRefusal("facility_not_found", "Pick an activity or facility of this property.")
	errChildrenOverQty     = facilityRefusal("children_over_quantity", "Children cannot be more than the people booked.")
	errEventTentativeStart = facilityRefusal("event_tentative_started", "An event that starts on or before the business date cannot be Tentative. Choose Confirmed.")
	errEventDatesInvalid   = facilityRefusal("event_dates_invalid", "The last day cannot be before the first day.")
	errEventPayer          = facilityRefusal("event_payer", "Pick one payer: a guest of this property or a company.")
	errEventPaymentPurpose = facilityRefusal("event_payment_purpose", "An event folio takes no security deposit. Record it as an advance or a settlement.")
)

func errFacilityInactive(name string) error {
	return facilityRefusal("facility_inactive", "%s is turned off. Turn it on in Settings before you book it.", name)
}

func errSessionNotFound(name string) error {
	return facilityRefusal("facility_session_not_found", "Pick one of the sessions of %s.", name)
}

func errPrivateNotOffered(name string) error {
	return facilityRefusal("facility_private_not_offered", "%s has no private price, so it cannot be booked privately.", name)
}

func errChargedByHand(name string) error {
	return facilityRefusal("facility_charged_by_hand", "%s is charged by hand. Post the charge on the folio yourself.", name)
}
