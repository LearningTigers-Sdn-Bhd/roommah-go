package documents

import (
	"strconv"

	"go.laravel.com/web"

	"app/actions/core"
	"app/actions/ledger"
	"app/actions/owners"
	"app/handlers/reports/reportdownloads"
	"app/integrations/pdfdoc"
	"app/models"
)

func Invoice(invoice ledger.FolioInvoice) *web.Response {
	doc := pdfdoc.Document{Title: "Invoice " + invoice.InvoiceNumber, Subtitle: invoice.PropertyName + " | Folio " + invoice.FolioNumber + " | " + invoice.ClosedDate}
	doc.Header, doc.Footer = invoice.Letterhead.Lines, core.DerefString(invoice.Letterhead.Footer)
	doc.Tables = append(doc.Tables, details("Stay", [][]string{
		{"Reservation", invoice.StayRef}, {"Guest", invoice.GuestName}, {"Unit", invoice.UnitName},
		{"Arrival", invoice.ArrivalDate}, {"Departure", invoice.DepartureDate},
	}))
	charges := pdfdoc.Table{Title: "Charges", Columns: []pdfdoc.Column{{Heading: "Date"}, {Heading: "Description"}, {Heading: "Qty", Numeric: true}, amountColumn("Amount", invoice.Currency)}}
	for _, line := range invoice.Charges {
		charges.Rows = append(charges.Rows, []string{line.ServiceDate, line.Description, strconv.Itoa(line.Quantity), line.Amount})
	}
	for _, tax := range invoice.Taxes {
		charges.Rows = append(charges.Rows, []string{"", tax.Name, "", tax.Amount})
	}
	doc.Tables = append(doc.Tables, charges)
	payments := pdfdoc.Table{Title: "Payments", Columns: []pdfdoc.Column{{Heading: "Date"}, {Heading: "Reference"}, {Heading: "Method"}, amountColumn("Amount", invoice.Currency)}}
	for _, pay := range invoice.Payments {
		payments.Rows = append(payments.Rows, []string{pay.Date, pay.DocumentNo, pay.Method, pay.Amount})
	}
	doc.Tables = append(doc.Tables, payments, details("Totals ("+invoice.Currency+")", [][]string{
		{"Subtotal", invoice.Subtotal}, {"Tax", invoice.TaxTotal}, {"Total", invoice.Total}, {"Paid", invoice.PaidTotal}, {"Balance", invoice.Balance},
	}))
	return response(invoice.InvoiceNumber, doc)
}

func Registration(s models.RegistrationCardSnapshot, signature []byte) *web.Response {
	loc, ok := models.ParseLocale(s.TermsLocale)
	if !ok {
		loc = models.LocaleEnglish
	}
	lbl := ledger.RegistrationCardLabels(loc)
	subtitle := s.PropertyName
	if s.TermsDocumentName != "" && s.TermsVersion > 0 {
		subtitle = subtitle + " | " + s.TermsDocumentName + " v" + strconv.Itoa(s.TermsVersion) + " (" + loc.Label() + ")"
	}
	doc := pdfdoc.Document{Title: lbl["title"] + " " + s.CardNumber, Subtitle: subtitle, Signature: signature}
	doc.Tables = []pdfdoc.Table{
		details(lbl["guestAndStay"], [][]string{
			{lbl["reservation"], s.StayReference}, {lbl["guest"], s.GuestName}, {"Email", s.GuestEmail}, {"Phone", s.GuestPhone},
			{lbl["nationality"], s.NationalityCode}, {lbl["identity"], s.IDDocType + " " + s.MaskedID}, {lbl["unit"], s.UnitName + " " + s.UnitTypeName},
			{lbl["arrival"], s.ArrivalDate}, {lbl["departure"], s.DepartureDate}, {lbl["expectedArrival"], s.ExpectedArrivalTime},
			{lbl["vehiclePlate"], s.VehiclePlate}, {lbl["remarks"], s.Remarks},
		}),
		{Note: s.TermsTitle + "\n" + s.TermsBody},
	}
	var checks [][]string
	for _, item := range s.TickedItems {
		checks = append(checks, []string{item, lbl["accepted"]})
	}
	checks = append(checks, []string{lbl["signedBy"], s.SignerName}, []string{lbl["signedAt"], s.SignedAt})
	doc.Tables = append(doc.Tables, details(lbl["acceptance"], checks))
	return response(s.CardNumber, doc)
}

