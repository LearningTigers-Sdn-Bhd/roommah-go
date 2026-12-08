package arinvoicepdfs

import (
	"net/http"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/web"

	"app/actions/core"
	"app/actions/ledger"
	"app/guards"
	"app/handlers/cityledger"
	"app/handlers/reports/reportdownloads"
	"app/integrations/pdfdoc"
	"app/models"
)

func Show(r *web.Request) *web.Response {
	id, err := r.PathInt("invoice")
	if err != nil {
		return web.Fail(err)
	}
	prop := guards.CurrentProperty(r)
	invoice, err := ledger.FindArInvoice(r, prop, id)
	if err != nil {
		return cityledger.RespondError("invoice", err)
	}
	return Download(r, prop, invoice)
}

func Download(r *web.Request, prop *models.Property, invoice ledger.ArInvoiceView) *web.Response {
	if invoice.Migrated {
		return web.Abort(http.StatusNotFound)
	}
	doc, err := document(r, prop, invoice)
	if err != nil {
		return web.Fail(err)
	}
	data, err := pdfdoc.RenderArDocument(doc)
	if err != nil {
		return web.Fail(err)
	}
	return reportdownloads.PDF(invoice.Number+".pdf", data).WithHeader("Cache-Control", "private, no-store")
}

func document(r *web.Request, prop *models.Property, invoice ledger.ArInvoiceView) (pdfdoc.ArDocument, error) {
	company, err := db.SelectOne[models.Company](r, "select * from companies where property_id = ? and id = ?", prop.ID, invoice.CompanyID)
	if err != nil {
		return pdfdoc.ArDocument{}, err
	}
	letterhead, err := core.PropertyPrintHeader(r, prop)
	if err != nil {
		return pdfdoc.ArDocument{}, err
	}
	doc := pdfdoc.ArDocument{Title: invoice.Type.Label(), Number: invoice.Number, Property: prop.Name, Currency: prop.Currency,
		Issued: invoice.IssuedOn.String(), Letterhead: letterhead.Lines, Footer: core.DerefString(letterhead.Footer),
		BillTo: billTo(company), Void: invoice.Status == models.ArInvoiceVoid, Amount: invoice.Amount,
		ParentNumber: core.DerefString(invoice.ParentNumber), Reason: core.DerefString(invoice.Reason)}
	if invoice.Type == models.ArCreditNote {
		return doc, nil
	}
	doc.Due = invoice.DueOn.String()
	if invoice.FolioID != nil {
		doc.HasFolio = true
		if err := addFolioDocumentLines(r, prop, invoice.ArInvoice, &doc); err != nil {
			return doc, err
		}
	}
	doc.PaymentDetails, err = paymentDetails(r, prop.ID)
	return doc, err
}

func billTo(company models.Company) []string {
	lines := []string{company.Name}
	address := core.FormatBillingAddress(company.BillingAddressLine1, company.BillingAddressLine2, company.BillingPostalCode,
		company.BillingCity, company.BillingStateCode, company.BillingCountryCode)
	if address != "" {
		lines = append(lines, strings.Split(address, "\n")...)
	}
	for _, field := range []struct {
		label string
		value *string
	}{{"Business registration", company.BRN}, {"Tax ID", company.TIN}, {"SST registration", company.SSTRegistrationNumber}} {
		if field.value != nil && *field.value != "" {
			lines = append(lines, field.label+" "+*field.value)
		}
	}
	return lines
}

func paymentDetails(r *web.Request, propertyID int64) ([]string, error) {
	banks, err := core.AvailableBankAccounts(r, propertyID)
	if err != nil {
		return nil, err
	}
	settings, err := core.PropertyPrintSettings(r, propertyID)
	if err != nil {
		return nil, err
	}
	var details []string
	for _, bank := range banks {
		parts := []string{bank.BankName, bank.AccountName, bank.AccountNumber}
		if bank.SWIFTCode != nil {
			parts = append(parts, "SWIFT "+*bank.SWIFTCode)
		}
		details = append(details, strings.Join(parts, " · "))
	}
	if settings.PaymentNotes != nil {
		details = append(details, *settings.PaymentNotes)
	}
	return details, nil
}
