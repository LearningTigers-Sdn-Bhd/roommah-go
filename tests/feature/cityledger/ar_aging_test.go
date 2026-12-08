package cityledger_test

import (
	"context"
	"encoding/csv"
	"fmt"
	"strings"
	"sync/atomic"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/numeric"

	"app/actions/reports"
	"app/database/factories"
	"app/models"
	"app/tests/fixtures"
)

func TestArAgingAllBucketBoundaries(t *testing.T) {
	f := setupAr(t, "")
	for i, tc := range []struct {
		due    string
		bucket int
	}{
		{"2026-11-30", 1}, {"2026-10-31", 1}, {"2026-10-30", 2}, {"2026-10-01", 2},
		{"2026-09-30", 3}, {"2026-09-01", 3}, {"2026-08-31", 4}, {"2026-08-02", 4}, {"2026-08-01", 5},
	} {
		row := f
		row.company = f.client.Create(factories.Company.For("property", f.prop), func(c *models.Company) {
			c.Name = fmt.Sprintf("Boundary %d", i)
		})
		row.arInvoice(t, "100.00", tc.due)
	}
	section := agingReport(t, f)
	if len(section.Rows) != 9 {
		t.Fatalf("got %d aging rows, want 9", len(section.Rows))
	}
	for i, wantBucket := range []int{1, 1, 2, 2, 3, 3, 4, 4, 5} {
		for col, amount := range section.Rows[i][1:] {
			want := "0.00"
			if col+1 == wantBucket || col == 6 {
				want = "100.00"
			}
			if amount != want {
				t.Errorf("aging row %d column %d amount %s, want %s", i, col+1, amount, want)
			}
		}
	}
	if section.Totals[7] != "900.00" {
		t.Fatalf("aging totals = %v", section.Totals)
	}
}

func TestArAgingPartialBalanceAndCredit(t *testing.T) {
	f := setupAr(t, "")
	method := f.paymentMethod(t, models.MethodBankTransfer, true, false)
	partly := f.arInvoice(t, "500.00", "2026-10-20")
	reportCredit(t, f, partly, "CN-PART", "2026-10-20", "-100.00")
	payment := reportPayment(t, f, method.ID, "150.00", "2026-10-20")
	reportAllocation(f, payment.ID, partly.ID, "150.00")
	f.arInvoice(t, "999.00", "2026-10-01", func(a *models.ArInvoice) { a.Status = models.ArInvoiceSettled })
	f.arInvoice(t, "999.00", "2026-10-01", func(a *models.ArInvoice) { a.Status = models.ArInvoiceVoid })

	bravo := f
	bravo.company = f.client.Create(factories.Company.For("property", f.prop), func(c *models.Company) { c.Name = "Bravo" })
	bravo.arInvoice(t, "300.00", "2026-11-30")
	reportPayment(t, bravo, method.ID, "120.00", "2026-10-20")
	reportPayment(t, bravo, method.ID, "999.00", "2026-10-20", voidReportPayment(bravo))
	section := agingReport(t, f)
	if row := section.Rows[0]; row[2] != "250.00" || row[6] != "0.00" || row[7] != "250.00" {
		t.Errorf("partial balance row = %v", row)
	}
	if row := section.Rows[1]; row[1] != "300.00" || row[6] != "-120.00" || row[7] != "180.00" {
		t.Errorf("unallocated credit row = %v", row)
	}
}

func TestArAgingCreditOnlyAndConstantQueries(t *testing.T) {
	var queries atomic.Int64
	f := setupAr(t, "", laraveltest.OptionFunc(func(_ testing.TB, options *laravel.Options) {
		options.QueryListener = func(context.Context, db.ExecutedQuery) { queries.Add(1) }
	}))
	f.exec(t, "update companies set name = 'Alpha' where id = ?", f.company.ID)
	f.arInvoice(t, "10.00", "2026-10-30")
	foreign := f
	foreign.prop = f.client.Create(factories.Property)
	foreign.company = f.client.Create(factories.Company.For("property", foreign.prop))
	foreign.arInvoice(t, "10.00", "2026-10-30")
	queries.Store(0)
	agingReport(t, f)
	few := queries.Load()

	bravo := f
	bravo.company = f.client.Create(factories.Company.For("property", f.prop), func(c *models.Company) { c.Name = "Bravo" })
	method := f.paymentMethod(t, models.MethodBankTransfer, true, false)
	reportPayment(t, bravo, method.ID, "75.00", "2026-10-20")
	f.client.Create(factories.Company.For("property", f.prop), func(c *models.Company) { c.Name = "Empty" })
	queries.Store(0)
	section := agingReport(t, f)
	if few == 0 || queries.Load() != few {
		t.Errorf("aging query count changed from %d to %d", few, queries.Load())
	}
	if len(section.Rows) != 2 || section.Rows[0][0] != "Alpha" || section.Rows[1][0] != "Bravo" || section.Totals[7] != "-65.00" {
		t.Fatalf("unexpected aging rows or totals: %v, %v", section.Rows, section.Totals)
	}
}

