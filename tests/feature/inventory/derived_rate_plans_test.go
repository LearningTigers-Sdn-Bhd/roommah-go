package inventory_test

import (
	"fmt"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/database/factories"
	"app/models"
	"app/tests"
	"app/tests/fixtures"
)

func TestDerivedRateConversionKeepsRestrictions(t *testing.T) {
	client := tests.New(t)
	f := fixtures.CreateStayFixture(client)
	client = client.ActingAs(&f.User)
	child := client.Create(factories.RatePlan.For("property", f.Prop).For("unit_type", f.UnitType), func(p *models.RatePlan) {
		p.NightlyRate = numeric.MustParse("150.00")
	})
	base := "/p/" + f.Prop.Code + "/rates"
	day := f.Prop.BusinessDate.String()
	setDerivedTestPrice(t, client, base, f, f.Plan.ID, "200.00")
	prices := map[string]any{"rate_plan_id": child.ID, "unit_type_id": f.UnitType.ID, "from": day, "to": day,
		"amount": "150.00", "occupancy_prices": map[string]string{"1": "120.00"}, "min_stay": 2}
	client.PutJSON(base+"/calendar", prices).AssertRedirect(base + "/calendar")
	client.PutJSON(base+"/calendar", map[string]any{"rate_plan_id": child.ID, "unit_type_id": f.UnitType.ID, "from": day, "to": day, "stop_sell": true}).AssertRedirect(base + "/calendar")
	client.AssertDatabaseHas("rate_occupancy_prices", db.Values{"amount": "120.00"})
	edit := fmt.Sprintf("%s/plans/%d/derivation", base, child.ID)
	client.PutJSON(edit, map[string]any{"parent_rate_plan_id": f.Plan.ID, "derivation": "percent", "derivation_value": "-15"}).AssertInvalid("confirm_clear_prices")
	client.AssertDatabaseHas("daily_rates", db.Values{"rate_plan_id": child.ID, "amount": "150.00"})
	client.PutJSON(edit, map[string]any{"parent_rate_plan_id": f.Plan.ID, "derivation": "percent", "derivation_value": "-15", "confirm_clear_prices": true}).AssertRedirect(edit)
	client.AssertDatabaseHas("daily_rates", db.Values{"property_id": f.Prop.ID, "rate_plan_id": child.ID, "min_stay": 2, "amount": nil})
	client.AssertDatabaseCount("rate_occupancy_prices", 0)
	client.AssertDatabaseHas("rate_plans", db.Values{"property_id": f.Prop.ID, "id": child.ID, "parent_rate_plan_id": f.Plan.ID, "nightly_rate": "0.00"})
	client.Get(edit).AssertInertia("Rates/Derivation").AssertProp("view.plan.derivation_value", "-15.00")
	client.Get(base+"/calendar").AssertInertia("Rates/Calendar").AssertProp("calendar.groups.0.plans.1.cells.0.amount", "170.00")
	client.PutJSON(base+"/calendar", prices).AssertInvalid("amount")
	client.Post(fmt.Sprintf("%s/plans/%d/extensions", base, child.ID), nil).AssertInvalid("plan")
	client.Post(fmt.Sprintf("%s/plans/%d/archives", base, f.Plan.ID), nil).AssertInvalid("plan")
	client.PutJSON(edit, map[string]any{"parent_rate_plan_id": nil}).AssertRedirect(edit)
	client.AssertDatabaseHas("rate_plans", db.Values{"id": child.ID, "parent_rate_plan_id": nil, "nightly_rate": "0.00"})
}

func TestDerivedRateQuoteOnStaffBooking(t *testing.T) {
	for _, scenario := range []struct{ name, kind, change, total string }{
		{"ten percent off", "percent", "-10", "180.00"},
		{"fifty more", "amount", "50", "250.00"},
		{"twenty off", "amount", "-20", "180.00"},
		{"floors at zero", "amount", "-500", "0.00"},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			client := tests.New(t)
			f := fixtures.CreateStayFixture(client)
			client = client.ActingAs(&f.User)
			base := "/p/" + f.Prop.Code + "/rates"
			setDerivedTestPrice(t, client, base, f, f.Plan.ID, "200.00")
			child := createTestFollower(t, client, f, base, scenario.kind, scenario.change)
			bookDerivedTestStay(client, f, child.ID, 1, 0)
			client.AssertDatabaseHas("stay_nights", db.Values{"rate_plan_id": child.ID, "amount": scenario.total})
		})
	}
}

