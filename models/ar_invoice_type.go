package models

type ArInvoiceType string

const (
	ArInvoiceSale ArInvoiceType = "invoice"
	ArCreditNote  ArInvoiceType = "credit_note"
)

func (t ArInvoiceType) Label() string {
	if t == ArCreditNote {
		return "Credit note"
	}
	return "Invoice"
}

func (t ArInvoiceType) VoidPermission() Permission {
	if t == ArCreditNote {
		return PermCityLedgerCreditNote
	}
	return PermCityLedgerInvoice
}
