package cleaning_test

import (
	"fmt"
	"testing"

	"go.laravel.com/db"

	"app/actions/housekeeping"
	"app/database/factories"
	"app/models"
	"app/tests"
	"app/tests/fixtures"
)

func TestCleaningDoNotDisturbUsesTheBusinessDate(t *testing.T) {
	client := tests.New(t)
	prop := client.Create(factories.Property)
	owner := client.Create(factories.OwnerOf(prop))
	unitType := client.Create(factories.UnitType.For("property", prop))
	unit := client.Create(factories.Unit.For("property", prop).For("unit_type", unitType))
	board := "/p/" + prop.Code + "/cleaning"
	flag := fmt.Sprintf("%s/units/%d/do-not-disturb", board, unit.ID)

	client.ActingAs(&owner).Post(flag, nil).AssertRedirect(board)
	client.AssertDatabaseHas("units", db.Values{"id": unit.ID, "do_not_disturb_on": prop.BusinessDate})
	client.ActingAs(&owner).Get(board).AssertInertia("Cleaning/Index").AssertProp("board.units.0.doNotDisturb", true)

	if _, err := housekeeping.CreateManualCleaningTask(client.Context(), &prop, &owner, housekeeping.ManualCleaningTaskInput{UnitID: unit.ID}); err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&owner).Get(board).AssertInertia("Cleaning/Index").AssertProp("board.tasks.0.doNotDisturb", true)
	client.ActingAs(&owner).Post(flag, nil).AssertRedirect(board)
	logs, err := db.Select[models.ActivityLog](client.Context(), `
		select * from activity_logs where property_id = ? and subject_id = ? and event = 'unit.do_not_disturb_changed'
	`, prop.ID, unit.ID)
	if err != nil || len(logs) != 1 || logs[0].CauserID == nil || *logs[0].CauserID != owner.ID {
		t.Fatalf("expected one attributed flag change, got %v (error: %v)", logs, err)
	}

	tomorrow := prop.BusinessDate.AddDays(1)
	if _, err := db.Exec(client.Context(), "update properties set business_date = ? where id = ?", tomorrow, prop.ID); err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&owner).Get(board).AssertInertia("Cleaning/Index").
		AssertProp("board.units.0.doNotDisturb", false).AssertProp("board.tasks.0.doNotDisturb", false)
	client.ActingAs(&owner).Post(flag, nil).AssertRedirect(board)
	client.AssertDatabaseHas("units", db.Values{"id": unit.ID, "do_not_disturb_on": tomorrow})
	client.ActingAs(&owner).Delete(flag).AssertRedirect(board)
	client.AssertDatabaseHas("units", db.Values{"id": unit.ID, "do_not_disturb_on": nil})
}

func TestCleaningDoNotDisturbScopesTheUnit(t *testing.T) {
	client := tests.New(t)
	prop := client.Create(factories.Property)
	other := client.Create(factories.Property)
	owner := client.Create(factories.OwnerOf(prop))
	finance := client.Create(factories.User.State(factories.ForProperty(prop)))
	fixtures.AttachMembership(t, client, prop, finance, fixtures.SeedRoleByDefault(t, client, prop, models.RoleFinance))
	unitType := client.Create(factories.UnitType.For("property", other))
	unit := client.Create(factories.Unit.For("property", other).For("unit_type", unitType))
	flag := fmt.Sprintf("/p/%s/cleaning/units/%d/do-not-disturb", prop.Code, unit.ID)

	client.Post(flag, nil).AssertRedirect("/login")
	client.ActingAs(&finance).Post(flag, nil).AssertForbidden()
	client.ActingAs(&owner).Post(flag, nil).AssertNotFound()
	client.ActingAs(&owner).Delete(flag).AssertNotFound()
	client.AssertDatabaseHas("units", db.Values{"id": unit.ID, "do_not_disturb_on": nil})
}
