package pdfdoc

import "go.laravel.com/numeric"

type ArDocument struct {
	Title, Number, Property, Currency, Issued, Due, Reservation string
	Letterhead, BillTo, PaymentDetails                          []string
	Footer, ParentNumber, Reason                                string
	Void                                                        bool
	HasFolio                                                    bool
	Amount, ChargeTotal                                         numeric.Decimal
	Charges                                                     []Table
	TaxRows, PaymentRows                                        [][]string
}

func RenderArDocument(invoice ArDocument) ([]byte, error) {
	title := invoice.Title + " " + invoice.Number
	if invoice.Void {
		title += " | VOID"
	}
	doc := Document{Title: title, Subtitle: invoice.Property, Header: invoice.Letterhead, Footer: invoice.Footer}
	info := [][]string{{"Bill to", invoice.BillTo[0]}}
	for _, line := range invoice.BillTo[1:] {
		info = append(info, []string{"", line})
	}
	info = append(info, []string{"Issued", invoice.Issued})
	if invoice.ParentNumber != "" {
		info = append(info, []string{"Invoice", invoice.ParentNumber}, []string{"Reason", invoice.Reason})
	} else {
		info = append(info, []string{"Due", invoice.Due})
		if invoice.Reservation != "" {
			info = append(info, []string{"Reservation", invoice.Reservation})
		}
	}
	doc.Tables = append(doc.Tables, Table{Columns: []Column{{Heading: "Item"}, {Heading: "Value"}}, Rows: info})
	if invoice.ParentNumber != "" {
		doc.Tables = append(doc.Tables, arTotal("Credit amount", invoice.Currency, invoice.Amount))
	} else {
		doc.Tables = append(doc.Tables, arInvoiceTables(invoice)...)
	}
	return Render(doc)
}

func arInvoiceTables(invoice ArDocument) []Table {
	tables := invoice.Charges
	amount := Column{Heading: "Amount (" + invoice.Currency + ")", Numeric: true}
	if len(invoice.TaxRows) > 0 {
		tables = append(tables, Table{Title: "Tax summary", Columns: []Column{{Heading: "Description"}, amount}, Rows: invoice.TaxRows})
	}
	if invoice.HasFolio {
		tables = append(tables, arTotal("Total", invoice.Currency, invoice.ChargeTotal))
	}
	if len(invoice.PaymentRows) > 0 {
		tables = append(tables, Table{Title: "Paid at the property",
			Columns: []Column{{Heading: "Date"}, {Heading: "Receipt"}, {Heading: "Method"}, amount}, Rows: invoice.PaymentRows})
	}
	tables = append(tables, arTotal("Amount due", invoice.Currency, invoice.Amount))
	for i, detail := range invoice.PaymentDetails {
		if i == 0 {
			tables = append(tables, Table{Title: "Payment details", Columns: []Column{{Heading: "Bank accounts and payment notes"}}, Rows: [][]string{{detail}}})
			continue
		}
		tables[len(tables)-1].Rows = append(tables[len(tables)-1].Rows, []string{detail})
	}
	return tables
}

func arTotal(label, currency string, amount numeric.Decimal) Table {
	t := Table{Columns: []Column{{Heading: label}, {Heading: "Amount (" + currency + ")", Numeric: true}}, Totals: []string{"", amount.Round(2).String()}}
	if label != "Total" {
		t.Note = amountInWords(amount, currency)
	}
	return t
}
