package models

type SellUnit string

const (
	SellUnitUnit SellUnit = "unit"
	SellUnitBed  SellUnit = "bed"
)

func (s SellUnit) Label() string {
	switch s {
	case SellUnitUnit:
		return "Unit"
	case SellUnitBed:
		return "Bed"
	default:
		return string(s)
	}
}

func (s SellUnit) Valid() bool {
	return s == SellUnitUnit || s == SellUnitBed
}

func SellUnitOptions() []EnumOption {
	return []EnumOption{
		{Value: string(SellUnitUnit), Label: SellUnitUnit.Label()},
		{Value: string(SellUnitBed), Label: SellUnitBed.Label()},
	}
}
