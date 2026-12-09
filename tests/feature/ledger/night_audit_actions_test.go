package ledger_test

import (
	"fmt"
	"testing"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/actions/ledger"
	"app/database/factories"
	"app/models"
	"app/tests"
	"app/tests/fixtures"
)

func TestReadinessRepairsNoShowAndExtendsDueDeparture(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	prop, owner, stay := seedStayForFolioTests(t, client)
	endpoint := fmt.Sprintf("/p/%s/night-audit/stays/%d/fixes", prop.Code, stay.ID)

	client.ActingAs(&owner).PostJSON(endpoint, map[string]any{"fix": "extend"}).AssertStatus(422)
	client.ActingAs(&owner).PostJSON(endpoint, map[string]any{"fix": "no-show", "fee": "0.00"}).AssertOK()
	client.AssertDatabaseHas("stays", db.Values{"id": stay.ID, "status": models.StayNoShow})

	prop, owner, stay = seedStayForFolioTests(t, client)
	if _, err := ledger.TransitionStayStatus(ctx, &prop, &owner, stay.ID, models.StayCheckedIn); err != nil {
		t.Fatal(err)
	}
	prop.BusinessDate = prop.BusinessDate.AddDays(1)
	if _, err := db.Exec(ctx, "update properties set business_date = ? where id = ?", prop.BusinessDate, prop.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(ctx, "update stays set departure_date = ? where id = ?", prop.BusinessDate, stay.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(ctx, "delete from stay_nights where stay_id = ? and date >= ?", stay.ID, prop.BusinessDate); err != nil {
		t.Fatal(err)
	}
	endpoint = fmt.Sprintf("/p/%s/night-audit/stays/%d/fixes", prop.Code, stay.ID)
	client.ActingAs(&owner).PostJSON(endpoint, map[string]any{"fix": "extend"}).AssertOK()
	client.ActingAs(&owner).PostJSON(endpoint, map[string]any{"fix": "extend"}).AssertStatus(422)
	client.AssertDatabaseHas("stays", db.Values{"id": stay.ID, "departure_date": prop.BusinessDate.AddDays(1).String()})
	client.AssertDatabaseHas("stay_nights", db.Values{"stay_id": stay.ID, "date": prop.BusinessDate.String(), "amount": "200.00"})
}

func TestReadinessAssignsMissingUnit(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	prop, owner, stay := seedStayForFolioTests(t, client)
	if _, err := ledger.TransitionStayStatus(ctx, &prop, &owner, stay.ID, models.StayCheckedIn); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(ctx, "update stays set unit_id = null where id = ?", stay.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(ctx, "update stay_nights set unit_id = null where stay_id = ?", stay.ID); err != nil {
		t.Fatal(err)
	}
	firstNight := prop.BusinessDate
	prop.BusinessDate = firstNight.AddDays(1)
	if _, err := db.Exec(ctx, "update properties set business_date = ? where id = ?", prop.BusinessDate, prop.ID); err != nil {
		t.Fatal(err)
	}
	base := "/p/" + prop.Code + "/night-audit"
	client.ActingAs(&owner).Get(base).AssertInertia("NightAudit/Index").AssertProp("readiness.blockers.0.fixKind", "assign")
	client.ActingAs(&owner).PostJSON(fmt.Sprintf("%s/stays/%d/fixes", base, stay.ID), map[string]any{"fix": "assign"}).AssertOK()
	client.AssertDatabaseHas("stays", db.Values{"id": stay.ID, "unit_id": *stay.UnitID})
	client.AssertDatabaseHas("stay_nights", db.Values{"stay_id": stay.ID, "date": firstNight.String(), "unit_id": nil})
}

func TestReadinessRetriesAndDismissesCarriedExceptions(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	prop, owner, stay := seedStayForFolioTests(t, client)
	if _, err := ledger.TransitionStayStatus(ctx, &prop, &owner, stay.ID, models.StayCheckedIn); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(ctx, "update taxes set enabled = false where property_id = ?", prop.ID); err != nil {
		t.Fatal(err)
	}
	night := prop.BusinessDate
	prop.BusinessDate = night.AddDays(1)
	if _, err := db.Exec(ctx, "update properties set business_date = ? where id = ?", prop.BusinessDate, prop.ID); err != nil {
		t.Fatal(err)
	}
	audit := carriedAudit(t, client, prop, night)
	ex := models.NightAuditException{PropertyID: prop.ID, NightAuditID: audit.ID, Step: "post_nightly_charges", StayID: &stay.ID, Type: "room_charge", Message: "Missed charge"}
	if err := model.Create(ctx, &ex); err != nil {
		t.Fatal(err)
	}
	dismiss := ex
	dismiss.ID, dismiss.Type = 0, "facility"
	if err := model.Create(ctx, &dismiss); err != nil {
		t.Fatal(err)
	}
	base := fmt.Sprintf("/p/%s/night-audit/exceptions", prop.Code)
	retryURL, dismissURL := fmt.Sprintf("%s/%d/retry", base, ex.ID), fmt.Sprintf("%s/%d/dismiss", base, dismiss.ID)
	cleaner := fixtures.CreateStaffWithRole(t, client, prop, models.RoleCleaning)
	client.ActingAs(&cleaner).PostJSON(retryURL, nil).AssertStatus(403)
	client.ActingAs(&owner).PostJSON(dismissURL, map[string]string{"reason": "   "}).AssertStatus(422)
	other := client.Create(factories.Property)
	otherOwner := fixtures.CreateStaffWithRole(t, client, other, models.RoleOwner)
	client.ActingAs(&otherOwner).PostJSON(fmt.Sprintf("/p/%s/night-audit/exceptions/%d/retry", other.Code, ex.ID), nil).AssertStatus(404)

	if _, err := ledger.FindOrCreateFolio(ctx, &prop, &stay); err != nil {
		t.Fatal(err)
	}
	if _, err := ledger.CloseFolio(ctx, &prop, &owner, stay.ID); err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&owner).PostJSON(retryURL, nil).AssertStatus(422)
	client.AssertDatabaseHas("night_audit_exceptions", db.Values{"id": ex.ID, "resolved_at": nil})
	client.AssertDatabaseCount("folio_lines", 0)
	if _, err := ledger.ReopenFolio(ctx, &prop, &owner, stay.ID); err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&owner).PostJSON(retryURL, nil).AssertOK()
	client.ActingAs(&owner).PostJSON(retryURL, nil).AssertStatus(422)
	client.ActingAs(&owner).PostJSON(dismissURL, map[string]string{"reason": "Handled on the event folio."}).AssertOK()
	client.AssertDatabaseCount("folio_lines", 1)
	client.AssertDatabaseHas("folio_lines", db.Values{"service_date": night.String(), "posting_date": prop.BusinessDate.String(), "amount": "200.00"})
	client.AssertDatabaseHas("night_audit_exceptions", db.Values{"id": ex.ID, "resolved_by": owner.ID})
	client.AssertDatabaseHas("night_audit_exceptions", db.Values{"id": dismiss.ID, "resolved_by": owner.ID})
	client.AssertDatabaseHas("activity_logs", db.Values{"subject_id": stay.ID, "event": "night_audit.exception_dismissed"})
	client.ActingAs(&owner).Get("/p/"+prop.Code+"/night-audit").AssertInertia("NightAudit/Index").
		AssertProp("readiness.warningCount", 0)
}

func carriedAudit(t *testing.T, client *laraveltest.Client, prop models.Property, night date.Date) models.NightAudit {
	t.Helper()
	ctx := client.Context()
	bd := models.BusinessDate{PropertyID: prop.ID, Date: night, Status: models.BusinessDateClosed}
	if err := model.Create(ctx, &bd); err != nil {
		t.Fatal(err)
	}
	audit := models.NightAudit{PropertyID: prop.ID, BusinessDateID: bd.ID, Trigger: models.AuditTriggerManual, Status: models.AuditStatusCompleted}
	if err := model.Create(ctx, &audit); err != nil {
		t.Fatal(err)
	}
	return audit
}
