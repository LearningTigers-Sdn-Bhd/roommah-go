package cityledger_test

import (
	"context"
	"fmt"
	"testing"

	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/actions/access"
	"app/actions/ledger"
	"app/database/factories"
	"app/models"
	"app/tests/fixtures"
)

func setupOldSystem(t *testing.T) arFixture {
	t.Helper()
	f := setupAr(t, "")
	f.exec(t, "update business_dates set date = '2026-10-14' where property_id = ? and date = ?", f.prop.ID, f.prop.BusinessDate)
	f.prop.BusinessDate = oldTestDate(t, "2026-10-14")
	f.exec(t, "update properties set business_date = ? where id = ?", f.prop.BusinessDate, f.prop.ID)
	now := date.Now(f.client.Context())
	mustArCreate(t, f.client, &models.BusinessDate{
		PropertyID: f.prop.ID, Date: oldTestDate(t, "2026-10-10"),
		Status: models.BusinessDateClosed, OpenedAt: now, ClosedAt: &now,
	})
	f.exec(t, `insert into property_settings (property_id, migration_window_days) values (?, 60)
		on conflict (property_id) do update set migration_window_days = excluded.migration_window_days`, f.prop.ID)
	f.exec(t, "update companies set credit_limit = 1000.00 where property_id = ? and id = ?", f.prop.ID, f.company.ID)
	if err := access.SeedCatalogues(f.client.Context(), &f.prop); err != nil {
		t.Fatal(err)
	}
	return f
}

func oldTestDate(t *testing.T, value string) date.Date {
	t.Helper()
	d, err := date.Parse(value)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func oldSystemURL(f arFixture, companyID int64) string {
	return fmt.Sprintf("/p/%s/finance/city-ledger/companies/%d", f.prop.Code, companyID)
}

func oldInvoiceBody() map[string]string {
	return map[string]string{"number": " INV-2026-0912 ", "issued_on": "2026-09-12", "due_on": "2026-10-12", "amount": "4850.00", "reason": "Migrated from old PMS"}
}

func oldCreditBody() map[string]string {
	return map[string]string{"reference": " OR-2026-0345 ", "received_on": "2026-09-05", "amount": "2000.00", "reason": "Advance paid in old PMS", "idempotency_key": "old-credit"}
}

func TestAddOldSystemInvoiceAndRefusals(t *testing.T) {
	f := setupOldSystem(t)
	ctx := f.client.Context()
	companyURL := oldSystemURL(f, f.company.ID)
	url := companyURL + "/old-system/invoices"
	client := f.client.ActingAs(&f.actor).From(companyURL)
	taken := f.arInvoice(t, "10.00", "", func(i *models.ArInvoice) { i.Number = "TAKEN-1" })
	void := f.arInvoice(t, "10.00", "", func(i *models.ArInvoice) { i.Number = "INV-2026-0912" })
	if err := ledger.VoidArInvoice(ctx, &f.prop, &f.actor, void.ID); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ field, value string }{
		{"issued_on", "2026-10-10"}, {"due_on", "2026-09-11"}, {"amount", "0.00"}, {"amount", "10.123"},
		{"number", taken.Number}, {"number", "  "}, {"reason", "  "},
	} {
		body := oldInvoiceBody()
		body[tc.field] = tc.value
		client.PostJSON(url, body).AssertInvalid(tc.field)
	}
	f.client.AssertDatabaseMissing("ar_invoices", db.Values{"property_id": f.prop.ID, "migrated": true})
	f.assertArPaymentEvents(t, "city_ledger.old_invoice_added", 0)
	if err := ledger.VoidArInvoice(ctx, &f.prop, &f.actor, taken.ID); err != nil {
		t.Fatal(err)
	}
	client.PostJSON(url, oldInvoiceBody()).AssertRedirect(companyURL)
	client.PostJSON(url, oldInvoiceBody()).AssertInvalid("number")
	f.assertArPaymentEvents(t, "city_ledger.old_invoice_added", 1)
	f.assertCompanyArBalance(t, "4850.00")
	open, err := ledger.OpenArInvoices(ctx, f.prop.ID, f.company.ID)
	if err != nil || len(open) != 1 {
		t.Fatalf("open invoices = %+v, %v", open, err)
	}
	doc := open[0]
	if !doc.Migrated || doc.FolioID != nil || doc.Status != models.ArInvoiceOpen || doc.Balance.String() != "4850.00" ||
		doc.Number != "INV-2026-0912" || doc.IssuedOn.String() != "2026-09-12" || doc.DueOn == nil || doc.DueOn.String() != "2026-10-12" {
		t.Fatalf("old invoice = %+v", doc)
	}
	client.Get(f.invoiceURL(doc.ID)).AssertInertia("Finance/CityLedger/Invoices/Show").
		AssertProp("invoice.migrated", true).AssertProp("canDownload", false)
	client.Get(f.invoiceURL(doc.ID) + "/pdf").AssertNotFound()
}

