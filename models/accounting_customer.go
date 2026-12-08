package models

import "time"

type AccountingCustomer struct {
	ID            int64      `json:"id"`
	PropertyID    int64      `json:"property_id"`
	CompanyID     int64      `json:"company_id"`
	Provider      string     `json:"provider" db:",default"`
	CompanyDigest string     `json:"-"`
	ExternalID    *string    `json:"external_id"`
	SentAt        *time.Time `json:"-"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
}
