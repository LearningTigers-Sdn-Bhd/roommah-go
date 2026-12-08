package models

import (
	"time"

	"go.laravel.com/date"
)

type IdentityDocumentType string

const (
	DocMyKad    IdentityDocumentType = "mykad"
	DocPassport IdentityDocumentType = "passport"
	DocOther    IdentityDocumentType = "other"
)

func (t IdentityDocumentType) Label() string {
	switch t {
	case DocMyKad:
		return "MyKad"
	case DocPassport:
		return "Passport"
	case DocOther:
		return "Other"
	default:
		return string(t)
	}
}

func IsValidIdentityDocumentType(t IdentityDocumentType) bool {
	return t == DocMyKad || t == DocPassport || t == DocOther
}

func (t IdentityDocumentType) DefaultIssuingCountry() *string {
	if t == DocMyKad {
		my := "MY"
		return &my
	}
	return nil
}

func (t IdentityDocumentType) FormatNumber(normalized string) string {
	if t == DocMyKad && len(normalized) == 12 {
		return normalized[:6] + "-" + normalized[6:8] + "-" + normalized[8:]
	}
	return normalized
}

type GuestIdentityDocument struct {
	ID                 int64                `json:"id"`
	PropertyID         int64                `json:"property_id"`
	GuestID            int64                `json:"guest_id"`
	DocType            IdentityDocumentType `json:"doc_type"`
	NumberEncrypted    string               `json:"-"`
	NumberBlindIndex   string               `json:"-"`
	NumberLast4        string               `json:"number_last4"`
	IssuingCountryCode *string              `json:"issuing_country_code"`
	ExpiresOn          *date.Date           `json:"expires_on"`
	FrontScanPath      *string              `json:"-"`
	FrontScanMime      *string              `json:"-"`
	BackScanPath       *string              `json:"-"`
	BackScanMime       *string              `json:"-"`
	CreatedAt          time.Time            `json:"created_at"`
	UpdatedAt          time.Time            `json:"updated_at"`
}

func (d GuestIdentityDocument) MaskedNumber() string {
	return "•••• " + d.NumberLast4
}

func (d GuestIdentityDocument) HasFrontScan() bool {
	return d.FrontScanPath != nil && *d.FrontScanPath != ""
}

func (d GuestIdentityDocument) HasBackScan() bool {
	return d.BackScanPath != nil && *d.BackScanPath != ""
}

func IdentityDocumentOptions() []EnumOption {
	return []EnumOption{
		{Value: string(DocMyKad), Label: DocMyKad.Label()},
		{Value: string(DocPassport), Label: DocPassport.Label()},
		{Value: string(DocOther), Label: DocOther.Label()},
	}
}
