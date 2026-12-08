package models

import "fmt"

type StayType string

const (
	StayOvernight StayType = "overnight"
	StayDayUse    StayType = "day_use"
)

func (s StayType) Label() string {
	if s == StayDayUse {
		return "Day use"
	}
	return "Overnight"
}

func StayTypeOptions() []EnumOption {
	return []EnumOption{
		{Value: string(StayOvernight), Label: StayOvernight.Label()},
		{Value: string(StayDayUse), Label: StayDayUse.Label()},
	}
}

func (s Stay) IsDayUse() bool {
	return s.StayType == StayDayUse
}

func (s Stay) DayUseLabel() string {
	if !s.IsDayUse() || s.DayUseStart == nil || s.DayUseEnd == nil {
		return ""
	}
	return fmt.Sprintf("Day use · %dh", (*s.DayUseEnd-*s.DayUseStart)/60)
}

func (s Stay) DayUseHoursLabel() string {
	if s.DayUseLabel() == "" {
		return ""
	}
	return fmt.Sprintf("Day use · %s–%s", ClockLabel(*s.DayUseStart), ClockLabel(*s.DayUseEnd))
}

func ClockLabel(minutes int) string {
	return fmt.Sprintf("%02d:%02d", minutes/60, minutes%60)
}