func TestDerivedPlanPricesParentChangesAndOwnDiscounts(t *testing.T) {
	client := tests.New(t)
	f := fixtures.CreateStayFixture(client)
	client = client.ActingAs(&f.User)
	base := "/p/" + f.Prop.Code + "/rates"
	setDerivedTestPrice(t, client, base, f, f.Plan.ID, "200.00")
	child := createTestFollower(t, client, f, base, "percent", "-10")
	preview := fmt.Sprintf("%s/plans/%d/derivation-previews", base, child.ID)
	form := map[string]any{"parent_rate_plan_id": f.Plan.ID, "derivation": "percent", "derivation_value": "-10"}
	client.PostJSON(preview, form).AssertOK().AssertJSONPath("0.derived", "180.00")
	setDerivedTestPrice(t, client, base, f, f.Plan.ID, "220.00")
	client.PostJSON(preview, form).AssertOK().AssertJSONPath("0.derived", "198.00")
	setDerivedTestPrice(t, client, base, f, f.Plan.ID, "200.00")
	client.PutJSON(fmt.Sprintf("%s/plans/%d/derivation", base, child.ID), map[string]any{
		"parent_rate_plan_id": f.Plan.ID, "derivation": "amount", "derivation_value": "-50",
	}).AssertRedirectContains("/derivation")
	for id, percent := range map[int64]string{f.Plan.ID: "50", child.ID: "10"} {
		client.PutJSON(fmt.Sprintf("%s/plans/%d/discounts", base, id), map[string]any{"discounts": []map[string]any{{
			"min_nights": 2, "discount_type": "percent", "value": percent, "from_night": 1,
		}}}).AssertRedirect(base + "/plans")
	}
	bookDerivedTestStay(client, f, child.ID, 2, 0)
	total, err := db.SelectOne[numeric.Decimal](client.Context(), `select sum(amount) from stay_nights where rate_plan_id = ?`, child.ID)
	if err != nil || !total.Equal(numeric.MustParse("270.00")) {
		t.Fatalf("derived total = %s, want 270.00 (error %v)", total, err)
	}
}

func setDerivedTestPrice(t *testing.T, client *laraveltest.Client, base string, f fixtures.StayFixture, planID int64, amount string) {
	t.Helper()
	client.PutJSON(base+"/calendar", map[string]any{"rate_plan_id": planID, "unit_type_id": f.UnitType.ID,
		"from": f.Prop.BusinessDate.String(), "to": f.Prop.BusinessDate.AddDays(1).String(), "amount": amount}).AssertRedirect(base + "/calendar")
}

func createTestFollower(t *testing.T, client *laraveltest.Client, f fixtures.StayFixture, base, kind, amount string) models.RatePlan {
	t.Helper()
	client.PostJSON(fmt.Sprintf("%s/plans/%d/followers", base, f.Plan.ID), map[string]any{
		"name": "Breakfast", "unit_type_ids": []int64{f.UnitType.ID}, "derivation": kind, "derivation_value": amount,
	}).AssertRedirect(base + "/plans")
	plan, err := model.Query[models.RatePlan]().WhereEq("property_id", f.Prop.ID).WhereEq("parent_rate_plan_id", f.Plan.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	return plan
}

func bookDerivedTestStay(client *laraveltest.Client, f fixtures.StayFixture, planID int64, nights, children int) {
	client.PostJSON("/p/"+f.Prop.Code+"/stays", map[string]any{"unit_type_id": f.UnitType.ID, "rate_plan_id": planID,
		"arrival_date": f.Prop.BusinessDate.String(), "departure_date": f.Prop.BusinessDate.AddDays(nights).String(),
		"adults": 2, "children": children, "guest_name": "Ali Hassan"}).AssertRedirectContains("/folio")
}
