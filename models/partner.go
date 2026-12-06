package models

import "time"

type PartnerStatus string

const (
	PartnerInvited   PartnerStatus = "invited"
	PartnerActive    PartnerStatus = "active"
	PartnerSuspended PartnerStatus = "suspended"
)

type Partner struct {
	ID                  int64         `json:"id"`
	Name                string        `json:"name"`
	CodePrefix          string        `json:"code_prefix"`
	SignupCode          string        `json:"signup_code"`
	Status              PartnerStatus `json:"status"`
	CanCreateProperties bool          `json:"can_create_properties" db:",default"`
	CreatedAt           time.Time     `json:"created_at"`
	UpdatedAt           time.Time     `json:"updated_at"`
}
