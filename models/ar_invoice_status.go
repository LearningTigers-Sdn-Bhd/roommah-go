package models

type ArInvoiceStatus string

const (
	ArInvoiceOpen    ArInvoiceStatus = "open"
	ArInvoiceSettled ArInvoiceStatus = "settled"
	ArInvoiceVoid    ArInvoiceStatus = "void"
)

func (s ArInvoiceStatus) Badge() Badge {
	switch s {
	case ArInvoiceOpen:
		return Badge{Value: string(s), Label: "Open", Tone: ToneWarning}
	case ArInvoiceSettled:
		return Badge{Value: string(s), Label: "Settled", Tone: ToneSuccess}
	default:
		return Badge{Value: string(s), Label: "Void", Tone: ToneNeutral}
	}
}

func (s ArInvoiceStatus) CanTransitionTo(next ArInvoiceStatus, kind ArInvoiceType) bool {
	switch s {
	case ArInvoiceOpen:
		return kind == ArInvoiceSale && (next == ArInvoiceSettled || next == ArInvoiceVoid)
	case ArInvoiceSettled:
		return (kind == ArInvoiceSale && next == ArInvoiceOpen) || (kind == ArCreditNote && next == ArInvoiceVoid)
	default:
		return false
	}
}
