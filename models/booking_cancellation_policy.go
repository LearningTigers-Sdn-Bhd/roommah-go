package models

import "time"

type BookingCancellationMode string

const (
	BookingCancellationFree    BookingCancellationMode = "free"
	BookingCancellationPercent BookingCancellationMode = "percent"
	BookingCancellationFixed   BookingCancellationMode = "fixed"
)

type BookingCancellationBasis string

const (
	BookingCancellationWholeStay  BookingCancellationBasis = "stay"
	BookingCancellationFirstNight BookingCancellationBasis = "first_night"
)

func BookingCancellationModes() []EnumOption {
	return []EnumOption{{Value: "free", Label: "Free"}, {Value: "percent", Label: "Percentage"}, {Value: "fixed", Label: "Fixed amount"}}
}

func BookingCancellationBases() []EnumOption {
	return []EnumOption{{Value: "stay", Label: "Whole stay"}, {Value: "first_night", Label: "First night"}}
}

type BookingCancellationPolicy struct {
	ID         int64                    `json:"-"`
	PropertyID int64                    `json:"-"`
	Mode       BookingCancellationMode  `json:"mode"`
	Basis      BookingCancellationBasis `json:"basis"`
	Active     bool                     `json:"-"`
	CreatedAt  time.Time                `json:"-"`
}
