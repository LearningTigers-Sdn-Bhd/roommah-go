package models

import "time"

type CompanyRatePlan struct {
	ID         int64     `json:"id"`
	CompanyID  int64     `json:"company_id"`
	PropertyID int64     `json:"property_id"`
	RatePlanID int64     `json:"rate_plan_id"`
	AtDesk     bool      `json:"at_desk" db:",default"`
	InPortal   bool      `json:"in_portal" db:",default"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}
