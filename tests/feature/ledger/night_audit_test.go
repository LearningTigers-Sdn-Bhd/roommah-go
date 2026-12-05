package ledger_test

import (
	"errors"
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions/access"
	"app/actions/inventory"
	"app/actions/ledger"
	"app/database/factories"
	"app/models"
	"app/tests"
	"app/tests/fixtures"
)

func TestNightAuditPostsCheckedInStaysMarksDirtyAndAdvancesBusinessDate(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	prop, owner, stay1 := seedStayForFolioTests(t, client)
	_, _ = db.Exec(ctx, "update taxes set enabled = false where property_id = ?", prop.ID)

	// Add a second unit + stay that stays confirmed (not checked in) so we prove only checked-in stays post automatically.
	ut, _ := model.Query[models.UnitType]().WhereEq("property_id", prop.ID).First(ctx)
	plan, _ := model.Query[models.RatePlan]().WhereEq("property_id", prop.ID).First(ctx)
	unit2, _ := inventory.CreateUnit(ctx, &prop, &owner, inventory.UnitInput{UnitTypeID: ut.ID, Name: "102"})
	stay2, err := ledger.CreateStay(ctx, &prop, &owner, ledger.CreateStayInput{
		UnitTypeID: ut.ID, UnitID: new(unit2.ID), RatePlanID: plan.ID,
		ArrivalDate: prop.BusinessDate, DepartureDate: prop.BusinessDate.AddDays(2),
		Adults: 2, GuestName: "Confirmed Guest",
	})
	if err != nil {
		t.Fatalf("create stay2: %v", err)
	}

	// Check in stay1; mark unit clean beforehand so we prove audit flips it to dirty.
	if _, err := ledger.TransitionStayStatus(ctx, &prop, &owner, stay1.ID, models.StayCheckedIn); err != nil {
		t.Fatalf("check in stay1: %v", err)
	}
	_, _ = db.Exec(ctx, "update units set housekeeping_status = 'clean' where id = ?", *stay1.UnitID)

	oldDate := prop.BusinessDate
	client.ActingAs(&owner).Post("/p/"+prop.Code+"/night-audit", nil).AssertRedirect("/p/" + prop.Code + "/night-audit")

	// stay1 has 1 posted nightly charge of 200.00; stay2 (confirmed) has no folio yet.
	folio1, err := model.Query[models.Folio]().WhereEq("stay_id", stay1.ID).First(ctx)
	if err != nil {
		t.Fatalf("expected folio for stay1: %v", err)
	}
	assertBalance(t, ctx, folio1.ID, "200.00")
	stay2FolioCount, _ := model.Query[models.Folio]().WhereEq("stay_id", stay2.ID).Count(ctx)
	if stay2FolioCount != 0 {
		t.Fatalf("confirmed stay should not have been posted automatically, got %d folios", stay2FolioCount)
	}

	// Unit 1 is now dirty.
	u1, _ := model.Find[models.Unit](ctx, *stay1.UnitID)
	if u1.HousekeepingStatus != models.HousekeepingDirty {
		t.Fatalf("expected unit 1 to be dirty after audit, got %s", u1.HousekeepingStatus)
	}

	// Old business date is closed; new business date is open and properties.business_date advanced.
	client.AssertDatabaseHas("business_dates", db.Values{"property_id": prop.ID, "date": oldDate.String(), "status": "closed"})
	client.AssertDatabaseHas("business_dates", db.Values{"property_id": prop.ID, "date": oldDate.AddDays(1).String(), "status": "open"})
	updatedProp, _ := model.Find[models.Property](ctx, prop.ID)
	if updatedProp.BusinessDate != oldDate.AddDays(1) {
		t.Fatalf("expected property business date %s, got %s", oldDate.AddDays(1), updatedProp.BusinessDate)
	}

	// Posting to the closed business date is refused.
	staleProp := prop
	staleProp.BusinessDate = oldDate
	_, err = ledger.PostManualCharge(ctx, &staleProp, &owner, stay1.ID, ledger.ManualChargeInput{
		Description: "Late charge on closed day", Quantity: 1, UnitAmount: numeric.MustParse("10.00"), IdempotencyKey: "closed-1",
	})
	if !errors.Is(err, ledger.ErrBusinessDateClosed) {
		t.Fatalf("expected ErrBusinessDateClosed, got %v", err)
	}
}

