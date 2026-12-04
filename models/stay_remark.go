package models

import "time"

type RemarkKind string

const (
	RemarkHousekeeping RemarkKind = "housekeeping"
	RemarkDietary      RemarkKind = "dietary"
	RemarkPackage      RemarkKind = "package"
	RemarkPayment      RemarkKind = "payment"
)

func AllRemarkKinds() []RemarkKind {
	return []RemarkKind{RemarkHousekeeping, RemarkDietary, RemarkPackage, RemarkPayment}
}

func IsValidRemarkKind(k RemarkKind) bool {
	switch k {
	case RemarkHousekeeping, RemarkDietary, RemarkPackage, RemarkPayment:
		return true
	default:
		return false
	}
}

type StayRemark struct {
	ID         int64      `json:"id"`
	PropertyID int64      `json:"property_id"`
	StayID     int64      `json:"stay_id"`
	Kind       RemarkKind `json:"kind"`
	Body       string     `json:"body"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`
}

type StayGuest struct {
	ID        int64 `json:"id"`
	StayID    int64 `json:"stay_id"`
	GuestID   int64 `json:"guest_id"`
	IsPrimary bool  `json:"is_primary" db:",default"`

	Guest *Guest `json:"guest,omitzero" model:"belongs_to"`
}
