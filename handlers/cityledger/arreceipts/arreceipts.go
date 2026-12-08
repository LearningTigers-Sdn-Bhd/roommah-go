package arreceipts

import (
	"go.laravel.com/web"

	"app/actions/core"
	"app/actions/ledger"
	"app/handlers/cityledger"
	"app/handlers/reports/reportdownloads"
	"app/integrations/pdfdoc"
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
	letterhead, err := core.PropertyPrintHeader(r, path.Property)
	if err != nil {
		return web.Fail(err)
	}
	data, err := pdfdoc.RenderArReceipt(pdfdoc.ArReceiptDocument{
		Number: *payment.ReceiptNumber, Property: path.Property.Name, Company: payment.CompanyName,
		Letterhead: letterhead.Lines, Footer: core.DerefString(letterhead.Footer),
		ReceivedOn: payment.ReceivedOn.String(), Receiver: payment.Receiver, Method: payment.Method,
		Reference: core.DerefString(payment.Reference), Currency: path.Property.Currency,
		Amount: payment.Amount, Void: payment.VoidedAt != nil,
	})
	if err != nil {
		return web.Fail(err)
	}
	return reportdownloads.PDF(*payment.ReceiptNumber+".pdf", data).WithHeader("Cache-Control", "private, no-store")
}