func TestAddOldSystemCreditAndIdempotency(t *testing.T) {
	f := setupOldSystem(t)
	ctx := f.client.Context()
	companyURL := oldSystemURL(f, f.company.ID)
	url := companyURL + "/old-system/credits"
	client := f.client.ActingAs(&f.actor).From(companyURL)
	for _, tc := range []struct{ field, value string }{
		{"received_on", "2026-10-10"}, {"amount", "-5.00"}, {"reference", "  "}, {"reason", "  "}, {"idempotency_key", ""},
	} {
		body := oldCreditBody()
		body[tc.field] = tc.value
		client.PostJSON(url, body).AssertInvalid(tc.field)
	}
	f.client.AssertDatabaseCount("ar_payments", 0)
	f.assertArPaymentEvents(t, "city_ledger.old_credit_added", 0)
	client.PostJSON(url, oldCreditBody()).AssertRedirect(companyURL)
	payment, err := db.SelectOne[models.ArPayment](ctx, "select * from ar_payments where property_id = ? and company_id = ?", f.prop.ID, f.company.ID)
	if err != nil {
		t.Fatal(err)
	}
	result, err := ledger.AddOldSystemCredit(ctx, &f.prop, &f.actor, f.company.ID, ledger.OldSystemCreditInput{IdempotencyKey: "old-credit"})
	if err != nil || !result.Replayed || result.Payment.ID != payment.ID {
		t.Fatalf("replay = %+v, %v", result, err)
	}
	f.client.AssertDatabaseCount("ar_payments", 1)
	f.assertArPaymentEvents(t, "city_ledger.old_credit_added", 1)
	f.client.AssertDatabaseHas("payment_methods", db.Values{
		"property_id": f.prop.ID, "id": payment.PaymentMethodID, "type": models.MethodOldSystem, "active": false, "requires_reference": true,
	})
	if payment.ReceiptNumber != nil || payment.DisplayNumber() != "Old system · OR-2026-0345" || payment.ReceivedOn.String() != "2026-09-05" {
		t.Fatalf("old credit = %+v", payment)
	}
	assertUnallocated(t, ctx, payment, "2000.00")
	paymentsURL := f.paymentsURL(f.company.ID)
	client.Get(paymentsURL).AssertInertia("Finance/CityLedger/Companies/Payments").
		AssertProp("payments.0.display_number", payment.DisplayNumber()).AssertProp("payments.0.has_receipt", false).
		AssertPropMissing("methods.4")
	client.Get(fmt.Sprintf("%s/%d/receipt", paymentsURL, payment.ID)).AssertNotFound()
	otherCompany := f.client.Create(factories.Company.For("property", f.prop))
	client.PostJSON(oldSystemURL(f, otherCompany.ID)+"/old-system/credits", oldCreditBody()).AssertInvalid("idempotency_key")
	err = db.Transaction(ctx, func(ctx context.Context) error {
		_, err := db.Exec(ctx, `insert into ar_payments
			(property_id, company_id, payment_method_id, amount, received_on, idempotency_key, received_by)
			values (?, ?, ?, ?, ?, ?, ?)`, f.prop.ID, f.company.ID, payment.PaymentMethodID, payment.Amount, payment.ReceivedOn, "no-reference", f.actor.ID)
		return err
	})
	if err == nil {
		t.Fatal("the database allowed an AR credit without a reference")
	}
}

func TestOldSystemCreditKeysAndOrdinaryPayments(t *testing.T) {
	f := setupOldSystem(t)
	ctx := f.client.Context()
	method := f.paymentMethod(t, models.MethodBankTransfer, true, true)
	client := f.client.ActingAs(&f.actor)
	base := oldSystemURL(f, f.company.ID)
	ordinary := f.recordAr(t, ledger.ArPaymentInput{
		PaymentMethodID: method.ID, Amount: "500.00", Reference: "TRF-9", IdempotencyKey: "old-credit",
	})
	client.PostJSON(base+"/old-system/credits", oldCreditBody()).AssertInvalid("idempotency_key")
	body := oldCreditBody()
	body["idempotency_key"] = "another-old-credit"
	client.PostJSON(base+"/old-system/credits", body).AssertRedirect(base)
	client.PostJSON(f.paymentsURL(f.company.ID), map[string]any{
		"payment_method_id": method.ID, "amount": "500.00", "reference": "TRF-9", "idempotency_key": body["idempotency_key"],
	}).AssertInvalid("idempotency_key")
	oldMethodID, err := db.SelectOne[int64](ctx, "select payment_method_id from ar_payments where property_id = ? and idempotency_key = ?", f.prop.ID, body["idempotency_key"])
	if err != nil {
		t.Fatal(err)
	}
	f.exec(t, "update payment_methods set active = true where property_id = ? and id = ?", f.prop.ID, oldMethodID)
	client.PostJSON(f.paymentsURL(f.company.ID), map[string]any{
		"payment_method_id": oldMethodID, "amount": "500.00", "reference": "TRF-9", "idempotency_key": "ordinary-with-old-method",
	}).AssertInvalid("payment_method_id")
	f.exec(t, "update property_settings set migration_window_days = 0 where property_id = ?", f.prop.ID)
	client.PostJSON(base+"/old-system/credits", body).AssertRedirect(base)
	f.client.AssertDatabaseCount("ar_payments", 2)
	f.assertArPaymentEvents(t, "city_ledger.old_credit_added", 1)
	assertUnallocated(t, ctx, ordinary.Payment, "500.00")
}

