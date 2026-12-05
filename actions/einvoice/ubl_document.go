package einvoice

import (
	"encoding/json"
	"strconv"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/numeric"

	"app/integrations/myinvois"
	"app/models"
)

type ubl map[string]any

type invoiceSnapshot struct {
	Buyer    partyDetails
	Supplier partyDetails
	Lines    []saleLine
	Document []byte
	IssuedAt time.Time
	Class    string
}

type invoiceSpec struct {
	Number         string
	Kind           models.EInvoiceKind
	Month          *date.Date
	OriginalUUID   string
	OriginalNumber string
	Currency       string
}

func buildUBL(spec invoiceSpec, doc invoiceSnapshot) myinvois.Invoice {
	net, tax := totals(doc.Lines)
	inclusive := net.Add(tax)
	currency := spec.Currency
	invoice := ubl{
		"ID": element(spec.Number), "IssueDate": element(doc.IssuedAt.UTC().Format("2006-01-02")),
		"IssueTime":            element(doc.IssuedAt.UTC().Format("15:04:05Z")),
		"InvoiceTypeCode":      []ubl{{"_": spec.Kind.Code(), "listVersionID": "1.1"}},
		"DocumentCurrencyCode": element(currency), "TaxCurrencyCode": element(currency),
		"AccountingSupplierParty": []ubl{{"Party": []ubl{ublParty(doc.Supplier)}}},
		"AccountingCustomerParty": []ubl{{"Party": []ubl{ublParty(doc.Buyer)}}},
		"LegalMonetaryTotal": []ubl{{
			"LineExtensionAmount": money(net, currency), "TaxExclusiveAmount": money(net, currency),
			"TaxInclusiveAmount": money(inclusive, currency), "PayableAmount": money(inclusive, currency),
		}},
		"InvoiceLine": invoiceLines(doc.Lines, doc.Class, currency),
		"TaxTotal":    taxTotal(documentTax(doc.Lines), currency),
	}
	if spec.OriginalUUID != "" {
		invoice["BillingReference"] = []ubl{{"InvoiceDocumentReference": []ubl{{
			"ID": element(spec.OriginalNumber), "UUID": element(spec.OriginalUUID),
		}}}}
	}
	if spec.Month != nil {
		invoice["InvoicePeriod"] = []ubl{{"StartDate": element(spec.Month.String()),
			"EndDate": element(spec.Month.AddMonths(1).AddDays(-1).String()), "Description": element("Monthly")}}
	}
	return myinvois.NewInvoice(invoice)
}

func invoiceLines(lines []saleLine, classification, currency string) []ubl {
	out := make([]ubl, len(lines))
	for i, line := range lines {
		out[i] = ubl{
			"ID": element(strconv.Itoa(i + 1)), "InvoicedQuantity": []ubl{{"_": 1, "unitCode": "C62"}},
			"LineExtensionAmount": money(line.Net, currency), "TaxTotal": taxTotal(line.Taxes, currency),
			"Item": []ubl{{"Description": element(line.Name),
				"CommodityClassification": []ubl{{"ItemClassificationCode": []ubl{{"_": classification, "listID": "CLASS"}}}}}},
			"Price":              []ubl{{"PriceAmount": money(line.Net, currency)}},
			"ItemPriceExtension": []ubl{{"Amount": money(line.Net, currency)}},
		}
	}
	return out
}

func ublParty(p partyDetails) ubl {
	id := func(value, scheme string) ubl { return ubl{"ID": []ubl{{"_": value, "schemeID": scheme}}} }
	address := ubl{
		"CityName": element(p.City), "CountrySubentityCode": element(p.State),
		"AddressLine": []ubl{{"Line": element(p.Street)}},
		"Country":     []ubl{{"IdentificationCode": []ubl{{"_": p.Country, "listID": "ISO3166-1", "listAgencyID": "6"}}}},
	}
	if p.Postcode != "" {
		address["PostalZone"] = element(p.Postcode)
	}
	contact := ubl{"Telephone": element(p.Phone)}
	if p.Email != "" {
		contact["ElectronicMail"] = element(p.Email)
	}
	party := ubl{
		"PartyIdentification": []ubl{id(p.TIN, "TIN"), id(p.Identity, p.IdentityType), id(p.RegistrationSST, "SST"), id(p.RegistrationTTX, "TTX")},
		"PostalAddress":       []ubl{address}, "PartyLegalEntity": []ubl{{"RegistrationName": element(p.Name)}},
		"Contact": []ubl{contact},
	}
	if p.MSIC != "" {
		description := p.BusinessDescription
		if description == "" {
			description = "Accommodation services"
		}
		party["IndustryClassificationCode"] = []ubl{{"_": p.MSIC, "name": description}}
	}
	return party
}

func documentTax(lines []saleLine) []taxPart {
	var taxes []taxPart
	for _, line := range lines {
		for _, item := range line.Taxes {
			taxes = mergeTax(taxes, item, false)
		}
	}
	return taxes
}

func taxTotal(parts []taxPart, currency string) []ubl {
	var amount numeric.Decimal
	rows := make([]ubl, len(parts))
	for i, part := range parts {
		amount = amount.Add(part.Amount)
		category := ubl{"ID": element(part.Code), "TaxScheme": []ubl{
			{"ID": []ubl{{"_": "OTH", "schemeID": "UN/ECE 5153", "schemeAgencyID": "6"}}},
		}}
		if part.Code == "E" {
			category["TaxExemptionReason"] = element("Exempt")
		}
		rows[i] = ubl{"TaxableAmount": money(part.Basis, currency), "TaxAmount": money(part.Amount, currency), "TaxCategory": []ubl{category}}
		if part.Rate != nil {
			rows[i]["Percent"] = element(json.Number(part.Rate.String()))
		}
	}
	return []ubl{{"TaxAmount": money(amount, currency), "TaxSubtotal": rows}}
}

func money(value numeric.Decimal, currency string) []ubl {
	return []ubl{{"_": json.Number(value.Round(2).String()), "currencyID": currency}}
}

func element(value any) []ubl { return []ubl{{"_": value}} }
