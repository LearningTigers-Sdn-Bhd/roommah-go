package models

import (
	"time"

	"go.laravel.com/date"
)

type Gender string

const (
	GenderMale   Gender = "male"
	GenderFemale Gender = "female"
)

func IsValidGender(g Gender) bool {
	return g == GenderMale || g == GenderFemale
}

type Guest struct {
	TaxNumberEncrypted *string    `json:"-"`
	BillingPostcode    *string    `json:"-"`
	BillingState       *string    `json:"-"`
	ID                 int64      `json:"id"`
	PropertyID         int64      `json:"property_id"`
	Name               string     `json:"name"`
	NameKey            *string    `json:"name_key"`
	MergedIntoID       *int64     `json:"merged_into_id"`
	Email              *string    `json:"email"`
	Phone              *string    `json:"phone"`
	NationalityCode    *string    `json:"nationality_code"`
	DateOfBirth        *date.Date `json:"date_of_birth"`
	Gender             *Gender    `json:"gender"`
	AddressLine1       *string    `json:"address_line1"`
	City               *string    `json:"city"`
	CountryCode        *string    `json:"country_code"`
	PreferredLocale    *Locale    `json:"preferred_locale"`
	IsVIP              bool       `json:"is_vip" db:",default"`
	BlacklistedAt      *time.Time `json:"blacklisted_at"`
	BlacklistReason    *string    `json:"blacklist_reason"`
	AnonymizedAt       *time.Time `json:"anonymized_at"`
	CreatedAt          time.Time  `json:"created_at"`
	UpdatedAt          time.Time  `json:"updated_at"`

	Property *Property `json:"property,omitzero" model:"belongs_to"`
}

func (g Guest) IsAnonymized() bool {
	return g.AnonymizedAt != nil
}

func (g Guest) IsBlacklisted() bool {
	return g.BlacklistedAt != nil
}

type GuestNote struct {
	ID         int64     `json:"id"`
	PropertyID int64     `json:"property_id"`
	GuestID    int64     `json:"guest_id"`
	AuthorID   *int64    `json:"author_id"`
	Body       string    `json:"body"`
	CreatedAt  time.Time `json:"created_at"`
}
