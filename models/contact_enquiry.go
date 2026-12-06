package models

import "time"

type EnquiryStatus string

const (
	EnquiryNew       EnquiryStatus = "new"
	EnquiryContacted EnquiryStatus = "contacted"
	EnquiryClosed    EnquiryStatus = "closed"
)

type ContactEnquiry struct {
	ID           int64         `json:"id"`
	PropertyName string        `json:"property_name"`
	Location     string        `json:"location"`
	Name         string        `json:"name"`
	Email        string        `json:"email"`
	Phone        string        `json:"phone"`
	UnitCount    int           `json:"unit_count"`
	Message      string        `json:"message"`
	Status       EnquiryStatus `json:"status" db:",default"`
	CreatedAt    time.Time     `json:"created_at"`
	UpdatedAt    time.Time     `json:"updated_at"`
}
