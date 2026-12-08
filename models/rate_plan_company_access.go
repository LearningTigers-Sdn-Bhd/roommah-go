package models

type RatePlanCompanyAccess string

const (
	RatePlanEveryone          RatePlanCompanyAccess = "everyone"
	RatePlanAllCompanies      RatePlanCompanyAccess = "all"
	RatePlanSelectedCompanies RatePlanCompanyAccess = "selected"
)

func (a RatePlanCompanyAccess) Valid() bool {
	return a == RatePlanEveryone || a == RatePlanAllCompanies || a == RatePlanSelectedCompanies
}

func RatePlanCompanyAccessOptions() []EnumOption {
	return []EnumOption{
		{Value: string(RatePlanEveryone), Label: "Everyone"},
		{Value: string(RatePlanAllCompanies), Label: "All companies"},
		{Value: string(RatePlanSelectedCompanies), Label: "Only these companies"},
	}
}
