package models

import (
	"strings"
	"time"
)

type DefaultMealPeriod string

const (
	DefaultMealBreakfast DefaultMealPeriod = "breakfast"
	DefaultMealLunch     DefaultMealPeriod = "lunch"
	DefaultMealDinner    DefaultMealPeriod = "dinner"
)

func AllDefaultMealPeriods() []DefaultMealPeriod {
	return []DefaultMealPeriod{
		DefaultMealBreakfast,
		DefaultMealLunch,
		DefaultMealDinner,
	}
}

func (d DefaultMealPeriod) Label() string {
	switch d {
	case DefaultMealBreakfast:
		return "Breakfast"
	case DefaultMealLunch:
		return "Lunch"
	case DefaultMealDinner:
		return "Dinner"
	default:
		return string(d)
	}
}

func (d DefaultMealPeriod) StartsAt() string {
	switch d {
	case DefaultMealBreakfast:
		return "07:00"
	case DefaultMealLunch:
		return "12:00"
	case DefaultMealDinner:
		return "19:00"
	default:
		return ""
	}
}

func (d DefaultMealPeriod) EndsAt() string {
	switch d {
	case DefaultMealBreakfast:
		return "10:00"
	case DefaultMealLunch:
		return "14:30"
	case DefaultMealDinner:
		return "22:00"
	default:
		return ""
	}
}

func (d DefaultMealPeriod) InclusionStart() InclusionStart {
	if d == DefaultMealBreakfast {
		return InclusionStartDayAfterArrival
	}
	return InclusionStartArrivalDay
}

func (d DefaultMealPeriod) InclusionEnd() InclusionEnd {
	if d == DefaultMealDinner {
		return InclusionEndNightBeforeDeparture
	}
	return InclusionEndDepartureDay
}

func DefaultMealPeriodFromName(name string) (DefaultMealPeriod, bool) {
	trimmed := strings.ToLower(strings.TrimSpace(name))
	for _, item := range AllDefaultMealPeriods() {
		if strings.ToLower(item.Label()) == trimmed {
			return item, true
		}
	}
	return "", false
}

type MealPeriod struct {
	ID         int64     `json:"id"`
	PropertyID int64     `json:"-"`
	Name       string    `json:"name"`
	StartsAt   string    `json:"starts_at"`
	EndsAt     string    `json:"ends_at"`
	Active     bool      `json:"active" db:",default"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`

	Property *Property `json:"property,omitzero" model:"belongs_to"`
}

// MealInclusion describes one meal-serving inclusion on a rate plan for entitlement resolution.
type MealInclusion struct {
	MealPeriodID       int64
	MealPeriodStartsAt string
	MealPeriodEndsAt   string
	StartsOn           InclusionStart
	EndsOn             InclusionEnd
}
