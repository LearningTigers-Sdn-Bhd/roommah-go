package cityledger_test

import (
	"context"
	"fmt"
	"sync/atomic"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"app/actions/ledger"
	"app/database/factories"
	"app/models"
	"app/tests/fixtures"
)

func TestArPaymentPagesAndReceipt(t *testing.T) {
	f := setupAr(t, "")
	method := f.paymentMethod(t, models.MethodBankTransfer, true, true)
	f.paymentMethod(t, models.MethodDirectBill, true, false)
	f.paymentMethod(t, models.MethodCash, false, false)
	invoice := f.arInvoice(t, "300.00", "")
	finance := fixtures.CreateStaffWithRole(t, f.client, f.prop, models.RoleFinance)
	url := f.paymentsURL(f.company.ID)
	client := f.client.ActingAs(&finance)
	body := map[string]any{"payment_method_id": method.ID, "amount": "0", "idempotency_key": "page-500", "reference": "TRF-9"}
	client.PostJSON(url, body).AssertInvalid("amount")
	body["amount"] = "500.00"
	body["received_on"] = f.prop.BusinessDate.AddDays(1).String()
	client.PostJSON(url, body).AssertInvalid("received_on")
	body["received_on"] = f.prop.BusinessDate.String()
	client.PostJSON(url, body).AssertRedirect(url)
	client.PostJSON(url, body).AssertRedirect(url)
	f.client.AssertDatabaseCount("ar_payments", 1)

	payment, err := db.SelectOne[models.ArPayment](client.Context(), "select * from ar_payments where property_id = ?", f.prop.ID)
	if err != nil {
		t.Fatal(err)
	}
	paymentURL := fmt.Sprintf("%s/%d", url, payment.ID)
	client.Get(url).AssertInertia("Finance/CityLedger/Companies/Payments").
		AssertProp("payments.0.receipt_number", *payment.ReceiptNumber).AssertProp("payments.0.unallocated", "500.00").
		AssertProp("canRecord", true).AssertProp("canAllocate", true).
		AssertProp("methods.0.name", "Bank transfer").AssertPropMissing("methods.1")
	client.Get(paymentURL+"/allocations/create").AssertInertia("Finance/CityLedger/Companies/AllocatePayment").
		AssertProp("invoices.0.balance", "300.00").AssertProp("unallocated", "500.00")

	client.PostJSON(paymentURL+"/allocations", map[string]any{"allocations": []any{}}).AssertInvalid("allocations")
	allocationBody := func(amount string) map[string]any {
		return map[string]any{"allocations": []map[string]any{{"ar_invoice_id": invoice.ID, "amount": amount}}}
	}
	client.PostJSON(paymentURL+"/allocations", allocationBody("999.00")).AssertInvalid("allocations")
	client.PostJSON(paymentURL+"/allocations", allocationBody("100.00")).AssertRedirect(url)
	client.Get(paymentURL+"/allocations/create").AssertInertia("Finance/CityLedger/Companies/AllocatePayment").
		AssertProp("invoices.0.balance", "200.00").AssertProp("unallocated", "400.00")

	allocation, err := db.SelectOne[models.ArAllocation](client.Context(), "select * from ar_allocations where property_id = ?", f.prop.ID)
	if err != nil {
		t.Fatal(err)
	}
	invoiceURL := f.invoiceURL(invoice.ID)
	client.Get(invoiceURL).AssertInertia("Finance/CityLedger/Invoices/Show").
		AssertProp("invoice.balance", "200.00").AssertProp("allocations.0.receipt_number", *payment.ReceiptNumber).
		AssertProp("allocations.0.status_badge.value", "active").AssertProp("canReverse", true)
	client.PostJSON(paymentURL+"/void", nil).AssertInvalid("payment")
	reverseURL := fmt.Sprintf("%s/allocations/%d/reverse", paymentURL, allocation.ID)
	client.PostJSON(reverseURL, map[string]string{"reason": "  "}).AssertInvalid("reason")
	client.From(invoiceURL).PostJSON(reverseURL, map[string]string{"reason": "Wrong invoice"}).AssertRedirect(invoiceURL)
	f.client.AssertDatabaseHas("ar_allocations", db.Values{"id": allocation.ID, "reversal_reason": "Wrong invoice"})

	ops := fixtures.CreateStaffWithRole(t, f.client, f.prop, models.RoleOperations)
	receiptURL := paymentURL + "/receipt"
	checkPdf(t, f.client.ActingAs(&ops).Get(receiptURL), []string{
		"Receipt", *payment.ReceiptNumber, f.prop.Name, f.company.Name, "Received against the city ledger", "Bank transfer",
		"TRF-9", finance.Name, payment.ReceivedOn.String(), "500.00",
	}, []string{"VOID"})
	client.ActingAs(&finance).From(url).PostJSON(paymentURL+"/void", nil).AssertRedirect(url)
	checkPdf(t, client.Get(receiptURL), []string{"VOID", *payment.ReceiptNumber, "500.00"}, nil)
	client.Get(url).AssertInertia("Finance/CityLedger/Companies/Payments").AssertProp("payments.0.unallocated", "0.00").
		AssertProp("payments.0.status_badge.value", "voided")
}