func OwnerStatement(detail owners.OwnerPortalStatementDetail) *web.Response {
	doc := statementDocument(detail.PropertyName, detail.OwnerName, detail.MonthLabel, detail.Number, detail.Currency, detail.IssuedAt)
	for _, l := range detail.Lines {
		doc.Tables = append(doc.Tables, statementUnit(stayLineName(l.UnitName, l.FreeStayKind), l.Nights, l.Revenue, l.Costs, l.OwnerAmount, detail.Currency))
	}
	doc.Tables = append(doc.Tables, details("Totals ("+detail.Currency+")", [][]string{
		{"Revenue", detail.TotalRevenue}, {"Costs", detail.TotalCosts}, {"Owner amount", detail.OwnerAmount},
	}))
	return response(detail.Number, doc)
}

func StaffStatement(property string, detail owners.StaffOwnerStatementDetail) *web.Response {
	doc := statementDocument(property, detail.OwnerName, detail.MonthLabel, detail.Current.Number, detail.Currency, detail.Current.IssuedAt)
	for _, l := range detail.CurrentSnapshot.Lines {
		doc.Tables = append(doc.Tables, statementUnit(stayLineName(l.UnitName, l.FreeStayKind), l.Nights, l.Revenue, l.Costs, l.OwnerAmount, detail.Currency))
	}
	doc.Tables = append(doc.Tables, details("Totals ("+detail.Currency+")", [][]string{
		{"Revenue", detail.Current.TotalRevenue}, {"Costs", detail.Current.TotalCosts}, {"Owner amount", detail.Current.OwnerAmount},
	}))
	return response(detail.Current.Number, doc)
}

func Payout(property, currency string, p owners.OwnerPayoutView) *web.Response {
	rows := [][]string{
		{"Statement", p.StatementNumber}, {"Statement month", p.MonthLabel}, {"Paid on", p.PaidOn},
		{"Method", p.MethodLabel}, {"Reference", core.DerefString(p.Reference)}, {"Notes", core.DerefString(p.Notes)},
		{"Amount (" + currency + ")", p.Amount},
	}
	if bank := p.BankSnapshot; bank != nil {
		rows = append(rows, []string{"Bank", bank.BankName}, []string{"Account holder", bank.AccountName},
			[]string{"Account", bank.AccountNumberMasked}, []string{"SWIFT", core.DerefString(bank.SwiftCode)})
	}
	return response(p.Number, pdfdoc.Document{Title: "Payout voucher " + p.Number, Subtitle: property, Tables: []pdfdoc.Table{details("Payment", rows)}})
}

func statementDocument(property, owner, month, number, currency, issued string) pdfdoc.Document {
	return pdfdoc.Document{Title: "Owner statement " + number, Subtitle: property + " | " + owner + " | " + month + " | " + currency + " | Issued " + issued}
}

func statementUnit(unit string, nights int, revenue string, costs []models.OwnerStatementCostItem, ownerAmount, currency string) pdfdoc.Table {
	rows := [][]string{{"Nights", strconv.Itoa(nights)}, {"Room revenue (" + currency + ")", revenue}}
	for _, cost := range costs {
		rows = append(rows, []string{cost.Name, cost.Amount})
	}
	rows = append(rows, []string{"Owner amount (" + currency + ")", ownerAmount})
	return details(unit, rows)
}

func details(title string, rows [][]string) pdfdoc.Table {
	return pdfdoc.Table{Title: title, Columns: []pdfdoc.Column{{Heading: "Item"}, {Heading: "Value"}}, Rows: rows}
}

func amountColumn(label, currency string) pdfdoc.Column {
	return pdfdoc.Column{Heading: label + " (" + currency + ")", Numeric: true}
}

func response(number string, doc pdfdoc.Document) *web.Response {
	data, err := pdfdoc.Render(doc)
	if err != nil {
		return web.Fail(err)
	}
	return reportdownloads.PDF(number+".pdf", data)
}

func stayLineName(unit string, kind models.FreeStayKind) string {
	if kind == models.StayOwnerUse || kind == models.StayComplimentary {
		return unit + " | " + kind.Label()
	}
	return unit
}
