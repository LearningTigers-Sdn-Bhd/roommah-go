package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/feature"
)

type PropertyType string

const (
	PropertyHomestay          PropertyType = "homestay"
	PropertyServicedApartment PropertyType = "serviced_apartment"
	PropertyVacationRental    PropertyType = "vacation_rental"
	PropertyVilla             PropertyType = "villa"
	PropertyHotel             PropertyType = "hotel"
)

func PropertyTypeOptions() []EnumOption {
	return []EnumOption{
		{Value: string(PropertyHomestay), Label: "Homestay"},
		{Value: string(PropertyServicedApartment), Label: "Serviced apartment"},
		{Value: string(PropertyVacationRental), Label: "Vacation rental"},
		{Value: string(PropertyVilla), Label: "Villa"},
		{Value: string(PropertyHotel), Label: "Hotel"},
	}
}

type PropertyStatus string

const (
	PropertyOnboarding      PropertyStatus = "onboarding"
	PropertyPendingApproval PropertyStatus = "pending_approval"
	PropertyRejected        PropertyStatus = "rejected"
	PropertyLive            PropertyStatus = "live"
	PropertySuspended       PropertyStatus = "suspended"
)

func (s PropertyStatus) IsSetup() bool {
	return s == PropertyOnboarding || s == PropertyPendingApproval || s == PropertyRejected
}

func (s PropertyStatus) Label() string {
	switch s {
	case PropertyOnboarding:
		return "Onboarding"
	case PropertyPendingApproval:
		return "Pending approval"
	case PropertyRejected:
		return "Sent back"
	case PropertyLive:
		return "Live"
	case PropertySuspended:
		return "Suspended"
	default:
		return string(s)
	}
}

func (s PropertyStatus) Tone() Tone {
	switch s {
	case PropertyLive:
		return ToneSuccess
	case PropertyPendingApproval:
		return ToneWarning
	case PropertyRejected, PropertySuspended:
		return ToneDanger
	default:
		return ToneInfo
	}
}

func (s PropertyStatus) Badge() Badge {
	return Badge{Value: string(s), Label: s.Label(), Tone: s.Tone()}
}

type Property struct {
	ID                       int64           `json:"id"`
	PartnerID                *int64          `json:"partner_id"`
	PropertyGroupID          *int64          `json:"property_group_id"`
	Code                     string          `json:"code"`
	Name                     string          `json:"name"`
	PropertyType             *PropertyType   `json:"property_type"`
	Status                   PropertyStatus  `json:"status" db:",default"`
	Currency                 string          `json:"currency" db:",default"`
	CountryCode              string          `json:"country_code" db:",default"`
	BusinessDate             date.Date       `json:"business_date"`
	AddressLine1             *string         `json:"address_line1"`
	City                     *string         `json:"city"`
	StateCode                *string         `json:"state_code"`
	PostalCode               *string         `json:"postal_code"`
	ContactEmail             *string         `json:"contact_email"`
	ContactPhone             *string         `json:"contact_phone"`
	LegalName                *string         `json:"legal_name"`
	RegistrationNumber       *string         `json:"registration_number"`
	TIN                      *string         `json:"tin"`
	About                    *string         `json:"about"`
	OnboardingLastActivityAt *time.Time      `json:"onboarding_last_activity_at"`
	OnboardingReminderStage  int             `json:"-" db:",default"`
	WentLiveAt               *time.Time      `json:"went_live_at"`
	OnboardingStartedAt      *time.Time      `json:"onboarding_started_at"`
	SuspendedAt              *time.Time      `json:"suspended_at"`
	SuspendedFromStatus      *PropertyStatus `json:"suspended_from_status"`
	CreatedAt                time.Time       `json:"created_at"`
	UpdatedAt                time.Time       `json:"updated_at"`
}

func (p *Property) AllowsGatewaySettlement() bool {
	return p.Status == PropertyLive ||
		(p.Status == PropertySuspended && p.SuspendedFromStatus != nil && *p.SuspendedFromStatus == PropertyLive)
}

func (p *Property) FeatureScope() string {
	if p == nil {
		return ""
	}
	return feature.KeyOf("property", p.ID)
}

func AccessProperty(property *Property) auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		if user != nil && user.IsActive() && user.PropertyID != nil && *user.PropertyID == property.ID {
			return nil
		}

		return auth.DenyAsNotFound()
	}
}