func TestArPaymentPermissionsAndRouteScopes(t *testing.T) {
	f := setupAr(t, "")
	method := f.paymentMethod(t, models.MethodBankTransfer, true, false)
	invoice := f.arInvoice(t, "120.00", "")
	result := f.recordAr(t, ledger.ArPaymentInput{Amount: "200.00", PaymentMethodID: method.ID, IdempotencyKey: "scoped", Allocate: true})
	companyURL := f.paymentsURL(f.company.ID)
	paymentURL := fmt.Sprintf("%s/%d", companyURL, result.Payment.ID)
	reverseURL := fmt.Sprintf("%s/allocations/%d/reverse", paymentURL, result.Allocations[0].ID)

	ops := fixtures.CreateStaffWithRole(t, f.client, f.prop, models.RoleOperations)
	viewer := f.client.ActingAs(&ops)
	viewer.Get(companyURL).AssertInertia("Finance/CityLedger/Companies/Payments").
		AssertProp("canRecord", false).AssertProp("canAllocate", false).AssertPropMissing("methods.0")
	viewer.PostJSON(companyURL, nil).AssertForbidden()
	viewer.PostJSON(companyURL+"/reference-check", nil).AssertForbidden()
	viewer.PostJSON(paymentURL+"/void", nil).AssertForbidden()
	viewer.PostJSON(paymentURL+"/allocations", nil).AssertForbidden()
	viewer.PostJSON(paymentURL+"/auto-allocations", nil).AssertForbidden()
	viewer.PostJSON(reverseURL, map[string]string{"reason": "Wrong invoice"}).AssertForbidden()
	viewer.Get(paymentURL + "/allocations/create").AssertForbidden()
	viewer.Get(f.invoiceURL(invoice.ID)).AssertInertia("Finance/CityLedger/Invoices/Show").AssertProp("canReverse", false)

	cleaner := fixtures.CreateStaffWithRole(t, f.client, f.prop, models.RoleCleaning)
	f.client.ActingAs(&cleaner).Get(companyURL).AssertForbidden()
	f.client.ActingAs(&cleaner).Get(paymentURL + "/receipt").AssertForbidden()

	another := f.client.Create(factories.Company.For("property", f.prop))
	wrong := fmt.Sprintf("%s/%d", f.paymentsURL(another.ID), result.Payment.ID)
	owner := f.client.ActingAs(&f.actor)
	owner.Get(wrong + "/receipt").AssertNotFound()
	owner.PostJSON(wrong+"/void", nil).AssertNotFound()
	owner.PostJSON(wrong+"/auto-allocations", nil).AssertNotFound()
	otherPay := f.recordAr(t, ledger.ArPaymentInput{Amount: "10.00", PaymentMethodID: method.ID, IdempotencyKey: "unrelated"}).Payment
	wrongAllocation := fmt.Sprintf("%s/%d/allocations/%d/reverse", companyURL, otherPay.ID, result.Allocations[0].ID)
	owner.PostJSON(wrongAllocation, map[string]string{"reason": "Wrong invoice"}).AssertNotFound()

	foreign := f.client.Create(factories.Company)
	owner.Get(f.paymentsURL(foreign.ID)).AssertNotFound()
	owner.PostJSON(f.paymentsURL(foreign.ID)+"/reference-check", map[string]string{"reference": "X"}).AssertNotFound()

	legacy := f.client.Create(factories.ArPayment, func(p *models.ArPayment) {
		p.PropertyID, p.CompanyID, p.PaymentMethodID, p.ReceivedBy = f.prop.ID, f.company.ID, method.ID, f.actor.ID
		p.ReceiptNumber, p.Reference = nil, new("OLD-RCP")
	})
	owner.Get(fmt.Sprintf("%s/%d/receipt", companyURL, legacy.ID)).AssertNotFound()
}

