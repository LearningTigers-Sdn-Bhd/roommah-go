package models

import "go.laravel.com/numeric"

type RatePlanChildPrice struct {
	ID         int64            `json:"id"`
	RatePlanID int64            `json:"rate_plan_id"`
	AgeGroupID int64            `json:"age_group_id"`
	Pricing    AgeBandPricing   `json:"pricing"`
	Value      *numeric.Decimal `json:"value"`
}
