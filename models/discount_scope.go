package models

type DiscountScope string

const (
	DiscountUnitOnly   DiscountScope = "unit_only"
	DiscountAllCharges DiscountScope = "all_charges"
	DiscountSelected   DiscountScope = "selected"
)

func DiscountScopeOptions() []EnumOption {
	return []EnumOption{
		{Value: string(DiscountUnitOnly), Label: "Unit only"},
		{Value: string(DiscountAllCharges), Label: "All charges"},
		{Value: string(DiscountSelected), Label: "Selected charges"},
	}
}
