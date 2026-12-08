package models

import "go.laravel.com/date"

type InclusionStart string

const (
	InclusionStartArrivalDay      InclusionStart = "arrival_day"
	InclusionStartDayAfterArrival InclusionStart = "day_after_arrival"
)

func (s InclusionStart) Label() string {
	switch s {
	case InclusionStartArrivalDay:
		return "Arrival day"
	case InclusionStartDayAfterArrival:
		return "Day after arrival"
	default:
		return string(s)
	}
}

func (s InclusionStart) IsValid() bool {
	return s == InclusionStartArrivalDay || s == InclusionStartDayAfterArrival
}

func (s InclusionStart) FirstDate(arrival date.Date) date.Date {
	if s == InclusionStartDayAfterArrival {
		return arrival.AddDays(1)
	}
	return arrival
}

func InclusionStartOptions() []EnumOption {
	return []EnumOption{
		{Value: string(InclusionStartArrivalDay), Label: InclusionStartArrivalDay.Label()},
		{Value: string(InclusionStartDayAfterArrival), Label: InclusionStartDayAfterArrival.Label()},
	}
}

type InclusionEnd string

const (
	InclusionEndDepartureDay         InclusionEnd = "departure_day"
	InclusionEndNightBeforeDeparture InclusionEnd = "night_before_departure"
)

func (e InclusionEnd) Label() string {
	switch e {
	case InclusionEndDepartureDay:
		return "Departure day"
	case InclusionEndNightBeforeDeparture:
		return "Night before departure"
	default:
		return string(e)
	}
}

func (e InclusionEnd) IsValid() bool {
	return e == InclusionEndDepartureDay || e == InclusionEndNightBeforeDeparture
}

func (e InclusionEnd) LastDate(departure date.Date) date.Date {
	if e == InclusionEndNightBeforeDeparture {
		return departure.AddDays(-1)
	}
	return departure
}

func InclusionEndOptions() []EnumOption {
	return []EnumOption{
		{Value: string(InclusionEndDepartureDay), Label: InclusionEndDepartureDay.Label()},
		{Value: string(InclusionEndNightBeforeDeparture), Label: InclusionEndNightBeforeDeparture.Label()},
	}
}