func TestArPaymentPagesUseConstantQueries(t *testing.T) {
	var queries atomic.Int64
	f := setupAr(t, "", laraveltest.OptionFunc(func(_ testing.TB, options *laravel.Options) {
		options.QueryListener = func(context.Context, db.ExecutedQuery) { queries.Add(1) }
	}))
	method := f.paymentMethod(t, models.MethodBankTransfer, true, false)
	payment := f.recordAr(t, ledger.ArPaymentInput{Amount: "500.00", PaymentMethodID: method.ID, IdempotencyKey: "page-count"}).Payment
	f.arInvoice(t, "300.00", "")
	client := f.client.ActingAs(&f.actor)
	url := f.paymentsURL(f.company.ID)
	allocateURL := fmt.Sprintf("%s/%d/allocations/create", url, payment.ID)
	checkQueries := func() (int64, int64) {
		t.Helper()
		queries.Store(0)
		client.Get(url).AssertOK()
		listQueries := queries.Swap(0)
		client.Get(allocateURL).AssertOK()
		return listQueries, queries.Load()
	}
	checkQueries()
	listFew, allocateFew := checkQueries()
	for range 8 {
		payment := f.client.Create(factories.ArPayment, func(p *models.ArPayment) {
			p.PropertyID, p.CompanyID, p.PaymentMethodID, p.ReceivedBy = f.prop.ID, f.company.ID, method.ID, f.actor.ID
		})
		invoice := f.arInvoice(t, "300.00", "")
		f.client.Create(factories.ArAllocation, func(a *models.ArAllocation) {
			a.PropertyID, a.ArPaymentID, a.ArInvoiceID, a.CreatedBy = f.prop.ID, payment.ID, invoice.ID, f.actor.ID
		})
	}
	listMany, allocateMany := checkQueries()
	if listFew == 0 || allocateFew == 0 || listFew != listMany || allocateFew != allocateMany {
		t.Fatalf("query count changed: list %d to %d, allocate %d to %d", listFew, listMany, allocateFew, allocateMany)
	}
}

func TestAutoAllocateArPaymentRoute(t *testing.T) {
	f := setupAr(t, "")
	method := f.paymentMethod(t, models.MethodBankTransfer, true, false)
	invoice := f.arInvoice(t, "120.00", "")
	url := f.paymentsURL(f.company.ID)
	client := f.client.ActingAs(&f.actor)
	client.PostJSON(url, map[string]any{
		"payment_method_id": method.ID, "amount": "200.00", "idempotency_key": "page-auto", "allocate": true,
		"received_on": f.prop.BusinessDate.AddDays(-3).String(),
	}).AssertRedirect(url)
	assertArState(t, f, invoice.ID, models.ArInvoiceSettled, "0.00")
	client.Get(url).AssertInertia("Finance/CityLedger/Companies/Payments").
		AssertProp("payments.0.unallocated", "80.00").AssertProp("payments.0.received_on", f.prop.BusinessDate.AddDays(-3).String())
	next := f.arInvoice(t, "50.00", "")
	paymentID, err := db.SelectOne[int64](client.Context(), "select id from ar_payments where property_id = ?", f.prop.ID)
	if err != nil {
		t.Fatal(err)
	}
	client.PostJSON(fmt.Sprintf("%s/%d/auto-allocations", url, paymentID), nil).AssertRedirect(url)
	assertArState(t, f, next.ID, models.ArInvoiceSettled, "0.00")
	client.Get(url).AssertInertia("Finance/CityLedger/Companies/Payments").AssertProp("payments.0.unallocated", "30.00")
}

func TestArReceiptUsesPropertyLetterhead(t *testing.T) {
	f := setupAr(t, "")
	method := f.paymentMethod(t, models.MethodBankTransfer, true, false)
	payment := f.client.Create(factories.ArPayment, func(p *models.ArPayment) {
		p.PropertyID, p.CompanyID, p.PaymentMethodID, p.ReceivedBy = f.prop.ID, f.company.ID, method.ID, f.actor.ID
		p.ReceivedOn = date.Date{Year: 2026, Month: 10, Day: 8}
	})
	f.exec(t, "update properties set legal_name = 'Acme Holdings Berhad' where id = ?", f.prop.ID)
	url := fmt.Sprintf("%s/%d/receipt", f.paymentsURL(f.company.ID), payment.ID)
	checkPdf(t, f.client.ActingAs(&f.actor).Get(url), []string{"Acme Holdings Berhad", "2026-10-08"}, nil)
}
