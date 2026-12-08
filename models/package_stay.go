package models

import (
	"time"

	"go.laravel.com/date"
)

type RatePlanPackageLeg struct {
	ID                int64     `json:"id"`
	PropertyID        int64     `json:"-"`
	RatePlanID        int64     `json:"rate_plan_id"`
	LegOrder          int       `json:"leg_order"`
	LegPropertyID     *int64    `json:"leg_property_id"`
	PartnerRatePlanID *int64    `json:"partner_rate_plan_id"`
	DefaultNights     int       `json:"default_nights"`
	ThirdPartyName    *string   `json:"third_party_name"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
}

type PackageStay struct {
	ID                int64           `json:"id"`
	PackageGroupID    string          `json:"package_group_id"`
	SellingStayID     int64           `json:"selling_stay_id"`
	SellingPropertyID int64           `json:"selling_property_id"`
	StayID            int64           `json:"stay_id"`
	PropertyID        int64           `json:"property_id"`
	Role              PackageStayRole `json:"role"`
	LegOrder          int             `json:"leg_order"`
	CreatedAt         time.Time       `json:"created_at"`
	UpdatedAt         time.Time       `json:"updated_at"`
}

type PackageExternalLeg struct {
	ID                 int64     `json:"id"`
	PropertyID         int64     `json:"-"`
	SellingStayID      int64     `json:"selling_stay_id"`
	LegOrder           int       `json:"leg_order"`
	HotelName          string    `json:"hotel_name"`
	ArrivalDate        date.Date `json:"arrival_date"`
	DepartureDate      date.Date `json:"departure_date"`
	ConfirmationNumber *string   `json:"confirmation_number"`
	Notes              *string   `json:"notes"`
	CreatedAt          time.Time `json:"created_at"`
	UpdatedAt          time.Time `json:"updated_at"`
}
