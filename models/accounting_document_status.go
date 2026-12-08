package models

type AccountingDocumentStatus string

const (
	AccountingDocumentPending AccountingDocumentStatus = "pending"
	AccountingDocumentPushed  AccountingDocumentStatus = "pushed"
	AccountingDocumentFailed  AccountingDocumentStatus = "failed"
	AccountingDocumentVoided  AccountingDocumentStatus = "voided"
)

func (s AccountingDocumentStatus) Label() string {
	switch s {
	case AccountingDocumentPushed:
		return "Sent"
	case AccountingDocumentFailed:
		return "Needs attention"
	case AccountingDocumentVoided:
		return "Voided"
	default:
		return "Pending"
	}
}
