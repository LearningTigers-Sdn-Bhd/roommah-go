package cleaning_test

import (
	"testing"

	"go.laravel.com/factory"
	"go.laravel.com/laraveltest"

	"app/actions/housekeeping"
	"app/database/factories"
	"app/models"
	"app/tests"
	"app/tests/fixtures"
)

func TestCleaningExportUsesSavedColumnsAndSelectedPropertyTasks(t *testing.T) {
	client := tests.New(t)
	prop := client.Create(factories.Property)
	other := client.Create(factories.Property)
	owner := fixtures.CreateStaffWithRole(t, client, prop, models.RoleOwner)
	otherOwner := fixtures.CreateStaffWithRole(t, client, other, models.RoleOwner)
	cleaner := fixtures.CreateStaffWithRole(t, client, prop, models.RoleCleaning)
	task := printTask(t, client, prop, owner, "Orchid 101", &cleaner.ID, "=SUM(1,2)")
	printTask(t, client, prop, owner, "Orchid 102", nil, "Second task")
	foreign := printTask(t, client, other, otherOwner, "Foreign unit", nil, "Foreign note")

	base := "/p/" + prop.Code + "/cleaning"
	layout := map[string]any{"columns": []string{"remark", "status", "unit"}, "landscape": false}
	client.ActingAs(&cleaner).PutJSON(base+"/layout", layout).AssertForbidden()
	client.ActingAs(&owner).PutJSON(base+"/layout", map[string]any{"columns": []string{"unit", "unit", "status"}}).AssertInvalid("columns")
	client.ActingAs(&owner).PutJSON(base+"/layout", layout).AssertRedirect(base)
	client.ActingAs(&cleaner).Get(base).AssertInertia("Cleaning/Index").
		AssertProp("canEditLayout", false).AssertProp("layout.columns.0", "remark").AssertProp("layout.landscape", false)
	client.ActingAs(&otherOwner).Get("/p/"+other.Code+"/cleaning").AssertInertia("Cleaning/Index").
		AssertProp("layout.columns.0", "unit")

	client.ActingAs(&cleaner).PostJSON(base+"/exports/csv", map[string]any{"ids": []int64{task.ID, foreign.ID}}).
		AssertOK().AssertHeaderContains("Content-Type", "text/csv").AssertSee("Notes,Status,Unit").
		AssertSee("Orchid 101").AssertSee("'=SUM").AssertDontSee("Orchid 102").AssertDontSee("Foreign")
	client.ActingAs(&cleaner).PostJSON(base+"/exports/csv", map[string]any{"assignee": cleaner.ID}).
		AssertOK().AssertSee("Orchid 101").AssertDontSee("Orchid 102")
	client.ActingAs(&cleaner).PostJSON(base+"/exports/pdf", map[string]any{"ids": []int64{task.ID}}).
		AssertOK().AssertHeader("Content-Type", "application/pdf").AssertSee("%PDF")
}

func printTask(t *testing.T, client *laraveltest.Client, prop models.Property, owner models.User, name string, assigned *int64, remark string) models.CleaningTask {
	t.Helper()
	unitType := client.Create(factories.UnitType.For("property", prop))
	unit := client.Create(factories.Unit.For("property", prop).For("unit_type", unitType).State(func(_ *factory.Faker, u *models.Unit) { u.Name = name }))
	task, err := housekeeping.CreateManualCleaningTask(client.Context(), &prop, &owner,
		housekeeping.ManualCleaningTaskInput{UnitID: unit.ID, AssignedTo: assigned, Remark: &remark})
	if err != nil {
		t.Fatal(err)
	}
	return task
}
