package accounting_test

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/feature"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/queuetest"

	"app/actions/access"
	"app/actions/accounting"
	"app/actions/ledger"
	"app/database/factories"
	"app/features"
	"app/integrations/bukku"
	"app/models"
	"app/services"
	"app/tests"
)

type billingFixture struct {
	client  *laraveltest.Client
	http    *httpclienttest.Fake
	queue   *queuetest.Fake
	p       models.Property
	actor   models.User
	company models.Company
	bank    models.PaymentMethodConfig
}

func billingSetup(t *testing.T, mapped bool, contacts ...httpclienttest.Answer) billingFixture {
	t.Helper()
	client := tests.New(t)
	ctx := client.Context()
	p := client.Create(factories.Property)
	owner := client.Create(factories.OwnerOf(p))
	company := client.Create(factories.Company.For("property", p))
	mustBilling(t, access.SeedCatalogues(ctx, &p))
	mustBilling(t, feature.For(&p).Activate(ctx, features.AccountingIntegration))
	mustBilling(t, model.Create(ctx, &models.BusinessDate{PropertyID: p.ID, Date: p.BusinessDate,
		Status: models.BusinessDateOpen, OpenedAt: date.Now(ctx)}))
	services.From(ctx).Bukku = bukku.NewHTTPGateway("https://bukku.example.test", stagingURL)
	f := billingFixture{client: client, http: httpclienttest.New(client).PreventStrayRequests(),
		queue: queuetest.New(client), p: p, actor: owner, company: company}
	f.connection(t, true, true)
	bank, err := model.Query[models.PaymentMethodConfig]().WhereEq("property_id", p.ID).WhereEq("type", models.MethodBankTransfer).First(ctx)
	mustBilling(t, err)
	f.bank = bank
	if mapped {
		f.mapCode(t, "DIRECT_BILL", "300-100")
		f.mapCode(t, "BANK_TRANSFER", "100-200")
	}
	f.http.Respond(stagingURL+"/accounts*", httpclienttest.JSON(map[string]any{"accounts": []any{
		map[string]any{"id": 31, "code": "300-100"}, map[string]any{"id": 32, "code": "100-200"},
	}}))
	if len(contacts) == 0 {
		contacts = []httpclienttest.Answer{httpclienttest.JSON(map[string]any{"contact": map[string]int{"id": 701}})}
	}
	f.http.Respond(stagingURL+"/contacts", contacts[0])
	return f
}

func mustBilling(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func (f billingFixture) connection(t *testing.T, enabled, billing bool) {
	t.Helper()
	mustBilling(t, accounting.SaveConnection(f.client.Context(), &f.p, &f.actor, accounting.ConnectionInput{
		Token: "property-token", Subdomain: "seaview", GuestAccountCode: "300-000", Sandbox: true,
		Enabled: enabled, PushCompanyBilling: billing,
	}))
}

func (f billingFixture) mapCode(t *testing.T, code, account string) {
	t.Helper()
	ctx := f.client.Context()
	id, err := db.SelectOne[int64](ctx, "select id from transaction_codes where property_id = ? and code = ?", f.p.ID, code)
	mustBilling(t, err)
	mustBilling(t, accounting.SaveMappings(ctx, f.p.ID, &f.actor, map[string]string{fmt.Sprint(id): account}))
}

func (f billingFixture) invoice(t *testing.T, number string, customize ...func(*models.ArInvoice)) models.ArInvoice {
	t.Helper()
	due, err := date.Parse("2026-11-03")
	mustBilling(t, err)
	invoice := models.ArInvoice{PropertyID: f.p.ID, CompanyID: f.company.ID, Type: models.ArInvoiceSale,
		Number: number, IssuedOn: f.p.BusinessDate, DueOn: &due,
		Amount: numeric.MustParse("500.00"), Status: models.ArInvoiceOpen, CreatedBy: f.actor.ID}
	for _, apply := range customize {
		apply(&invoice)
	}
	mustBilling(t, model.Create(f.client.Context(), &invoice))
	return invoice
}

func (f billingFixture) payment(t *testing.T, key string) models.ArPayment {
	t.Helper()
	result, err := ledger.RecordArPayment(f.client.Context(), &f.p, &f.actor, f.company.ID, ledger.ArPaymentInput{
		Amount: "500.00", PaymentMethodID: f.bank.ID, IdempotencyKey: key, Reference: "Bank transfer",
	})
	mustBilling(t, err)
	return result.Payment
}

func (f billingFixture) allocate(t *testing.T, payment, invoice int64, amount string) models.ArAllocation {
	t.Helper()
	lines, err := ledger.AllocateArPayment(f.client.Context(), &f.actor, f.p.ID, f.company.ID, payment, map[int64]string{invoice: amount})
	mustBilling(t, err)
	return lines[0]
}

func (f billingFixture) sync(t *testing.T, changed, failed int) {
	t.Helper()
	got, err := accounting.ReconcileCompanyBilling(f.client.Context(), f.p.ID)
	mustBilling(t, err)
	if got.Changed != changed || got.Failed != failed {
		t.Fatalf("sync = %+v, want %d changed and %d failed", got, changed, failed)
	}
}

func billingAccepted(id int) httpclienttest.Response {
	return httpclienttest.JSON(map[string]any{"transaction": map[string]int{"id": id}})
}

func billingRequests(f billingFixture, method, path string) []httpclienttest.Request {
	var out []httpclienttest.Request
	for _, r := range f.http.Sent() {
		if r.Method == method && strings.SplitN(r.URL, "?", 2)[0] == stagingURL+path {
			out = append(out, *r)
		}
	}
	return out
}

func requestJSON[T any](t *testing.T, req httpclienttest.Request) T {
	t.Helper()
	var input T
	mustBilling(t, json.Unmarshal(req.Body, &input))
	return input
}
