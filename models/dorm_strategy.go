package models

type DormStrategy string

const (
	DormStrategyBedAsUnit  DormStrategy = "bed_as_unit"
	DormStrategyNativeDorm DormStrategy = "native_dorm"
)

func (s DormStrategy) Label() string {
	switch s {
	case DormStrategyBedAsUnit:
		return "Bed as unit"
	case DormStrategyNativeDorm:
		return "Native dorm"
	default:
		return string(s)
	}
}

func (s DormStrategy) Valid() bool {
	return s == DormStrategyBedAsUnit || s == DormStrategyNativeDorm
}
