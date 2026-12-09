package models

import (
	"fmt"
	"strings"
)

// FacilityRateBasis is what a facility's price is for. Quantity turns a booking into the units it is charged for.
type FacilityRateBasis string

const (
	RateBasisDay     FacilityRateBasis = "day"
	RateBasisSession FacilityRateBasis = "session"
	RateBasisHour    FacilityRateBasis = "hour"
	RateBasisEach    FacilityRateBasis = "each"
)

func (b FacilityRateBasis) Valid() bool {
	return b == RateBasisDay || b == RateBasisSession || b == RateBasisHour || b == RateBasisEach
}

// Label reads "Per item" or "Per person" for Each, following how the facility is booked.
func (b FacilityRateBasis) Label(bookedBy FacilityBookedBy) string {
	switch b {
	case RateBasisDay:
		return "Per day"
	case RateBasisSession:
		return "Per session"
	case RateBasisHour:
		return "Per hour"
	}
	if bookedBy == FacilityByPerson {
		return "Per person"
	}
	return "Per item"
}

func FacilityRateBasisOptions(bookedBy FacilityBookedBy) []EnumOption {
	out := make([]EnumOption, 0, 4)
	for _, b := range []FacilityRateBasis{RateBasisDay, RateBasisSession, RateBasisHour, RateBasisEach} {
		out = append(out, EnumOption{Value: string(b), Label: b.Label(bookedBy)})
	}
	return out
}

// Quantity is the units a booking is charged for. Items count for every basis; people count only for Each.
// Hours round up. A private booking is charged once.
func (b FacilityRateBasis) Quantity(startsAt, endsAt string, quantity int, bookedBy FacilityBookedBy, private bool) int {
	if private {
		return 1
	}
	if b.countsQuantity(bookedBy) {
		return b.timeUnits(startsAt, endsAt) * quantity
	}
	return b.timeUnits(startsAt, endsAt)
}

// Breakdown says how the charge adds up without the price: "3 items × 2 hours", "4 people", "Private · 6 people".
func (b FacilityRateBasis) Breakdown(startsAt, endsAt string, quantity int, bookedBy FacilityBookedBy, private bool) string {
	if private {
		return fmt.Sprintf("Private · %d %s", quantity, bookedBy.Unit(quantity))
	}
	var parts []string
	if b.countsQuantity(bookedBy) {
		parts = append(parts, fmt.Sprintf("%d %s", quantity, bookedBy.Unit(quantity)))
	}
	if b != RateBasisEach {
		units := b.timeUnits(startsAt, endsAt)
		word := map[FacilityRateBasis][2]string{RateBasisDay: {"day", "days"}, RateBasisSession: {"session", "sessions"}, RateBasisHour: {"hour", "hours"}}[b]
		if units == 1 {
			parts = append(parts, fmt.Sprintf("%d %s", units, word[0]))
		} else {
			parts = append(parts, fmt.Sprintf("%d %s", units, word[1]))
		}
	}
	return strings.Join(parts, " × ")
}

func (b FacilityRateBasis) countsQuantity(bookedBy FacilityBookedBy) bool {
	return b == RateBasisEach || bookedBy == FacilityByItem
}

func (b FacilityRateBasis) timeUnits(startsAt, endsAt string) int {
	if b != RateBasisHour {
		return 1
	}
	return (ClockMinutes(endsAt) - ClockMinutes(startsAt) + 59) / 60
}

// ClockMinutes turns "HH:MM" (or "HH:MM:SS") into minutes after midnight.
func ClockMinutes(clock string) int {
	var h, m int
	_, _ = fmt.Sscanf(clock, "%d:%d", &h, &m)
	return h*60 + m
}
