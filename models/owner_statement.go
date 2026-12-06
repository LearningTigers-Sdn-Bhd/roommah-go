package models

import (
	"fmt"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/numeric"
)

type OwnerStatementStatus string

const (
	OwnerStatementIssued     OwnerStatementStatus = "issued"
	OwnerStatementSuperseded OwnerStatementStatus = "superseded"
	OwnerStatementArchived   OwnerStatementStatus = "archived"
)

func (s OwnerStatementStatus) Label() string {
	switch s {
	case OwnerStatementIssued:
		return "Issued"
	case OwnerStatementSuperseded:
		return "Superseded"
	case OwnerStatementArchived:
		return "Archived"
	default:
		return string(s)
	}
}

func (s OwnerStatementStatus) Tone() Tone {
	switch s {
	case OwnerStatementIssued:
		return ToneSuccess
	case OwnerStatementSuperseded:
		return ToneWarning
	case OwnerStatementArchived:
		return ToneNeutral
	default:
		return ToneNeutral
	}
}

func (s OwnerStatementStatus) Badge() Badge {
	return Badge{Value: string(s), Label: s.Label(), Tone: s.Tone()}
}

type OwnerStatementCostItem struct {
	Name     string `json:"name"`
	Category string `json:"category"`
	Amount   string `json:"amount"`
}

type OwnerStatementSnapshotLine struct {
	FreeStayKind         FreeStayKind             `json:"freeStayKind,omitempty"`
	PeriodID             int64                    `json:"periodId"`
	UnitID               int64                    `json:"unitId"`
	UnitName             string                   `json:"unitName"`
	UnitTypeName         string                   `json:"unitTypeName"`
	OwnedFrom            string                   `json:"ownedFrom"`
	OwnedTo              string                   `json:"ownedTo"`
	Nights               int                      `json:"nights"`
	GrossRevenue         string                   `json:"grossRevenue"`
	OTACommission        string                   `json:"otaCommission"`
	Revenue              string                   `json:"revenue"`
	Costs                []OwnerStatementCostItem `json:"costs"`
	CostsTotal           string                   `json:"costsTotal"`
	Net                  string                   `json:"net"`
	ManagementFeePercent string                   `json:"managementFeePercent"`
	OwnershipSharePct    string                   `json:"ownershipSharePercent"`
	OwnerAmount          string                   `json:"ownerAmount"`
	ManagementFeeAmount  string                   `json:"managementFeeAmount"`
}

type OwnerStatementSnapshot struct {
	PropertyName        string                       `json:"propertyName"`
	Currency            string                       `json:"currency"`
	OwnerName           string                       `json:"ownerName"`
	Month               string                       `json:"month"`
	MonthLabel          string                       `json:"monthLabel"`
	RevenueBase         string                       `json:"revenueBase"`
	Lines               []OwnerStatementSnapshotLine `json:"lines"`
	TotalRevenue        string                       `json:"totalRevenue"`
	OTACommissionTotal  string                       `json:"otaCommissionTotal"`
	TotalCosts          string                       `json:"totalCosts"`
	TotalNet            string                       `json:"totalNet"`
	OwnerAmount         string                       `json:"ownerAmount"`
	ManagementFeeAmount string                       `json:"managementFeeAmount"`
	LedgerPaymentsTotal string                       `json:"ledgerPaymentsTotal"`
	LedgerRefundsTotal  string                       `json:"ledgerRefundsTotal"`
}

type OwnerStatement struct {
	ID                  int64                           `json:"id"`
	PropertyID          int64                           `json:"property_id"`
	UnitOwnerID         int64                           `json:"unit_owner_id"`
	Number              string                          `json:"number"`
	Month               date.Date                       `json:"month"`
	Revision            int                             `json:"revision"`
	Status              OwnerStatementStatus            `json:"status"`
	RevenueBase         OwnerRevenueBase                `json:"revenue_base"`
	TotalRevenue        numeric.Decimal                 `json:"total_revenue"`
	OTACommissionTotal  numeric.Decimal                 `json:"ota_commission_total"`
	TotalCosts          numeric.Decimal                 `json:"total_costs"`
	TotalNet            numeric.Decimal                 `json:"total_net"`
	ManagementFeeAmount numeric.Decimal                 `json:"management_fee_amount"`
	OwnerAmount         numeric.Decimal                 `json:"owner_amount"`
	LedgerPaymentsTotal numeric.Decimal                 `json:"ledger_payments_total"`
	LedgerRefundsTotal  numeric.Decimal                 `json:"ledger_refunds_total"`
	Snapshot            db.JSON[OwnerStatementSnapshot] `json:"snapshot"`
	IssuedAt            time.Time                       `json:"issued_at"`
	IssuedBy            *int64                          `json:"issued_by"`
	SupersededAt        *time.Time                      `json:"superseded_at"`
	SupersededByID      *int64                          `json:"superseded_by_id"`
	ArchivedAt          *time.Time                      `json:"archived_at"`
	ArchivedBy          *int64                          `json:"archived_by"`
	CreatedAt           time.Time                       `json:"created_at"`
	UpdatedAt           time.Time                       `json:"updated_at"`

	UnitOwner *UnitOwner `json:"unit_owner,omitzero" model:"belongs_to"`
}

func (s OwnerStatement) RevisionLabel() string {
	return fmt.Sprintf("Revision %d", s.Revision)
}

func (s OwnerStatement) IsRevised() bool {
	return s.Revision > 1
}
