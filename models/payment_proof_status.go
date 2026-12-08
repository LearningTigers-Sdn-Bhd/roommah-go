package models

type PaymentProofStatus string

const (
	PaymentProofSubmitted PaymentProofStatus = "submitted"
	PaymentProofAccepted  PaymentProofStatus = "accepted"
	PaymentProofRejected  PaymentProofStatus = "rejected"
)

func (s PaymentProofStatus) Label() string {
	switch s {
	case PaymentProofSubmitted:
		return "Proof received"
	case PaymentProofAccepted:
		return "Accepted"
	case PaymentProofRejected:
		return "Rejected"
	default:
		return ""
	}
}

func (s PaymentProofStatus) CanTransitionTo(next PaymentProofStatus) bool {
	return s == PaymentProofSubmitted && (next == PaymentProofAccepted || next == PaymentProofRejected)
}
