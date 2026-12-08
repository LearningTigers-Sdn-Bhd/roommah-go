package arinvoices

import (
	"fmt"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions/ledger"
	"app/guards"
	"app/handlers/cityledger"
	"app/models"
)

const pageSize = 25

func Index(r *web.Request) *web.Response {
	prop := guards.CurrentProperty(r)
	filter, err := r.Query[ledger.ArInvoiceFilters]()
	if err != nil {
		return web.Fail(err)
	}
	page := max(1, min(r.Page(pageSize).Number, 100000))
	invoices, err := ledger.ArInvoiceIndex(r, prop, filter, (page-1)*pageSize, pageSize+1)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Finance/CityLedger/Invoices/Index", inertia.Props{
		"invoices": invoices[:min(pageSize, len(invoices))], "filter": filter, "currency": prop.Currency,
		"page": page, "more": len(invoices) > pageSize, "url": fmt.Sprintf("/p/%s/finance/city-ledger/invoices", prop.Code),
		"types":    []map[string]string{{"value": string(models.ArInvoiceSale), "label": models.ArInvoiceSale.Label()}, {"value": string(models.ArCreditNote), "label": models.ArCreditNote.Label()}},
		"statuses": []models.Badge{models.ArInvoiceOpen.Badge(), models.ArInvoiceSettled.Badge(), models.ArInvoiceVoid.Badge()},
	})
}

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
	props, err := invoiceDetail(r, prop, invoice)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Finance/CityLedger/Invoices/Show", props)
}

func invoiceDetail(r *web.Request, prop *models.Property, invoice ledger.ArInvoiceView) (inertia.Props, error) {
	const linesPerPage = 50
	page := max(1, min(r.Page(linesPerPage).Number, 100000))
	lines, err := ledger.ArInvoiceLines(r, invoice.ArInvoice, (page-1)*linesPerPage, linesPerPage+1)
	if err != nil {
		return nil, err
	}
	notes, err := ledger.ArInvoiceCreditNotes(r, prop, invoice.ID)
	if err != nil {
		return nil, err
	}
	allocations, err := ledger.ArInvoiceAllocations(r, prop.ID, invoice.ID)
	if err != nil {
		return nil, err
	}
	var folioURL string
	if invoice.FolioID != nil && guards.HasPermission(r, models.PermReservationsView) {
		folio, err := db.SelectOne[models.Folio](r, "select * from folios where property_id = ? and id = ?", prop.ID, *invoice.FolioID)
		if err != nil {
			return nil, err
		}
		folioURL = cityledger.FolioURL(prop.Code, folio)
	}
	return inertia.Props{
		"invoice": invoice, "lines": lines[:min(linesPerPage, len(lines))], "creditNotes": notes, "currency": prop.Currency,
		"page": page, "more": len(lines) > linesPerPage, "folioUrl": folioURL, "propertyCode": prop.Code,
		"canVoid":     invoice.Status != models.ArInvoiceVoid && guards.HasPermission(r, invoice.Type.VoidPermission()),
		"canCredit":   invoice.Type == models.ArInvoiceSale && invoice.Status != models.ArInvoiceVoid && guards.HasPermission(r, models.PermCityLedgerCreditNote),
		"canDownload": !invoice.Migrated,
		"allocations": allocations, "canReverse": prop.Status == models.PropertyLive && guards.HasPermission(r, models.PermCityLedgerAllocate),
	}, nil
}
