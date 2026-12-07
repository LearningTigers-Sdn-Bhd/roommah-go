package inventory_test

import (
	"fmt"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/actions/core"
	"app/models"
	"app/tests"
	"app/tests/fixtures"
)

func TestChildPriceQuoteExamples(t *testing.T) {
	for _, tc := range []struct {
		name, nightly, pricing, price, total string
		adults                               int
		ages                                 []int
		occupancy                            map[string]string
		extra                                string
	}{
		{"infant and half rate with occupancy price", "400.00", "percent", "50.00", "800.00", 2, []int{2, 8}, map[string]string{"2": "600.00"}, "200.00"},
		{"supplement for one adult", "100.00", "fixed", "35.00", "130.00", 1, nil, nil, "0.00"},
		{"two adults", "100.00", "fixed", "35.00", "200.00", 2, nil, nil, "0.00"},
		{"fixed price with two adults", "100.00", "fixed", "35.00", "235.00", 2, []int{5}, nil, "35.00"},
		{"older child waives supplement", "100.00", "fixed", "35.00", "135.00", 1, []int{5}, nil, "35.00"},
		{"infant keeps supplement", "100.00", "fixed", "35.00", "130.00", 1, []int{2}, nil, "0.00"},
		{"percentage rounds half up", "100.05", "percent", "50.00", "150.08", 1, []int{5}, nil, "50.03"},
		{"age past the last group counts as an adult", "100.00", "fixed", "35.00", "200.00", 1, []int{15}, nil, "0.00"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client := tests.New(t)
			f := fixtures.CreateStayFixture(client)
			client = client.ActingAs(&f.User)
			prices := seedChildPricePlan(t, client, f, tc.nightly, tc.occupancy)
			saveChildPriceFixture(client, f, prices, tc.pricing, tc.price)
			staffBookChildAges(client, f, f.Plan.ID, tc.adults, tc.ages)
			client.AssertDatabaseHas("stay_nights", db.Values{"rate_plan_id": f.Plan.ID, "amount": tc.total, "extra_amount": tc.extra})
			client.AssertDatabaseCount("stay_child_ages", len(tc.ages))
		})
	}
}

func TestDerivedQuotesInheritChildPrices(t *testing.T) {
	for _, tc := range []struct{ kind, adjustment, total string }{{"amount", "10", "270.00"}, {"percent", "-50", "120.00"}} {
		t.Run(tc.kind, func(t *testing.T) {
			client := tests.New(t)
			f := fixtures.CreateStayFixture(client)
			client = client.ActingAs(&f.User)
			prices := seedChildPricePlan(t, client, f, "100.00", nil)
			saveChildPriceFixture(client, f, prices, "fixed", "40.00")
			base := "/p/" + f.Prop.Code + "/rates"
			child := createTestFollower(t, client, f, base, tc.kind, tc.adjustment)
			staffBookChildAges(client, f, child.ID, 2, []int{6})
			client.AssertDatabaseHas("stay_nights", db.Values{"rate_plan_id": child.ID, "amount": tc.total})
		})
	}
}

func TestChildPriceSettingsReview(t *testing.T) {
	client := tests.New(t)
	f := fixtures.CreateStayFixture(client)
	client = client.ActingAs(&f.User)
	groups := seedChildPricePlan(t, client, f, "100.00", nil)
	base := "/p/" + f.Prop.Code
	client.PostJSON(base+"/stays", childBookingInput(f, f.Plan.ID, 2, []int{5})).AssertInvalid("child_ages")
	saveChildPriceFixture(client, f, groups, "fixed", "35.00")
	settings := base + "/settings/age-groups"
	client.PutJSON(settings, map[string]any{"groups": []map[string]any{
		{"id": groups[0].ID, "label": "Infant", "max_age": 3}, {"id": groups[1].ID, "label": "Child", "max_age": 11},
		{"label": "Teen", "max_age": 17},
	}}).AssertRedirect(settings)
	client.AssertDatabaseHas("rate_plans", db.Values{"id": f.Plan.ID, "needs_child_price_review": true})
	url := childPricesURL(f)
	client.Get(url).AssertInertia("Rates/ChildPrices").AssertProp("prices.2.pricing", "free")
	client.PutJSON(url, map[string]any{"prices": []map[string]any{{"age_group_id": groups[0].ID, "pricing": "free"}}}).AssertInvalid("prices")
	current, err := core.PropertyAgeGroups(client.Context(), f.Prop.ID)
	if err != nil {
		t.Fatal(err)
	}
	saveChildPriceFixture(client, f, current, "fixed", "35.00")
	client.AssertDatabaseHas("rate_plans", db.Values{"id": f.Plan.ID, "needs_child_price_review": false})
}

func seedChildPricePlan(t *testing.T, client *laraveltest.Client, f fixtures.StayFixture, price string, occupancy map[string]string) []models.PropertyAgeGroup {
	t.Helper()
	ctx := client.Context()
	if err := core.SeedPropertyAgeGroups(ctx, f.Prop.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := model.Query[models.RatePlan]().WhereEq("property_id", f.Prop.ID).WhereEq("id", f.Plan.ID).
		Update(ctx, db.Values{"pricing_basis": models.PricingPerGuest, "single_supplement": "30.00"}); err != nil {
		t.Fatal(err)
	}
	path := "/p/" + f.Prop.Code + "/rates/calendar"
	client.PutJSON(path, map[string]any{"rate_plan_id": f.Plan.ID, "unit_type_id": f.UnitType.ID, "amount": price, "occupancy_prices": occupancy,
		"from": f.Prop.BusinessDate.String(), "to": f.Prop.BusinessDate.String()}).AssertRedirect(path)
	groups, err := core.PropertyAgeGroups(ctx, f.Prop.ID)
	if err != nil || len(groups) != 2 {
		t.Fatalf("expected default property groups, have %+v and error %v", groups, err)
	}
	return groups
}

func childPricesURL(f fixtures.StayFixture) string {
	return fmt.Sprintf("/p/%s/rates/plans/%d/child-prices", f.Prop.Code, f.Plan.ID)
}

func saveChildPriceFixture(client *laraveltest.Client, f fixtures.StayFixture, groups []models.PropertyAgeGroup, pricing, value string) {
	prices := make([]map[string]any, 0, len(groups))
	for _, group := range groups {
		price := map[string]any{"age_group_id": group.ID, "pricing": "free"}
		if group.MinAge == 4 {
			price["pricing"], price["value"] = pricing, value
		}
		prices = append(prices, price)
	}
	url := childPricesURL(f)
	client.PutJSON(url, map[string]any{"prices": prices}).AssertRedirect(url)
}

func childBookingInput(f fixtures.StayFixture, planID int64, adults int, ages []int) map[string]any {
	return map[string]any{"unit_type_id": f.UnitType.ID, "rate_plan_id": planID, "guest_name": "Ali Hassan",
		"arrival_date": f.Prop.BusinessDate.String(), "departure_date": f.Prop.BusinessDate.AddDays(1).String(),
		"adults": adults, "children": len(ages), "child_ages": ages}
}

func staffBookChildAges(client *laraveltest.Client, f fixtures.StayFixture, planID int64, adults int, ages []int) {
	client.PostJSON("/p/"+f.Prop.Code+"/stays", childBookingInput(f, planID, adults, ages)).AssertRedirectContains("/folio")
}
