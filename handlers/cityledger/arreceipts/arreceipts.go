package arreceipts

import (
	"go.laravel.com/web"

	"app/actions/core"
	"app/actions/ledger"
	"app/handlers/cityledger"
	"app/handlers/reports/reportdownloads"
	"app/integrations/pdfdoc"
	"app/models"
)

func Show(r *web.Request) *web.Response {
	path, err := cityledger.ArPaymentRoute(r)
	if err != nil {
		return web.Fail(err)
	}
	payment, err := ledger.FindArReceipt(r, path.Property.ID, path.Company, path.Payment)
	if err != nil {
		return web.Fail(err)
	}
	return Download(r, path.Property, payment)
}

func Download(r *web.Request, prop *models.Property, payment ledger.ArReceipt) *web.Response {
	letterhead, err := core.PropertyPrintHeader(r, prop)
	if err != nil {
		return web.Fail(err)
	}
	data, err := pdfdoc.RenderArReceipt(pdfdoc.ArReceiptDocument{
		Number: *payment.ReceiptNumber, Property: prop.Name, Company: payment.CompanyName,
		Letterhead: letterhead.Lines, Footer: core.DerefString(letterhead.Footer),
		ReceivedOn: payment.ReceivedOn.String(), Receiver: payment.Receiver, Method: payment.Method,
		Reference: core.DerefString(payment.Reference), Currency: prop.Currency,
		Amount: payment.Amount, Void: payment.VoidedAt != nil,
	})
	if err != nil {
		return web.Fail(err)
	}
	return reportdownloads.PDF(*payment.ReceiptNumber+".pdf", data).WithHeader("Cache-Control", "private, no-store")
}
