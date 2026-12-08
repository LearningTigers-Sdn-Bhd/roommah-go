package accounting_test

import (
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/feature"
	"go.laravel.com/queuetest"

	"app/actions/accounting"
	"app/database/factories"
	"app/features"
	"app/jobs"
)

func TestCompanyBillingSettingsAndManualSync(t *testing.T) {
	f := billingSetup(t, true)
	base := "/p/" + f.p.Code + "/settings/accounting"
	syncPath := base + "/billing-sync"
	f.client.Get(base + "/history").AssertRedirect("/login")
	other := f.client.Create(factories.Property)
	otherOwner := f.client.Create(factories.OwnerOf(other))
	f.client.ActingAs(&otherOwner).Post(syncPath, nil).AssertNotFound()

	form := url.Values{"environment": {"sandbox"}, "guest_account_code": {"300-000"}, "push_company_billing": {"true"}}
	f.client.ActingAs(&f.actor).From(base).Put(base, form).AssertInvalid("push_company_billing")
	f.client.AssertDatabaseHas("accounting_connections", db.Values{"property_id": f.p.ID, "enabled": true, "push_company_billing": true})
	f.connection(t, false, false)
	f.sync(t, 0, 0)
	_, err := db.Exec(f.client.Context(), "update properties set business_date = ? where id = ?", f.p.BusinessDate.AddDays(1), f.p.ID)
	mustBilling(t, err)
	f.connection(t, true, true)
	conn, err := accounting.Connection(f.client.Context(), f.p.ID)
	mustBilling(t, err)
	if conn.CompanyBillingSince == nil || *conn.CompanyBillingSince != f.p.BusinessDate {
		t.Fatalf("billing start date changed after pausing: %v", conn.CompanyBillingSince)
	}

	invoice := f.invoice(t, "INV-MANUAL")
	f.http.Respond(stagingURL+"/sales/invoices", billingAccepted(181))
	f.client.ActingAs(&f.actor).Post(syncPath, nil).AssertRedirect(base + "/history")
	f.client.AssertDatabaseHas("accounting_documents", db.Values{"ar_invoice_id": invoice.ID, "status": "pushed"})
	f.client.ActingAs(&f.actor).Get(base+"/history").AssertInertia("Accounting/History").
		AssertProp("billingEnabled", true).AssertProp("billing.0.number", invoice.Number)
	mustBilling(t, feature.For(&f.p).Deactivate(f.client.Context(), features.AccountingIntegration))
	f.client.ActingAs(&f.actor).Post(syncPath, nil).AssertNotFound()
}

func TestCompanyBillingQueuesAfterLedgerChangesOnlyWhenEnabled(t *testing.T) {
	f := billingSetup(t, true)
	f.connection(t, true, false)
	f.payment(t, "disabled")
	f.queue.AssertNothingPushed()

	f.connection(t, true, true)
	invoice := f.invoice(t, "INV-QUEUED")
	payment := f.payment(t, "enabled")
	f.allocate(t, payment.ID, invoice.ID, "300.00")
	f.queue.AssertPushed(func(job queuetest.Job[jobs.ReconcileCompanyBilling]) bool {
		return job.Job.PropertyID == f.p.ID
	})
	f.http.AssertNothingSent()
}
