package models

import (
	"time"

	"go.laravel.com/db"
)

type RegistrationCardStatus string

const (
	RegistrationDraft  RegistrationCardStatus = "draft"
	RegistrationSigned RegistrationCardStatus = "signed"
	RegistrationVoid   RegistrationCardStatus = "void"
)

func (s RegistrationCardStatus) Label() string {
	switch s {
	case RegistrationDraft:
		return "Draft"
	case RegistrationSigned:
		return "Signed"
	case RegistrationVoid:
		return "Void"
	default:
		return string(s)
	}
}

func (s RegistrationCardStatus) Tone() Tone {
	switch s {
	case RegistrationDraft:
		return ToneWarning
	case RegistrationSigned:
		return ToneSuccess
	case RegistrationVoid:
		return ToneDanger
	default:
		return ToneNeutral
	}
}

func (s RegistrationCardStatus) Badge() Badge {
	return Badge{Value: string(s), Label: s.Label(), Tone: s.Tone()}
}

func (s RegistrationCardStatus) CanTransitionTo(next RegistrationCardStatus) bool {
	switch s {
	case RegistrationDraft:
		return next == RegistrationSigned || next == RegistrationVoid
	case RegistrationSigned:
		return next == RegistrationVoid
	default:
		return false
	}
}

type TermsDocumentKind string

const (
	TermsKindRegistration       TermsDocumentKind = "registration_terms"
	TermsKindConfirmationLetter TermsDocumentKind = "confirmation_letter"
)

func (k TermsDocumentKind) Valid() bool {
	return k == TermsKindRegistration || k == TermsKindConfirmationLetter
}

func (k TermsDocumentKind) Label() string {
	switch k {
	case TermsKindRegistration:
		return "Registration terms"
	case TermsKindConfirmationLetter:
		return "Confirmation letter"
	default:
		return string(k)
	}
}

type TermsDocument struct {
	ID         int64             `json:"id"`
	PropertyID int64             `json:"property_id"`
	Kind       TermsDocumentKind `json:"kind" db:",default"`
	Name       string            `json:"name"`
	IsDefault  bool              `json:"is_default" db:",default"`
	CreatedAt  time.Time         `json:"created_at"`
	UpdatedAt  time.Time         `json:"updated_at"`
}

type RegistrationCardTerms struct {
	ID              int64      `json:"id"`
	PropertyID      int64      `json:"property_id"`
	TermsDocumentID int64      `json:"terms_document_id"`
	Locale          string     `json:"locale" db:",default"`
	Version         int        `json:"version" db:",default"`
	Title           string     `json:"title"`
	Body            string     `json:"body"`
	IsActive        bool       `json:"is_active" db:",default"`
	PublishedAt     *time.Time `json:"published_at"`
	PublishedBy     *int64     `json:"published_by"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

type RegistrationCardTermItem struct {
	ID       int64  `json:"id"`
	TermsID  int64  `json:"terms_id"`
	Position int    `json:"position" db:",default"`
	Label    string `json:"label"`
}

type RegistrationCardSnapshot struct {
	PropertyName        string   `json:"propertyName"`
	CardNumber          string   `json:"cardNumber"`
	StayReference       string   `json:"stayReference"`
	UnitName            string   `json:"unitName"`
	UnitTypeName        string   `json:"unitTypeName"`
	ArrivalDate         string   `json:"arrivalDate"`
	DepartureDate       string   `json:"departureDate"`
	GuestName           string   `json:"guestName"`
	GuestEmail          string   `json:"guestEmail,omitempty"`
	GuestPhone          string   `json:"guestPhone,omitempty"`
	NationalityCode     string   `json:"nationalityCode,omitempty"`
	MaskedID            string   `json:"maskedId,omitempty"`
	IDDocType           string   `json:"idDocType,omitempty"`
	VehiclePlate        string   `json:"vehiclePlate,omitempty"`
	ExpectedArrivalTime string   `json:"expectedArrivalTime,omitempty"`
	Remarks             string   `json:"remarks,omitempty"`
	TermsDocumentName   string   `json:"termsDocumentName,omitempty"`
	TermsLocale         string   `json:"termsLocale,omitempty"`
	TermsVersion        int      `json:"termsVersion,omitempty"`
	TermsTitle          string   `json:"termsTitle"`
	TermsBody           string   `json:"termsBody"`
	TickedItems         []string `json:"tickedItems"`
	SignerName          string   `json:"signerName"`
	SignedAt            string   `json:"signedAt"`
}

type RegistrationCard struct {
	ID                  int64                              `json:"id"`
	PropertyID          int64                              `json:"property_id"`
	StayID              int64                              `json:"stay_id"`
	GuestID             int64                              `json:"guest_id"`
	Number              string                             `json:"number"`
	Status              RegistrationCardStatus             `json:"status" db:",default"`
	IdentityDocumentID  *int64                             `json:"identity_document_id"`
	TermsID             *int64                             `json:"terms_id"`
	VehiclePlate        *string                            `json:"vehicle_plate"`
	ExpectedArrivalTime *string                            `json:"expected_arrival_time"`
	Remarks             *string                            `json:"remarks"`
	MarketingConsent    bool                               `json:"marketing_consent" db:",default"`
	SignerName          *string                            `json:"signer_name"`
	SignedAt            *time.Time                         `json:"signed_at"`
	SignaturePath       *string                            `json:"-"`
	VoidReason          *string                            `json:"void_reason"`
	VoidedAt            *time.Time                         `json:"voided_at"`
	VoidedBy            *int64                             `json:"voided_by"`
	Snapshot            *db.JSON[RegistrationCardSnapshot] `json:"snapshot"`
	CreatedAt           time.Time                          `json:"created_at"`
	UpdatedAt           time.Time                          `json:"updated_at"`
}
