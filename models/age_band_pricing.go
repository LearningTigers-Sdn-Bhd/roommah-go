package models

type AgeBandPricing string

const (
	AgePriceFree    AgeBandPricing = "free"
	AgePricePercent AgeBandPricing = "percent"
	AgePriceFixed   AgeBandPricing = "fixed"
)

func AgeBandPriceOptions() []EnumOption {
	return []EnumOption{
		{Value: string(AgePriceFree), Label: "Free"},
		{Value: string(AgePricePercent), Label: "Percentage of one-adult price"},
		{Value: string(AgePriceFixed), Label: "Fixed amount"},
	}
}
