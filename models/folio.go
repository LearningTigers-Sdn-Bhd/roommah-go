package models

import "time"

type FolioStatus string

const (
	FolioOpen   FolioStatus = "open"
	FolioClosed FolioStatus = "closed"
	FolioVoided FolioStatus = "voided"
)

func (s FolioStatus) Label() string {
	switch s {
	case FolioOpen:
		return "Open"
	case FolioClosed:
		return "Closed"
	case FolioVoided:
		return "Voided"
	default:
		return string(s)
	}
}

func (s FolioStatus) Tone() Tone {
	switch s {
	case FolioOpen:
		return ToneSuccess
	case FolioClosed:
		return ToneNeutral
	case FolioVoided:
		return ToneDanger
	default:
		return ToneNeutral
	}
}

func (s FolioStatus) Badge() Badge {
	return Badge{Value: string(s), Label: s.Label(), Tone: s.Tone()}
}

func (s FolioStatus) CanTransitionTo(next FolioStatus) bool {
	switch s {
	case FolioOpen:
		return next == FolioClosed || next == FolioVoided
	case FolioClosed:
		return next == FolioOpen
	default:
		return false
	}
}

type Folio struct {
	ID                    int64       `json:"id"`
	PropertyID            int64       `json:"property_id"`
	StayID                *int64      `json:"stay_id"`
	MasterStayGroupID     *int64      `json:"master_stay_group_id"`
	ThirdPartyStayGroupID *int64      `json:"third_party_stay_group_id"`
	PayerCompanyID        *int64      `json:"payer_company_id"`
	PayerGuestID          *int64      `json:"payer_guest_id"`
	EventID               *int64      `json:"event_id"`
	Number                string      `json:"number"`
	InvoiceNumber         *string     `json:"invoice_number"`
	LegacyNumber          *string     `json:"legacy_number"`
	Status                FolioStatus `json:"status" db:",default"`
	ClosedAt              *time.Time  `json:"closed_at"`
	ClosedBy              *int64      `json:"closed_by"`
	VoidedAt              *time.Time  `json:"voided_at"`
	VoidedBy              *int64      `json:"voided_by"`
	VoidReason            *string     `json:"void_reason"`
	CreatedAt             time.Time   `json:"created_at"`
	UpdatedAt             time.Time   `json:"updated_at"`

	Property *Property   `json:"property,omitzero" model:"belongs_to"`
	Stay     *Stay       `json:"stay,omitzero" model:"belongs_to"`
	Lines    []FolioLine `json:"lines,omitzero" model:"has_many"`
	Payments []Payment   `json:"payments,omitzero" model:"has_many"`
}
