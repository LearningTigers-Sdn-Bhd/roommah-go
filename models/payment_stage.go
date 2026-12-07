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
	PaymentStageDue     PaymentStageStatus = "due"
	PaymentStageOverdue PaymentStageStatus = "overdue"
)
