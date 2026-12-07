package models

type DiscountType string

const (
	DiscountPercent DiscountType = "percent"
	DiscountFixed   DiscountType = "fixed"
	DiscountOpen    DiscountType = "open"
)

func DiscountTypeOptions() []EnumOption {
	return []EnumOption{
		{Value: string(DiscountPercent), Label: "Percentage"},
		{Value: string(DiscountFixed), Label: "Fixed amount"},
		{Value: string(DiscountOpen), Label: "Enter when used"},
	}
}
