package models

type PaymentStageKind string
type PaymentStageStatus string

const (
	PaymentStageFull    PaymentStageKind = "full"
	PaymentStageDeposit PaymentStageKind = "deposit"
	PaymentStageBalance PaymentStageKind = "balance"
)

const (
	PaymentStagePaid    PaymentStageStatus = "paid"
	PaymentStageProof   PaymentStageStatus = "proof"
	PaymentStageDue     PaymentStageStatus = "due"
	PaymentStageOverdue PaymentStageStatus = "overdue"
)

func (s PaymentStageStatus) Label() string {
	switch s {
	case PaymentStagePaid:
		return "Paid"
	case PaymentStageProof:
		return "Proof received"
	case PaymentStageOverdue:
		return "Overdue"
	default:
		return "Due"
	}
}
