package models

import (
	"time"

	"go.laravel.com/date"
)

type PackageUnit string

const (
	PackageUnitPerGuest PackageUnit = "per_guest"
	PackageUnitPerUnit  PackageUnit = "per_unit"
)

func (u PackageUnit) Label() string {
	switch u {
	case PackageUnitPerGuest:
		return "Per guest"
	case PackageUnitPerUnit:
		return "Per unit"
	default:
		return string(u)
	}
}

func (u PackageUnit) IsValid() bool {
	return u == PackageUnitPerGuest || u == PackageUnitPerUnit
}

func PackageUnitOptions() []EnumOption {
	return []EnumOption{
		{Value: string(PackageUnitPerGuest), Label: PackageUnitPerGuest.Label()},
		{Value: string(PackageUnitPerUnit), Label: PackageUnitPerUnit.Label()},
	}
}

type PackageDropOutPricing string

const (
	PackageDropOutKeepPrice PackageDropOutPricing = "keep_price"
	PackageDropOutReprice   PackageDropOutPricing = "reprice"
)

func (d PackageDropOutPricing) Label() string {
	switch d {
	case PackageDropOutKeepPrice:
		return "Keep the price (no refund)"
	case PackageDropOutReprice:
		return "Price the guests left at their tier"
	default:
		return string(d)
	}
}

func (d PackageDropOutPricing) IsValid() bool {
	return d == PackageDropOutKeepPrice || d == PackageDropOutReprice
}

func PackageDropOutPricingOptions() []EnumOption {
	return []EnumOption{
		{Value: string(PackageDropOutKeepPrice), Label: PackageDropOutKeepPrice.Label()},
		{Value: string(PackageDropOutReprice), Label: PackageDropOutReprice.Label()},
	}
}

type Weekday string

const (
	WeekdayMonday    Weekday = "monday"
	WeekdayTuesday   Weekday = "tuesday"
	WeekdayWednesday Weekday = "wednesday"
	WeekdayThursday  Weekday = "thursday"
	WeekdayFriday    Weekday = "friday"
	WeekdaySaturday  Weekday = "saturday"
	WeekdaySunday    Weekday = "sunday"
)

func AllWeekdays() []Weekday {
	return []Weekday{
		WeekdayMonday,
		WeekdayTuesday,
		WeekdayWednesday,
		WeekdayThursday,
		WeekdayFriday,
		WeekdaySaturday,
		WeekdaySunday,
	}
}

func (w Weekday) IsValid() bool {
	switch w {
	case WeekdayMonday, WeekdayTuesday, WeekdayWednesday, WeekdayThursday, WeekdayFriday, WeekdaySaturday, WeekdaySunday:
		return true
	default:
		return false
	}
}

func (w Weekday) Label() string {
	switch w {
	case WeekdayMonday:
		return "Monday"
	case WeekdayTuesday:
		return "Tuesday"
	case WeekdayWednesday:
		return "Wednesday"
	case WeekdayThursday:
		return "Thursday"
	case WeekdayFriday:
		return "Friday"
	case WeekdaySaturday:
		return "Saturday"
	case WeekdaySunday:
		return "Sunday"
	default:
		return string(w)
	}
}

func (w Weekday) ShortLabel() string {
	label := w.Label()
	if len(label) >= 3 {
		return label[:3]
	}
	return label
}

func (w Weekday) ISONumber() int {
	switch w {
	case WeekdayMonday:
		return 1
	case WeekdayTuesday:
		return 2
	case WeekdayWednesday:
		return 3
	case WeekdayThursday:
		return 4
	case WeekdayFriday:
		return 5
	case WeekdaySaturday:
		return 6
	case WeekdaySunday:
		return 7
	default:
		return 0
	}
}

func WeekdayOptions() []EnumOption {
	all := AllWeekdays()
	opts := make([]EnumOption, len(all))
	for i, w := range all {
		opts[i] = EnumOption{Value: string(w), Label: w.Label()}
	}
	return opts
}

func WeekdayForDate(d date.Date) Weekday {
	switch d.Weekday() {
	case time.Monday:
		return WeekdayMonday
	case time.Tuesday:
		return WeekdayTuesday
	case time.Wednesday:
		return WeekdayWednesday
	case time.Thursday:
		return WeekdayThursday
	case time.Friday:
		return WeekdayFriday
	case time.Saturday:
		return WeekdaySaturday
	default:
		return WeekdaySunday
	}
}

type PackageStayRole string

const (
	PackageStaySeller  PackageStayRole = "seller"
	PackageStayPartner PackageStayRole = "partner"
)
