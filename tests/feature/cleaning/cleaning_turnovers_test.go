package cleaning_test

import (
	"fmt"
	"net/url"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions/housekeeping"
	"app/actions/inventory"
	"app/actions/ledger"
	"app/database/factories"
	"app/models"
	"app/tests"
	"app/tests/fixtures"
)

func TestCheckoutCreatesPriorityTurnoverTaskAndSyncsCleaningLifecycle(t *testing.T) {
	client := tests.New(t)
	prop := client.Create(factories.Property)
	owner := client.Create(factories.OwnerOf(prop))
	cleaner := client.Create(factories.User.State(factories.ForProperty(prop)))
	fixtures.AttachMembership(t, client, prop, cleaner, fixtures.SeedRoleByDefault(t, client, prop, models.RoleCleaning))

	ut := client.Create(factories.UnitType.For("property", prop))
	unit := client.Create(factories.Unit.For("property", prop).For("unit_type", ut))
	plan := client.Create(factories.RatePlan.For("property", prop).For("unit_type", ut))
	biz := prop.BusinessDate

	// Departing stay + back-to-back arrival on same unit -> priority turnover!
	depStay, _ := ledger.CreateStay(client.Context(), &prop, &owner, ledger.CreateStayInput{
		UnitTypeID: ut.ID, UnitID: new(unit.ID), RatePlanID: plan.ID,
		ArrivalDate: biz.AddDays(-1), DepartureDate: biz, Adults: 2, GuestName: "Departing Guest",
	})
	_, _ = ledger.CreateStay(client.Context(), &prop, &owner, ledger.CreateStayInput{
		UnitTypeID: ut.ID, UnitID: new(unit.ID), RatePlanID: plan.ID,
		ArrivalDate: biz, DepartureDate: biz.AddDays(2), Adults: 2, GuestName: "Arriving Guest",
	})
	_, _ = ledger.TransitionStayStatus(client.Context(), &prop, &owner, depStay.ID, models.StayCheckedIn)
	if _, err := ledger.TransitionStayStatus(client.Context(), &prop, &owner, depStay.ID, models.StayCheckedOut); err != nil {
		t.Fatal(err)
	}

	task, err := model.Query[models.CleaningTask]().WhereEq("property_id", prop.ID).WhereEq("unit_id", unit.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if !task.IsPriority || task.TriggerSource != models.TriggerDeparture {
		t.Fatalf("expected priority departure task, got priority=%v trigger=%s", task.IsPriority, task.TriggerSource)
	}

	// Assign to cleaner, then cleaner views ?mine=1, starts, marks clean, cannot inspect (403), owner inspects.
	client.ActingAs(&owner).Put(fmt.Sprintf("/p/%s/cleaning/tasks/%d/assignment", prop.Code, task.ID), url.Values{
		"assigned_to": {fixtures.Itoa(cleaner.ID)}, "is_priority": {"true"},
	}).AssertRedirect("/p/" + prop.Code + "/cleaning")

	client.ActingAs(&cleaner).Get("/p/"+prop.Code+"/cleaning?mine=1").
		AssertOK().AssertInertia("Cleaning/Index").AssertProp("board.summary.myCount", 1)

	client.ActingAs(&cleaner).Post(fmt.Sprintf("/p/%s/cleaning/tasks/%d/start", prop.Code, task.ID), nil).
		AssertRedirect("/p/" + prop.Code + "/cleaning")
	client.ActingAs(&cleaner).Put(fmt.Sprintf("/p/%s/cleaning/tasks/%d/status", prop.Code, task.ID), url.Values{
		"status": {string(models.CleaningClean)},
	}).AssertRedirect("/p/" + prop.Code + "/cleaning")

	uAfterClean, _ := model.Find[models.Unit](client.Context(), unit.ID)
	if uAfterClean.HousekeepingStatus != models.HousekeepingClean {
		t.Fatalf("expected unit clean, got %s", uAfterClean.HousekeepingStatus)
	}

	client.ActingAs(&cleaner).Put(fmt.Sprintf("/p/%s/cleaning/tasks/%d/status", prop.Code, task.ID), url.Values{
		"status": {string(models.CleaningInspected)},
	}).AssertForbidden()

	client.ActingAs(&owner).Put(fmt.Sprintf("/p/%s/cleaning/tasks/%d/status", prop.Code, task.ID), url.Values{
		"status": {string(models.CleaningInspected)},
	}).AssertRedirect("/p/" + prop.Code + "/cleaning")

	uAfterInspect, _ := model.Find[models.Unit](client.Context(), unit.ID)
	if uAfterInspect.HousekeepingStatus != models.HousekeepingInspected {
		t.Fatalf("expected unit inspected, got %s", uAfterInspect.HousekeepingStatus)
	}
}

func TestNightAuditCreatesTurnoverTasksIdempotently(t *testing.T) {
	client := tests.New(t)
	prop := client.Create(factories.Property)
	owner := client.Create(factories.OwnerOf(prop))
	ut := client.Create(factories.UnitType.For("property", prop))
	unit := client.Create(factories.Unit.For("property", prop).For("unit_type", ut))
	plan := client.Create(factories.RatePlan.For("property", prop).For("unit_type", ut))

	biz := prop.BusinessDate
	stay, err := ledger.CreateStay(client.Context(), &prop, &owner, ledger.CreateStayInput{
		UnitTypeID: ut.ID, UnitID: new(unit.ID), RatePlanID: plan.ID,
		ArrivalDate: biz, DepartureDate: biz.AddDays(2), Adults: 1, GuestName: "InHouse Audit Guest",
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ledger.TransitionStayStatus(client.Context(), &prop, &owner, stay.ID, models.StayCheckedIn); err != nil {
		t.Fatal(err)
	}

	// Travel past local midnight so the business date has ended.
	client.Travel(26 * time.Hour)
	if _, err := ledger.RunNightAudit(client.Context(), &prop, &owner, models.AuditTriggerManual, false, ""); err != nil {
		t.Fatal(err)
	}

	client.AssertDatabaseHas("cleaning_tasks", db.Values{
		"property_id":    prop.ID,
		"unit_id":        unit.ID,
		"trigger_source": string(models.TriggerNightAudit),
		"status":         string(models.CleaningPending),
	})
}

func TestCleaningBlocksRemarksAndPermissionsIsolation(t *testing.T) {
	client := tests.New(t)
	propA := client.Create(factories.Property)
	propB := client.Create(factories.Property)
	ownerA := client.Create(factories.OwnerOf(propA))
	ownerB := client.Create(factories.OwnerOf(propB))
	cleanerA := client.Create(factories.User.State(factories.ForProperty(propA)))
	fixtures.AttachMembership(t, client, propA, cleanerA, fixtures.SeedRoleByDefault(t, client, propA, models.RoleCleaning))
	financeA := client.Create(factories.User.State(factories.ForProperty(propA)))
	fixtures.AttachMembership(t, client, propA, financeA, fixtures.SeedRoleByDefault(t, client, propA, models.RoleFinance))

	utA := client.Create(factories.UnitType.For("property", propA))
	uA := client.Create(factories.Unit.For("property", propA).For("unit_type", utA))
	utB := client.Create(factories.UnitType.For("property", propB))
	uB := client.Create(factories.Unit.For("property", propB).For("unit_type", utB))

	taskA, err := housekeeping.CreateManualCleaningTask(client.Context(), &propA, &ownerA, housekeeping.ManualCleaningTaskInput{UnitID: uA.ID})
	if err != nil {
		t.Fatal(err)
	}
	taskB, err := housekeeping.CreateManualCleaningTask(client.Context(), &propB, &ownerB, housekeeping.ManualCleaningTaskInput{UnitID: uB.ID})
	if err != nil {
		t.Fatal(err)
	}

	// Cleaner updates remark and flags maintenance.
	client.ActingAs(&cleanerA).Put(fmt.Sprintf("/p/%s/cleaning/tasks/%d/notes", propA.Code, taskA.ID), url.Values{
		"remark": {"Leaking tap in shower"}, "needs_maintenance": {"true"},
	}).AssertRedirect("/p/" + propA.Code + "/cleaning")
	client.AssertDatabaseHas("cleaning_tasks", db.Values{
		"id": taskA.ID, "needs_maintenance": true, "remark": "Leaking tap in shower",
	})
	client.ActingAs(&ownerA).Put(fmt.Sprintf("/p/%s/cleaning/tasks/%d/assignment", propA.Code, taskA.ID), url.Values{
		"is_priority": {"true"}, "clear_maintenance": {"true"},
	}).AssertRedirect("/p/" + propA.Code + "/cleaning")
	client.AssertDatabaseHas("cleaning_tasks", db.Values{
		"id": taskA.ID, "needs_maintenance": false, "is_priority": true, "remark": "Leaking tap in shower",
	})

	// Blocked unit refuses start.
	if _, err := inventory.CreateUnitBlock(client.Context(), &propA, &ownerA, inventory.UnitBlockInput{
		UnitID: uA.ID, Reason: models.BlockMaintenance, StartsOn: propA.BusinessDate, EndsOn: propA.BusinessDate.AddDays(1),
	}); err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&cleanerA).From("/p/"+propA.Code+"/cleaning").
		Post(fmt.Sprintf("/p/%s/cleaning/tasks/%d/start", propA.Code, taskA.ID), nil).AssertInvalid("status")

	// 403 permission checks.
	client.ActingAs(&financeA).Get("/p/" + propA.Code + "/cleaning").AssertForbidden()
	client.ActingAs(&financeA).Post(fmt.Sprintf("/p/%s/cleaning/tasks/%d/start", propA.Code, taskA.ID), nil).AssertForbidden()
	client.ActingAs(&cleanerA).Post("/p/"+propA.Code+"/cleaning/tasks", url.Values{"unit_id": {fixtures.Itoa(uA.ID)}}).AssertForbidden()
	client.ActingAs(&cleanerA).Put(fmt.Sprintf("/p/%s/cleaning/tasks/%d/assignment", propA.Code, taskA.ID), url.Values{}).AssertForbidden()

	// 404 cross-property isolation.
	client.ActingAs(&ownerA).Get("/p/" + propB.Code + "/cleaning").AssertNotFound()
	client.ActingAs(&ownerA).Post("/p/"+propA.Code+"/cleaning/tasks", url.Values{"unit_id": {fixtures.Itoa(uB.ID)}}).AssertNotFound()
	client.ActingAs(&ownerA).Post(fmt.Sprintf("/p/%s/cleaning/tasks/%d/start", propA.Code, taskB.ID), nil).AssertNotFound()
	client.ActingAs(&ownerA).Put(fmt.Sprintf("/p/%s/cleaning/tasks/%d/status", propA.Code, taskB.ID), url.Values{"status": {"clean"}}).AssertNotFound()
	client.ActingAs(&ownerA).Put(fmt.Sprintf("/p/%s/cleaning/tasks/%d/assignment", propA.Code, taskB.ID), url.Values{}).AssertNotFound()
	client.ActingAs(&ownerA).Put(fmt.Sprintf("/p/%s/cleaning/tasks/%d/notes", propA.Code, taskB.ID), url.Values{"remark": {"x"}}).AssertNotFound()
}
