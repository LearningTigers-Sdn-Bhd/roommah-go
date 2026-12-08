package arallocations

import (
	"fmt"

	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/ledger"
	"app/handlers/cityledger"
	"app/models"
)

type allocationLine struct {
	InvoiceID int64  `json:"ar_invoice_id"`
	Amount    string `json:"amount"`
}

type allocationForm struct {
	Allocations []allocationLine `json:"allocations"`
}

func (f *allocationForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Allocations, rule.Required))
}

func Create(r *web.Request) *web.Response {
	path, err := cityledger.ArPaymentRoute(r)
	if err != nil {
		return web.Fail(err)
	}
	payment, err := ledger.FindArPayment(r, path.Property.ID, path.Company, path.Payment)
	if err != nil {
		return web.Fail(err)
	}
	invoices, err := ledger.OpenArInvoices(r, path.Property.ID, path.Company)
	if err != nil {
		return web.Fail(err)
	}
	unallocated, err := ledger.ArPaymentUnallocated(r, payment)
	if err != nil {
		return web.Fail(err)
	}
	paymentsURL := cityledger.PaymentsURL(path.Property.Code, path.Company)
	return inertia.Render("Finance/CityLedger/Companies/AllocatePayment", inertia.Props{
		"invoices": invoices, "payment": payment, "unallocated": unallocated.Round(2),
		"paymentNumber": payment.DisplayNumber(),
		"currency":      path.Property.Currency, "paymentsUrl": paymentsURL,
		"url": fmt.Sprintf("%s/%d/allocations", paymentsURL, path.Payment),
	})
}

func Store(r *web.Request) *web.Response {
	path, err := cityledger.ArPaymentRoute(r)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[allocationForm]()
	if err != nil {
		return web.Fail(err)
	}
	amounts := make(map[int64]string, len(form.Allocations))
	for _, line := range form.Allocations {
		if _, exists := amounts[line.InvoiceID]; exists {
			return web.Invalid("allocations", "Enter one allocation per invoice.")
		}
		amounts[line.InvoiceID] = line.Amount
	}
	if _, err := ledger.AllocateArPayment(r, models.CurrentUser(r), path.Property.ID, path.Company, path.Payment, amounts); err != nil {
		return cityledger.RespondPaymentError("allocations", err)
	}
	inertia.Flash(r, "toast", "Payment allocated.")
	return web.Redirect(cityledger.PaymentsURL(path.Property.Code, path.Company))
}