func TestNightAuditIsolatesPerStayExceptionsAndEnforcesForceRules(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	prop, owner, stay1 := seedStayForFolioTests(t, client)
	_, _ = db.Exec(ctx, "update taxes set enabled = false where property_id = ?", prop.ID)

	ut, _ := model.Query[models.UnitType]().WhereEq("property_id", prop.ID).First(ctx)
	plan, _ := model.Query[models.RatePlan]().WhereEq("property_id", prop.ID).First(ctx)
	unit2, _ := inventory.CreateUnit(ctx, &prop, &owner, inventory.UnitInput{UnitTypeID: ut.ID, Name: "102"})
	stay2, _ := ledger.CreateStay(ctx, &prop, &owner, ledger.CreateStayInput{
		UnitTypeID: ut.ID, UnitID: new(unit2.ID), RatePlanID: plan.ID,
		ArrivalDate: prop.BusinessDate, DepartureDate: prop.BusinessDate.AddDays(2),
		Adults: 2, GuestName: "Healthy Stay",
	})

	_, _ = ledger.TransitionStayStatus(ctx, &prop, &owner, stay1.ID, models.StayCheckedIn)
	_, _ = ledger.TransitionStayStatus(ctx, &prop, &owner, stay2.ID, models.StayCheckedIn)

	// Force a failure on stay1 by closing its folio at 0.00 before night audit.
	if _, err := ledger.FindOrCreateFolio(ctx, &prop, &stay1); err != nil {
		t.Fatalf("create folio1: %v", err)
	}
	if _, err := ledger.CloseFolio(ctx, &prop, &owner, stay1.ID); err != nil {
		t.Fatalf("close folio1: %v", err)
	}

	// Forced audit without reason is refused.
	client.ActingAs(&owner).From("/p/"+prop.Code+"/night-audit").Post("/p/"+prop.Code+"/night-audit", url.Values{
		"forced": {"true"}, "force_reason": {""},
	}).AssertInvalid("force_reason")

	// Forced audit with reason runs: stay1 becomes an exception, stay2 still posts cleanly!
	client.ActingAs(&owner).Post("/p/"+prop.Code+"/night-audit", url.Values{
		"forced": {"true"}, "force_reason": {"Override closed folio exception"},
	}).AssertRedirect("/p/" + prop.Code + "/night-audit")

	client.AssertDatabaseHas("night_audit_exceptions", db.Values{
		"property_id": prop.ID, "stay_id": stay1.ID, "type": "room_charge",
	})
	folio2, err := model.Query[models.Folio]().WhereEq("stay_id", stay2.ID).First(ctx)
	if err != nil {
		t.Fatalf("stay2 should have posted despite stay1 exception: %v", err)
	}
	assertBalance(t, ctx, folio2.ID, "200.00")

	// Scheduled audit skips the property while stay1's closed folio blocks the next date, then runs once reopened.
	if ranBlocked, err := ledger.RunScheduledNightAudits(ctx); err != nil || ranBlocked != 0 {
		t.Fatalf("expected scheduled audit to skip blocked property, got ran=%d err=%v", ranBlocked, err)
	}
	reloadedProp, _ := model.Find[models.Property](ctx, prop.ID)
	if _, err := ledger.ReopenFolio(ctx, &reloadedProp, &owner, stay1.ID); err != nil {
		t.Fatalf("reopen stay1 folio: %v", err)
	}
	ran, err := ledger.RunScheduledNightAudits(ctx)
	if err != nil || ran < 1 {
		t.Fatalf("expected scheduled night audit to run >= 1 property, got ran=%d err=%v", ran, err)
	}
}

func TestNightAuditRoutesEnforcePermissionsAndPropertyIsolation(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	propA := client.Create(factories.Property)
	propB := client.Create(factories.Property)
	_ = ledger.SeedPropertyDefaults(ctx, &propA)
	_ = ledger.SeedPropertyDefaults(ctx, &propB)

	cleaner := fixtures.CreateStaffWithRole(t, client, propA, models.RoleCleaning)
	client.ActingAs(&cleaner).Get("/p/" + propA.Code + "/night-audit").AssertStatus(403)
	client.ActingAs(&cleaner).Post("/p/"+propA.Code+"/night-audit", nil).AssertStatus(403)

	// Custom role with night-audit.run but NOT night-audit.force gets 403 on forced=true.
	ownerA := fixtures.CreateStaffWithRole(t, client, propA, models.RoleOwner)
	auditorRole, err := access.CreateCustomRole(ctx, &propA, &ownerA, true, "Night Runner", []models.Permission{models.PermNightAuditRun})
	if err != nil {
		t.Fatalf("create auditor role: %v", err)
	}
	auditor := client.Create(factories.User)
	tests.TrustBrowser(t, client, auditor)
	fixtures.AttachMembership(t, client, propA, auditor, auditorRole)
	client.ActingAs(&auditor).Get("/p/" + propA.Code + "/night-audit").AssertOK()
	client.ActingAs(&auditor).Post("/p/"+propA.Code+"/night-audit", url.Values{
		"forced": {"true"}, "force_reason": {"Trying force"},
	}).AssertStatus(403)

	// Cross-property user gets 404.
	ownerB := fixtures.CreateStaffWithRole(t, client, propB, models.RoleOwner)
	client.ActingAs(&ownerB).Get("/p/" + propA.Code + "/night-audit").AssertStatus(404)
	client.ActingAs(&ownerB).Post("/p/"+propA.Code+"/night-audit", nil).AssertStatus(404)
}