func TestOldSystemRoutesPermissionsAndNetBalance(t *testing.T) {
	f := setupOldSystem(t)
	ctx := f.client.Context()
	base := oldSystemURL(f, f.company.ID)
	invoiceURL, creditURL := base+"/old-system/invoices", base+"/old-system/credits"
	ops := fixtures.CreateStaffWithRole(t, f.client, f.prop, models.RoleOperations)
	client := f.client.ActingAs(&ops).From(base)
	client.Get(base).AssertInertia("Finance/CityLedger/Companies/Show").AssertProp("canAddOldSystem", false)
	client.PostJSON(invoiceURL, oldInvoiceBody()).AssertForbidden()
	client.PostJSON(creditURL, oldCreditBody()).AssertForbidden()

	client = f.client.ActingAs(&f.actor).From(base)
	foreign := f.client.Create(factories.Company)
	for _, kind := range []string{"invoices", "credits"} {
		client.PostJSON(oldSystemURL(f, foreign.ID)+"/old-system/"+kind, nil).AssertNotFound()
	}
	client.Get(base).AssertInertia("Finance/CityLedger/Companies/Show").
		AssertProp("canAddOldSystem", true).AssertProp("oldSystem.headroom", "1000.00")
	f.exec(t, "update companies set status = 'suspended' where property_id = ? and id = ?", f.prop.ID, f.company.ID)
	client.PostJSON(invoiceURL, oldInvoiceBody()).AssertInvalid("old_system")
	client.PostJSON(creditURL, oldCreditBody()).AssertInvalid("old_system")
	f.exec(t, "update companies set status = 'active' where property_id = ? and id = ?", f.prop.ID, f.company.ID)
	f.exec(t, "update property_settings set migration_window_days = 0 where property_id = ?", f.prop.ID)
	client.Get(base).AssertInertia("Finance/CityLedger/Companies/Show").AssertProp("canAddOldSystem", false)
	client.PostJSON(invoiceURL, oldInvoiceBody()).AssertInvalid("old_system")
	client.PostJSON(creditURL, oldCreditBody()).AssertInvalid("old_system")
	f.client.AssertDatabaseCount("ar_invoices", 0)
	f.client.AssertDatabaseCount("ar_payments", 0)

	f.exec(t, "update property_settings set migration_window_days = 60 where property_id = ?", f.prop.ID)
	client.PostJSON(creditURL, oldCreditBody()).AssertRedirect(base)
	f.assertCompanyArBalance(t, "-2000.00")
	client.PostJSON(invoiceURL, oldInvoiceBody()).AssertRedirect(base)
	f.assertCompanyArBalance(t, "2850.00")
	client.Get(base).AssertInertia("Finance/CityLedger/Companies/Show").AssertProp("oldSystem.headroom", "-1850.00")
	invoices, err := ledger.OpenArInvoices(ctx, f.prop.ID, f.company.ID)
	if err != nil || len(invoices) != 1 {
		t.Fatalf("open invoices = %+v, %v", invoices, err)
	}
	paymentID, err := db.SelectOne[int64](ctx, "select id from ar_payments where property_id = ? and company_id = ?", f.prop.ID, f.company.ID)
	if err != nil {
		t.Fatal(err)
	}
	allocations, err := ledger.AllocateArPayment(ctx, &f.actor, f.prop.ID, f.company.ID, paymentID, map[int64]string{invoices[0].ID: "2000.00"})
	if err != nil || len(allocations) != 1 {
		t.Fatalf("allocations = %+v, %v", allocations, err)
	}
	f.assertCompanyArBalance(t, "2850.00")
	if balance := f.currentInvoice(t, invoices[0].ID).Balance.String(); balance != "2850.00" {
		t.Fatalf("allocated invoice balance = %s", balance)
	}
}
