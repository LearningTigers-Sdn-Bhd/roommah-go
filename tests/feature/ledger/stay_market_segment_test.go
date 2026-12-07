package ledger_test

import (
	"fmt"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
	"app/tests/fixtures"
)

func TestStayMarketSegmentChanges(t *testing.T) {
	client := tests.New(t)
	f := fixtures.CreateStayFixture(client)
	client = client.ActingAs(&f.User)
	market := client.Create(factories.MarketSegment.For("property", f.Prop), func(s *models.MarketSegment) { s.Name = "Leisure" })
	foreign := client.Create(factories.MarketSegment)
	base := "/p/" + f.Prop.Code
	client.Get(base+"/stays/create").AssertInertia("Stays/Create").AssertProp("marketSegments.0.name", "Leisure")
	client.PostJSON(base+"/stays", map[string]any{"unit_type_id": f.UnitType.ID, "rate_plan_id": f.Plan.ID,
		"arrival_date": f.Prop.BusinessDate.String(), "departure_date": f.Prop.BusinessDate.AddDays(1).String(),
		"market_segment_id": market.ID, "adults": 2, "guest_name": "Ali Hassan"}).AssertRedirectContains("/folio")
	stay, err := model.Query[models.Stay]().WhereEq("property_id", f.Prop.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseHas("stays", db.Values{"id": stay.ID, "market_segment_id": market.ID})
	if _, err := model.Query[models.Stay]().WhereEq("property_id", f.Prop.ID).WhereEq("id", stay.ID).Update(client.Context(), db.Values{"status": models.StayCheckedOut}); err != nil {
		t.Fatal(err)
	}
	edit := fmt.Sprintf("%s/stays/%d/market-segment", base, stay.ID)
	setting := fmt.Sprintf("%s/settings/market-segments/%d", base, market.ID)
	client.PutJSON(setting, map[string]any{"name": market.Name, "active": false}).AssertRedirect(base + "/settings/market-segments")
	client.DeleteJSON(setting).AssertInvalid("name")
	client.PutJSON(edit, map[string]any{"market_segment_id": market.ID}).AssertRedirectContains("/stays/")
	client.PutJSON(edit, map[string]any{"market_segment_id": foreign.ID}).AssertInvalid("market_segment_id")
	client.PutJSON(edit, map[string]any{"market_segment_id": nil}).AssertRedirectContains("/stays/")
	client.PutJSON(edit, map[string]any{"market_segment_id": market.ID}).AssertInvalid("market_segment_id")
	client.AssertDatabaseHas("stays", db.Values{"id": stay.ID, "market_segment_id": nil, "status": models.StayCheckedOut})
}
