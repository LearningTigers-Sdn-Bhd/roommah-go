package accounting_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/feature"
	"go.laravel.com/model"
	"go.laravel.com/queuetest"

	"app/actions/accounting"
	"app/actions/ledger"
	"app/database/factories"
	"app/features"
	"app/jobs"
	"app/models"
)

func TestNightAuditQueuesClosedDateWithAccountingOn(t *testing.T) {
	f := journalSetup(t, true, false)
	q := queuetest.New(f.client)
	if _, err := ledger.RunNightAudit(f.client.Context(), &f.p, &f.owner, models.AuditTriggerManual, false, ""); err != nil {
		t.Fatal(err)
	}
	q.AssertPushed(func(job queuetest.Job[jobs.PushDailyJournal]) bool {
		return job.Job.PropertyID == f.p.ID && job.Job.BusinessDateID == f.day.ID
	})
	f.http.AssertNothingSent()
}

func TestSettingsAndMappingRoutesKeepPropertyBoundaries(t *testing.T) {
	f := journalSetup(t, true, true)
	base := "/p/" + f.p.Code + "/settings/accounting"
	f.client.ActingAs(&f.owner).Get(base).AssertOK().AssertInertia("Accounting/Connection").AssertProp("hasCredentials", true)
	f.allowAccounts()
	f.client.ActingAs(&f.owner).Post(base+"/connection-tests", url.Values{}).AssertRedirect(base)
	secrets, err := accounting.Connection(f.client.Context(), f.p.ID)
	if err != nil || secrets.TokenEncrypted == "property-token" || secrets.SubdomainEncrypted == "seaview" {
		t.Fatal("Bukku credentials were not encrypted")
	}
	other := f.client.Create(factories.Property)
	otherOwner := f.client.Create(factories.OwnerOf(other))
	otherBase := "/p/" + other.Code + "/settings/accounting"
	f.client.ActingAs(&otherOwner).Get(otherBase).AssertNotFound()
	if err := feature.For(&other).Activate(f.client.Context(), features.AccountingIntegration); err != nil {
		t.Fatal(err)
	}
	code, err := model.Query[models.TransactionCode]().WhereEq("property_id", f.p.ID).WhereEq("system_key", "unit_revenue").First(f.client.Context())
	if err != nil {
		t.Fatal(err)
	}
	f.client.ActingAs(&otherOwner).PutJSON(otherBase+"/mappings", map[string]any{"mappings": map[string]string{fmt.Sprint(code.ID): "foreign"}}).AssertNotFound()
	f.client.AssertDatabaseHas("transaction_codes", db.Values{"id": code.ID, "gl_account_code": "500-000"})
	f.client.ActingAs(&f.owner).PutJSON(base+"/mappings", map[string]any{"mappings": map[string]string{fmt.Sprint(code.ID): "updated"}}).
		AssertRedirect(base + "/accounts")
	f.client.AssertDatabaseHas("transaction_codes", db.Values{"id": code.ID, "gl_account_code": "updated"})
	if err := accounting.PushDailyJournal(f.client.Context(), f.p.ID, f.day.ID); err == nil {
		t.Fatal("the new mapping does not exist at Bukku")
	}
	sync := f.sync(t)
	f.client.ActingAs(&otherOwner).Post(fmt.Sprintf("%s/syncs/%d/retries", otherBase, sync.ID), nil).AssertNotFound()
}

func TestFeatureOffAndOpenDateDoNotPush(t *testing.T) {
	f := journalSetup(t, true, false)
	f.client.Attempt(jobs.PushDailyJournal{PropertyID: f.p.ID, BusinessDateID: f.day.ID}).AssertSucceeded()
	if err := feature.For(&f.p).Deactivate(f.client.Context(), features.AccountingIntegration); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(f.client.Context(), "update business_dates set status = 'closed', closed_at = now() where property_id = ? and id = ?", f.p.ID, f.day.ID); err != nil {
		t.Fatal(err)
	}
	f.client.Attempt(jobs.PushDailyJournal{PropertyID: f.p.ID, BusinessDateID: f.day.ID}).AssertSucceeded()
	f.client.AssertDatabaseMissing("accounting_syncs", db.Values{"property_id": f.p.ID})
	f.http.AssertNothingSent()
}

func TestAnEmptyClosedDateIsSkipped(t *testing.T) {
	f := journalSetup(t, true, true)
	f.day.ID, f.day.Date = 0, f.day.Date.AddDays(1)
	if err := model.Create(f.client.Context(), &f.day); err != nil {
		t.Fatal(err)
	}
	job := jobs.PushDailyJournal{PropertyID: f.p.ID, BusinessDateID: f.day.ID}
	f.client.Attempt(job).AssertSucceeded()
	f.client.Attempt(job).AssertSucceeded()
	if row := f.sync(t); row.Status != models.AccountingSkipped || row.Attempts != 1 {
		t.Fatalf("unexpected empty journal sync: %+v", row)
	}
	f.http.AssertNothingSent()
}
