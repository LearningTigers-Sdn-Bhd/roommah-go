package inventory

import (
	"errors"
)

var (
	ErrNoAvailability            = errors.New("no units are available for the selected dates")
	ErrUnitNotAvailable          = errors.New("the selected unit is already booked for those dates")
	ErrInvalidStayDates          = errors.New("departure date must be after arrival date")
	ErrRatePlanMismatch          = errors.New("rate plan is inactive or does not belong to this unit type")
	ErrAdultsExceedUnitMax       = errors.New("adult count exceeds unit type maximum occupancy")
	ErrRestrictionBlocked        = errors.New("stay violates rate restrictions; an override permission and reason are required")
	ErrExternalReferenceRequired = errors.New("an external reference is required for OTA booking sources")
	ErrBookingSourceInvalid      = errors.New("selected booking source is invalid or inactive")
)
