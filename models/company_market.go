package models

import "strings"

type CompanyMarket string

const (
	CompanyMarketLocal         CompanyMarket = "local"
	CompanyMarketInternational CompanyMarket = "international"
)

func (m CompanyMarket) Valid() bool {
	return m == CompanyMarketLocal || m == CompanyMarketInternational
}

func (m CompanyMarket) Label() string {
	switch m {
	case CompanyMarketLocal:
		return "Local"
	case CompanyMarketInternational:
		return "International"
	default:
		return string(m)
	}
}

func CompanyMarketOptions() []EnumOption {
	return []EnumOption{
		{Value: string(CompanyMarketLocal), Label: CompanyMarketLocal.Label()},
		{Value: string(CompanyMarketInternational), Label: CompanyMarketInternational.Label()},
	}
}

func ParseCompanyMarket(raw string) (CompanyMarket, bool) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "local":
		return CompanyMarketLocal, true
	case "international":
		return CompanyMarketInternational, true
	default:
		return "", false
	}
}
