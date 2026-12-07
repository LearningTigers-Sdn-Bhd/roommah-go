package ledger_test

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

func TestGroupBookingRollsBackAllUnits(t *testing.T) {
	client, f, guest, base := groupBookingFixture(t)
	first := groupTestUnit(f, f.UnitA.ID, 1)
	client.PostJSON(base, map[string]any{
		"booker_id": guest.ID, "name": "Family trip", "billing_mode": "each_pays", "units": []any{first, first},
	}).AssertInvalid("units")
	client.AssertDatabaseMissing("stay_groups", db.Values{"property_id": f.Prop.ID})
	client.AssertDatabaseMissing("stays", db.Values{"property_id": f.Prop.ID})
	client.PostJSON(base, map[string]any{
		"booker_id": guest.ID, "billing_mode": "each_pays", "units": []any{first, groupTestUnit(f, f.UnitB.ID, 2)},
	}).AssertRedirectContains(base + "/")
	group := findTestStayGroup(t, client, f.Prop.ID)
	if group.Reference != f.Prop.Code+"-00001" {
		t.Fatalf("unexpected reference after rollback: %q", group.Reference)
	}
	url := fmt.Sprintf("%s/%d", base, group.ID)
	client.Get(url).AssertInertia("Stays/Groups/Show").AssertProp("stays.0.unit_id", f.UnitA.ID).AssertProp("stays.1.unit_id", f.UnitB.ID)
}

func TestGroupBookingSplitsOverrideAcrossNights(t *testing.T) {
	client, f, guest, base := groupBookingFixture(t)
	f.Plan.NightlyRate = numeric.MustParse("100.00")
	if err := model.Save(client.Context(), &f.Plan); err != nil {
		t.Fatal(err)
	}
	unit := groupTestUnit(f, f.UnitA.ID, 3)
	unit["override_total"], unit["override_reason"] = "100.00", "Loyal guest"
	client.PostJSON(base, map[string]any{
		"booker_id": guest.ID, "billing_mode": "master_pays", "units": []any{unit},
	}).AssertRedirectContains(base + "/")
	for i, amount := range []string{"33.33", "33.33", "33.34"} {
		client.AssertDatabaseHas("stay_nights", db.Values{
			"unit_id": f.UnitA.ID, "date": f.Prop.BusinessDate.AddDays(i).String(), "base_amount": "100.00",
			"amount": amount, "override_amount": amount, "override_reason": "Loyal guest",
		})
	}
}

func TestStaffAddsGroupUnit(t *testing.T) {
	client, f, guest, base := groupBookingFixture(t)
	client.PostJSON(base, map[string]any{
		"booker_id": guest.ID, "billing_mode": "each_pays", "units": []any{groupTestUnit(f, f.UnitA.ID, 1)},
	}).AssertRedirectContains(base + "/")
	group := findTestStayGroup(t, client, f.Prop.ID)
	url := fmt.Sprintf("%s/%d", base, group.ID)
	client.PutJSON(url, map[string]any{"name": "Family", "billing_mode": "master_pays_all"}).AssertRedirect(url)
	second := groupTestUnit(f, f.UnitB.ID, 3)
	second["arrival_date"] = f.Prop.BusinessDate.AddDays(1).String()
	client.PostJSON(url+"/stays", second).AssertRedirect(url)
	client.Get(url).AssertInertia("Stays/Groups/Show").AssertProp("group.name", "Family").
		AssertProp("stays.1.arrival_date", second["arrival_date"])
	stays, err := model.Query[models.Stay]().WhereEq("property_id", f.Prop.ID).WhereEq("stay_group_id", group.ID).Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	for _, stay := range stays {
		client.PostJSON(fmt.Sprintf("/p/%s/stays/%d/status", f.Prop.Code, stay.ID), map[string]string{"status": "cancelled"}).AssertRedirectContains("/stays/")
	}
	client.PostJSON(url+"/stays", second).AssertInvalid("units")
}

func groupBookingFixture(t *testing.T) (*laraveltest.Client, fixtures.StayFixture, models.Guest, string) {
	client := tests.New(t)
	f := fixtures.CreateStayFixture(client)
	guest := client.Create(factories.Guest.For("property", f.Prop))
	return client.ActingAs(&f.User), f, guest, "/p/" + f.Prop.Code + "/stay-groups"
}

func groupTestUnit(f fixtures.StayFixture, unitID int64, nights int) map[string]any {
	return map[string]any{
		"unit_type_id": f.UnitType.ID, "rate_plan_id": f.Plan.ID, "unit_id": unitID, "adults": 1,
		"arrival_date": f.Prop.BusinessDate.String(), "departure_date": f.Prop.BusinessDate.AddDays(nights).String(),
	}
}

func findTestStayGroup(t *testing.T, client *laraveltest.Client, propertyID int64) models.StayGroup {
	t.Helper()
	group, err := model.Query[models.StayGroup]().WhereEq("property_id", propertyID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	return group
}
