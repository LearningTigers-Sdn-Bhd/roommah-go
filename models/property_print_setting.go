package models

type PropertyPrintSetting struct {
	ID                     int64   `json:"-"`
	PropertyID             int64   `json:"-"`
	ShowAddress            bool    `json:"show_address" db:",default"`
	ShowContact            bool    `json:"show_contact" db:",default"`
	ShowRegistrationNumber bool    `json:"show_registration_number" db:",default"`
	ShowTIN                bool    `json:"show_tin" db:",default"`
	Footer                 *string `json:"footer"`
	PaymentNotes           *string `json:"payment_notes"`
	InvoicePrefix          string  `json:"invoice_prefix" db:",default"`
	ReceiptPrefix          string  `json:"receipt_prefix" db:",default"`
	RefundPrefix           string  `json:"refund_prefix" db:",default"`
	CreditNotePrefix       string  `json:"credit_note_prefix" db:",default"`
}
