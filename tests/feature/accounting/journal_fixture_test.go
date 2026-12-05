package accounting_test

import (
	"fmt"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/feature"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions/access"
	"app/actions/accounting"
	"app/actions/ledger"
	"app/database/factories"
	"app/features"
	"app/integrations/bukku"
	"app/models"
	"app/services"
	"app/tests"
	"app/tests/fixtures"
)

const stagingURL = "https://bukku-staging.example.test"

type journalFixture struct {
	client *laraveltest.Client
	http   *httpclienttest.Fake
	p      models.Property
	owner  models.User
	day    models.BusinessDate
	stay   models.Stay
}

func journalSetup(t *testing.T, mapped, closed bool) journalFixture {
	t.Helper()
	client := tests.New(t)
	client.TravelTo(time.Date(2026, 10, 13, 6, 0, 0, 0, time.UTC))
	fx := fixtures.CreateStayFixture(client)
	ctx := client.Context()
	if err := access.SeedCatalogues(ctx, &fx.Prop); err != nil {
		t.Fatal(err)
	}
	if err := feature.For(&fx.Prop).Activate(ctx, features.AccountingIntegration); err != nil {
		t.Fatal(err)
	}
	services.From(ctx).Bukku = bukku.NewHTTPGateway("https://bukku.example.test", stagingURL)
	http := httpclienttest.New(client).PreventStrayRequests()
	err := accounting.SaveConnection(ctx, &fx.Prop, &fx.User, accounting.ConnectionInput{
		Token: "property-token", Subdomain: "seaview", GuestAccountCode: "300-000", Sandbox: true, Enabled: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	stay := fixtures.CreateBookedStay(t, fx, fx.Prop.BusinessDate, fx.Prop.BusinessDate.AddDays(1), client)
	postJournalMoney(t, client, fx, stay)
	if mapped {
		mapCodes(t, client, fx.Prop.ID)
	}
	day := models.BusinessDate{PropertyID: fx.Prop.ID, Date: fx.Prop.BusinessDate,
		Status: models.BusinessDateOpen, OpenedAt: date.Now(ctx).Add(-time.Hour)}
	if closed {
		day.Status, day.ClosedAt = models.BusinessDateClosed, new(date.Now(ctx))
	}
	if err := model.Create(ctx, &day); err != nil {
		t.Fatal(err)
	}
	return journalFixture{client, http, fx.Prop, fx.User, day, stay}
}

func postJournalMoney(t *testing.T, client *laraveltest.Client, fx fixtures.StayFixture, stay models.Stay) {
	t.Helper()
	ctx := client.Context()
	folio, err := ledger.FindOrCreateFolio(ctx, &fx.Prop, &stay)
	if err != nil {
		t.Fatal(err)
	}
	room := client.Create(factories.FolioLine.For("folio", folio), func(line *models.FolioLine) {
		line.SourceType, line.SourceID = new("stay_night"), &stay.ID
	})
	sst, err := model.Query[models.Tax]().WhereEq("property_id", fx.Prop.ID).WhereEq("code", "SST").First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	client.Create(factories.FolioLine.For("folio", folio), func(line *models.FolioLine) {
		line.Kind, line.TaxID, line.ParentLineID = models.TransactionTax, &sst.ID, &room.ID
		line.Amount, line.UnitAmount = numeric.FromInt(6), numeric.FromInt(6)
	})
	if _, err := ledger.RecordCashPayment(ctx, &fx.Prop, &fx.User, stay.ID, ledger.RecordPaymentInput{
		Amount: numeric.FromInt(50), Purpose: models.PurposeAdvance, IdempotencyKey: "test-cash",
	}); err != nil {
		t.Fatal(err)
	}
}

func mapCodes(t *testing.T, client *laraveltest.Client, propertyID int64) {
	t.Helper()
	values := map[string]string{"unit_revenue": "500-000", "sst_tax": "600-000", "cash_payment": "100-000"}
	mappings := make(map[string]string, len(values))
	for key, account := range values {
		code, err := model.Query[models.TransactionCode]().WhereEq("property_id", propertyID).WhereEq("system_key", key).First(client.Context())
		if err != nil {
			t.Fatal(err)
		}
		mappings[fmt.Sprint(code.ID)] = account
	}
	if err := accounting.SaveMappings(client.Context(), propertyID, nil, mappings); err != nil {
		t.Fatal(err)
	}
}

func (f journalFixture) allowAccounts() {
	f.http.Respond(stagingURL+"/accounts*", httpclienttest.JSON(map[string]any{"accounts": []any{
		map[string]any{"id": 11, "code": "500-000"}, map[string]any{"id": 12, "code": "600-000"},
		map[string]any{"id": 13, "code": "100-000"}, map[string]any{"id": 14, "code": "300-000"},
	}}))
}

func (f journalFixture) sync(t *testing.T) models.AccountingSync {
	t.Helper()
	row, err := model.Query[models.AccountingSync]().WhereEq("property_id", f.p.ID).WhereEq("business_date_id", f.day.ID).First(f.client.Context())
	if err != nil {
		t.Fatal(err)
	}
	return row
}
