package models

type AccountingDocumentKind string

const (
	AccountingInvoice    AccountingDocumentKind = "invoice"
	AccountingCreditNote AccountingDocumentKind = "credit_note"
	AccountingReceipt    AccountingDocumentKind = "receipt"
)

func (k AccountingDocumentKind) Label() string {
	switch k {
	case AccountingCreditNote:
		return "Credit note"
	case AccountingReceipt:
		return "Receipt"
	default:
		return "Invoice"
	}
}
