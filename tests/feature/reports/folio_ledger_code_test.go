package reports_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/model"

	"app/actions/access"
	"app/models"
	"app/tests"
	"app/tests/fixtures"
)

func TestFolioLedgerUsesCurrentUnitRevenueCode(t *testing.T) {
	client := tests.New(t)
	fx := fixtures.CreateStayFixture(client)
	ctx := client.Context()
	if err := access.SeedCatalogues(ctx, &fx.Prop); err != nil {
		t.Fatal(err)
	}
	day := fx.Prop.BusinessDate
	stay := fixtures.CreateBookedStay(t, fx, day, day.AddDays(1), client)
	base := fmt.Sprintf("/p/%s", fx.Prop.Code)
	client = client.ActingAs(&fx.User)
	client.Post(fmt.Sprintf("%s/stays/%d/night-charges", base, stay.ID), url.Values{"date": {day.String()}}).
		AssertRedirect(fmt.Sprintf("%s/stays/%d/folio", base, stay.ID))
	path := base + "/reports/folio-ledger"
	client.Get(path+"?code=UNIT").AssertOK().AssertInertia("Reports/Show").
		AssertProp("result.sections.0.rows.0.2", stay.Reference).AssertProp("result.sections.0.rows.0.4", "UNIT")
	code, err := model.Query[models.TransactionCode]().WhereEq("property_id", fx.Prop.ID).WhereEq("system_key", "unit_revenue").First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	code.Code = "NIGHTLY_REVENUE"
	if err := model.Save(ctx, &code); err != nil {
		t.Fatal(err)
	}
	client.Get(path+"?code=NIGHTLY_REVENUE").AssertOK().AssertInertia("Reports/Show").
		AssertProp("result.sections.0.rows.0.2", stay.Reference).AssertProp("result.sections.0.rows.0.4", "NIGHTLY_REVENUE")
	client.Get(path + "?code=UNIT").AssertOK().AssertInertia("Reports/Show").AssertPropMissing("result.sections.0.rows.0")
	client.Post(path+"/export", url.Values{"code": {"NIGHTLY_REVENUE"}, "format": {"csv"}}).
		AssertOK().AssertSee(stay.Reference).AssertSee("NIGHTLY_REVENUE")
}
