package models

import "strings"

type CompanyType string

const (
	CompanyCorporate   CompanyType = "corporate"
	CompanyTravelAgent CompanyType = "travel_agent"
	CompanyGovernment  CompanyType = "government"
)

func (t CompanyType) Valid() bool {
	return t == CompanyCorporate || t == CompanyTravelAgent || t == CompanyGovernment
}

func (t CompanyType) Label() string {
	switch t {
	case CompanyCorporate:
		return "Corporate"
	case CompanyTravelAgent:
		return "Travel agent"
	case CompanyGovernment:
		return "Government"
	default:
		return string(t)
	}
}

func CompanyTypeOptions() []EnumOption {
	return []EnumOption{
		{Value: string(CompanyCorporate), Label: CompanyCorporate.Label()},
		{Value: string(CompanyTravelAgent), Label: CompanyTravelAgent.Label()},
		{Value: string(CompanyGovernment), Label: CompanyGovernment.Label()},
	}
}

func ParseCompanyType(raw string) (CompanyType, bool) {
	key := strings.ToLower(strings.TrimSpace(raw))
	switch key {
	case "corporate":
		return CompanyCorporate, true
	case "travel_agent", "travel agent":
		return CompanyTravelAgent, true
	case "government":
		return CompanyGovernment, true
	default:
		return "", false
	}
}
