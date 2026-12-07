package ledger_test

import (
	"fmt"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
	"app/tests/fixtures"
)

func TestStaySalesPersonAssignment(t *testing.T) {
	client := tests.New(t)
	f := fixtures.CreateStayFixture(client)
	other := client.Create(factories.Property)
	groupStaff := fixtures.CreateStaffWithRole(t, client, other, models.RoleOperations)
	foreign := fixtures.CreateStaffWithRole(t, client, other, models.RoleOperations)
	finance := fixtures.CreateStaffWithRole(t, client, f.Prop, models.RoleFinance)
	role, err := model.Query[models.Role]().WhereEq("property_id", f.Prop.ID).WhereEq("default_role", models.RoleOperations).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if err := model.Create(client.Context(), &models.PropertyMembership{PropertyID: f.Prop.ID, UserID: groupStaff.ID, RoleID: role.ID}); err != nil {
		t.Fatal(err)
	}
	staff := client.ActingAs(&f.User)
	base := "/p/" + f.Prop.Code
	form := map[string]any{"unit_type_id": f.UnitType.ID, "rate_plan_id": f.Plan.ID,
		"arrival_date": f.Prop.BusinessDate.String(), "departure_date": f.Prop.BusinessDate.AddDays(1).String(),
		"sales_person_id": foreign.ID, "adults": 2, "guest_name": "Ali Hassan"}
	staff.PostJSON(base+"/stays", form).AssertInvalid("sales_person_id")
	form["sales_person_id"] = groupStaff.ID
	staff.PostJSON(base+"/stays", form).AssertRedirectContains("/folio")
	stay, err := model.Query[models.Stay]().WhereEq("property_id", f.Prop.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseHas("stays", db.Values{"id": stay.ID, "sales_person_id": groupStaff.ID})
	if _, err := model.Query[models.Stay]().WhereEq("property_id", f.Prop.ID).WhereEq("id", stay.ID).Update(client.Context(), db.Values{"status": models.StayCancelled}); err != nil {
		t.Fatal(err)
	}
	checkClosedStaySalesPerson(t, f, stay.ID, groupStaff, finance, client)
}

func checkClosedStaySalesPerson(t *testing.T, f fixtures.StayFixture, stayID int64, groupStaff, finance models.User, client *laraveltest.Client) {
	t.Helper()
	stay := fmt.Sprintf("/p/%s/stays/%d", f.Prop.Code, stayID)
	edit := stay + "/sales-person"
	clear := map[string]any{"sales_person_id": nil}
	client.ActingAs(&finance).PutJSON(edit, clear).AssertForbidden()
	staff := client.ActingAs(&f.User)
	staff.PutJSON(edit, clear).AssertRedirect(stay)
	staff.PutJSON(edit, map[string]any{"sales_person_id": groupStaff.ID}).AssertRedirect(stay)
	if _, err := db.Exec(client.Context(), `update property_memberships set deactivated_at = now() where property_id = ? and user_id = ?`, f.Prop.ID, groupStaff.ID); err != nil {
		t.Fatal(err)
	}
	staff.Get(stay).AssertInertia("Stays/Show").AssertProp("summary.sales_person.name", groupStaff.Name)
	staff.PutJSON(edit, map[string]any{"sales_person_id": groupStaff.ID}).AssertRedirect(stay)
	staff.PutJSON(edit, clear).AssertRedirect(stay)
	staff.PutJSON(edit, map[string]any{"sales_person_id": groupStaff.ID}).AssertInvalid("sales_person_id")
	client.AssertDatabaseHas("stays", db.Values{"id": stayID, "sales_person_id": nil, "status": models.StayCancelled})
}