func TestArAgingPageAndExports(t *testing.T) {
	f := setupAr(t, "")
	f.exec(t, "update companies set name = ? where id = ?", "  =2+3", f.company.ID)
	f.arInvoice(t, "100.00", "2026-10-02")
	url := "/p/" + f.prop.Code + "/finance/city-ledger/aging"
	f.client.Get(url).AssertRedirect("/login")
	cleaner := fixtures.CreateStaffWithRole(t, f.client, f.prop, models.RoleCleaning)
	for _, suffix := range []string{"", ".csv", ".pdf"} {
		f.client.ActingAs(&cleaner).Get(url + suffix).AssertForbidden()
	}
	ops := fixtures.CreateStaffWithRole(t, f.client, f.prop, models.RoleOperations)
	client := f.client.ActingAs(&ops)
	client.Get(url).AssertInertia("Finance/CityLedger/Aging").
		AssertProp("asAt", f.prop.BusinessDate.String()).AssertProp("section.rows.0.2", "100.00").AssertProp("section.totals.7", "100.00")
	client.Get(url+"?as_at=2026-09-22").AssertInertia("Finance/CityLedger/Aging").AssertProp("section.rows.0.1", "100.00")
	client.Get(url+"?as_at=2026-12-31").AssertInertia("Finance/CityLedger/Aging").AssertProp("asAt", f.prop.BusinessDate.String())
	download := client.Get(url+".csv").AssertOK().AssertHeaderContains("Content-Type", "text/csv")
	rows, err := csv.NewReader(strings.NewReader(strings.TrimPrefix(download.Body, "\ufeff"))).ReadAll()
	if err != nil || len(rows) != 3 || rows[1][0] != "'  =2+3" || rows[2][7] != "100.00" {
		t.Fatalf("unexpected aging CSV rows %v, error %v", rows, err)
	}
	checkPdf(t, client.Get(url+".pdf"), []string{"AR aging", "100.00"}, nil)
}

func agingReport(t *testing.T, f arFixture) reports.Section {
	t.Helper()
	day := reportDay(t, "2026-10-31")
	report, _ := reports.Find(reports.ArAgingKey)
	result, err := reports.Build(f.client.Context(), &f.prop, report, reports.Filters{From: day, To: day})
	if err != nil {
		t.Fatal(err)
	}
	return result.Sections[0]
}

func reportDay(t *testing.T, raw string) date.Date {
	t.Helper()
	day, err := date.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	return day
}

func reportPayment(t *testing.T, f arFixture, methodID int64, amount, day string, edits ...func(*models.ArPayment)) models.ArPayment {
	t.Helper()
	return f.client.Create(factories.ArPayment, func(p *models.ArPayment) {
		p.PropertyID, p.CompanyID, p.PaymentMethodID, p.ReceivedBy = f.prop.ID, f.company.ID, methodID, f.actor.ID
		p.Amount, p.ReceivedOn = numeric.MustParse(amount), reportDay(t, day)
		for _, edit := range edits {
			edit(p)
		}
	})
}

func voidReportPayment(f arFixture) func(*models.ArPayment) {
	return func(p *models.ArPayment) {
		p.VoidedAt, p.VoidedBy = new(date.Now(f.client.Context())), &f.actor.ID
	}
}

func reportAllocation(f arFixture, paymentID, invoiceID int64, amount string) {
	f.client.Create(factories.ArAllocation, func(a *models.ArAllocation) {
		a.PropertyID, a.ArPaymentID, a.ArInvoiceID, a.CreatedBy = f.prop.ID, paymentID, invoiceID, f.actor.ID
		a.Amount = numeric.MustParse(amount)
	})
}

func reportCredit(t *testing.T, f arFixture, invoice models.ArInvoice, number, day, amount string) {
	t.Helper()
	f.arInvoice(t, amount, "", func(a *models.ArInvoice) {
		a.Type, a.Status, a.CreditForInvoiceID, a.DueOn = models.ArCreditNote, models.ArInvoiceSettled, &invoice.ID, nil
		a.Number, a.IssuedOn, a.Reason = number, reportDay(t, day), new("Wrong rate")
	})
}
