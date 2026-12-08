package pdfdoc

import "go.laravel.com/numeric"

type ArReceiptDocument struct {
	Number, Property, Company, Footer                 string
	ReceivedOn, Receiver, Method, Reference, Currency string
	Letterhead                                        []string
	Amount                                            numeric.Decimal
	Void                                              bool
}

func RenderArReceipt(receipt ArReceiptDocument) ([]byte, error) {
	header := append([]string{receipt.Property}, receipt.Letterhead...)
	status := receipt.Number
	if receipt.Void {
		status += " · VOID"
	}
	rows := [][]string{
		{"Received from", receipt.Company},
		{"Received on", receipt.ReceivedOn},
		{"Payment method", receipt.Method},
	}
	if receipt.Reference != "" {
		rows = append(rows, []string{"Reference", receipt.Reference})
	}
	rows = append(rows, []string{"Received by", receipt.Receiver})
	return Render(Document{
		Title: "Receipt", Subtitle: status, Header: header, Footer: receipt.Footer,
		Tables: []Table{{
			Title:   "Received against the city ledger",
			Columns: []Column{{Heading: "Description"}, {Heading: "Value"}},
			Rows:    rows, Totals: []string{"Amount", receipt.Currency + " " + receipt.Amount.Round(2).String()},
		}},
	})
}
