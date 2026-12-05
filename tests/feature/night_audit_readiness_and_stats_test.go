package feature_test

import (
	"errors"
	"testing"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/queuetest"

	"app/actions"
	"app/actions/inventory"
	"app/jobs"
	"app/models"
	"app/tests"
)

func TestNightAuditReadinessBlockersAndAuditingPostingRefusals(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	prop, owner, stay := seedStayForFolioTests(t, client)
	_, _ = db.Exec(ctx, "update taxes set enabled = false where property_id = ?", prop.ID)

	if _, err := actions.TransitionStayStatus(ctx, &prop, &owner, stay.ID, models.StayCheckedIn); err != nil {
		t.Fatal(err)
	}
	if _, err := actions.FindOrCreateFolio(ctx, &prop, &stay); err != nil {
		t.Fatal(err)
	}
	if _, err := actions.CloseFolio(ctx, &prop, &owner, stay.ID); err != nil {
		t.Fatal(err)
	}

	// Open blocker refuses a normal run.
	readiness, err := actions.BuildAuditReadiness(ctx, &prop)
	if err != nil || readiness.BlockerCount != 1 {
		t.Fatalf("expected 1 readiness blocker, got count=%d err=%v", readiness.BlockerCount, err)
	}
	client.ActingAs(&owner).From("/p/"+prop.Code+"/night-audit").
		Post("/p/"+prop.Code+"/night-audit", nil).
		AssertInvalid("night_audit")

	// While business date is Auditing, charges, payments, refunds and voids are all refused.
	bd := models.BusinessDate{PropertyID: prop.ID, Date: prop.BusinessDate, Status: models.BusinessDateAuditing, OpenedAt: date.Now(ctx)}
	if err := model.Create(ctx, &bd); err != nil {
		t.Fatal(err)
	}
	if _, err := actions.PostManualCharge(ctx, &prop, &owner, stay.ID, actions.ManualChargeInput{
		Description: "Blocked", Quantity: 1, UnitAmount: numeric.MustParse("10.00"), IdempotencyKey: "audit-block-1",
	}); !errors.Is(err, actions.ErrBusinessDateAuditing) {
		t.Fatalf("expected ErrBusinessDateAuditing on manual charge, got %v", err)
	}
	if _, err := actions.RecordCashPayment(ctx, &prop, &owner, stay.ID, actions.RecordPaymentInput{
		Purpose: models.PurposeAdvance, Amount: numeric.MustParse("10.00"), IdempotencyKey: "audit-pay-1",
	}); !errors.Is(err, actions.ErrBusinessDateAuditing) {
		t.Fatalf("expected ErrBusinessDateAuditing on payment, got %v", err)
	}
	if _, err := actions.VoidFolio(ctx, &prop, &owner, stay.ID, "Blocked during audit"); !errors.Is(err, actions.ErrBusinessDateAuditing) {
		t.Fatalf("expected ErrBusinessDateAuditing on void folio, got %v", err)
	}
	if _, err := actions.PostNightCharge(ctx, &prop, &owner, stay.ID, nil); !errors.Is(err, actions.ErrBusinessDateAuditing) {
		t.Fatalf("expected ErrBusinessDateAuditing on user night charge, got %v", err)
	}
}

func TestNightAuditMissedArrivalsOverdueDeparturesAndStatisticsSnapshot(t *testing.T) {
	client := tests.New(t)
	queued := queuetest.New(client)
	ctx := client.Context()
	prop, owner, stay1 := seedStayForFolioTests(t, client)
	_, _ = db.Exec(ctx, "update taxes set enabled = false where property_id = ?", prop.ID)
	_, _ = db.Exec(ctx, `
		update property_settings
		set missed_arrival_policy = 'mark_no_show', overdue_departure_policy = 'extend_one_night'
		where property_id = ?
	`, prop.ID)

	ut, _ := model.Query[models.UnitType]().WhereEq("property_id", prop.ID).First(ctx)
	plan, _ := model.Query[models.RatePlan]().WhereEq("property_id", prop.ID).First(ctx)
	unit2, _ := inventory.CreateUnit(ctx, &prop, &owner, inventory.UnitInput{UnitTypeID: ut.ID, Name: "102"})

	// stay1: confirmed missed arrival on businessDate -> marked no_show.
	// stay2: checked in with departure == businessDate -> extended 1 night and charged RM 200.00.
	stay2, err := actions.CreateStay(ctx, &prop, &owner, actions.CreateStayInput{
		UnitTypeID: ut.ID, UnitID: new(unit2.ID), RatePlanID: plan.ID,
		ArrivalDate: prop.BusinessDate.AddDays(-1), DepartureDate: prop.BusinessDate,
		Adults: 2, GuestName: "Overdue Guest",
	})
	if err != nil {
		t.Fatalf("create stay2: %v", err)
	}
	if _, err := actions.TransitionStayStatus(ctx, &prop, &owner, stay2.ID, models.StayCheckedIn); err != nil {
		t.Fatal(err)
	}

	auditDate := prop.BusinessDate
	syncsBefore := len(queued.Pushed[jobs.SyncStayPasscodes]())
	res, err := actions.RunNightAudit(ctx, &prop, &owner, models.AuditTriggerManual, false, "")
	if err != nil {
		t.Fatalf("run night audit: %v", err)
	}
	if res.PostedCount != 1 {
		t.Fatalf("expected 1 extended stay night posted, got %d", res.PostedCount)
	}

	// stay1 was marked no_show; stay2 departed date moved forward by 1 day and charged RM 200.00.
	s1, _ := model.Find[models.Stay](ctx, stay1.ID)
	if s1.Status != models.StayNoShow {
		t.Fatalf("expected stay1 marked no_show, got %s", s1.Status)
	}
	s2, _ := model.Find[models.Stay](ctx, stay2.ID)
	if s2.DepartureDate != auditDate.AddDays(1) {
		t.Fatalf("expected stay2 extended to %s, got %s", auditDate.AddDays(1), s2.DepartureDate)
	}
	// Door codes follow: the no-show loses its code, the extended stay's code covers the extra night.
	synced := map[int64]bool{}
	for _, j := range queued.Pushed[jobs.SyncStayPasscodes]()[syncsBefore:] {
		synced[j.Job.StayID] = true
	}
	if !synced[stay1.ID] || !synced[stay2.ID] {
		t.Fatalf("expected the audit to queue door code syncs for both stays, got %v", synced)
	}

	assertDailyStatisticsSnapshot(t, client, prop, owner, auditDate)
}

func assertDailyStatisticsSnapshot(t *testing.T, client *laraveltest.Client, prop models.Property, owner models.User, auditDate date.Date) {
	t.Helper()
	ctx := client.Context()
	stat, err := model.Query[models.DailyStatistic]().WhereEq("property_id", prop.ID).WhereEq("business_date", auditDate).First(ctx)
	if err != nil {
		t.Fatalf("load daily_statistics: %v", err)
	}
	if stat.UnitsAvailable != 2 || stat.UnitsSold != 1 || stat.NoShows != 1 || stat.InHouseGuests != 2 {
		t.Fatalf("unexpected counts in daily_statistics: %+v", stat)
	}
	if stat.Occupancy.Round(2).String() != "50.00" || stat.ADR.String() != "200.00" || stat.RevPAR.String() != "100.00" {
		t.Fatalf("unexpected KPIs: occ=%s adr=%s revpar=%s", stat.Occupancy, stat.ADR, stat.RevPAR)
	}
	client.AssertDatabaseHas("daily_revenue", db.Values{
		"property_id": prop.ID, "business_date": auditDate.String(), "code_key": "ROOM", "amount": "200.00", "line_count": 1,
	})
	if _, err := actions.SnapshotDailyStatistics(ctx, prop.ID, auditDate); err != nil {
		t.Fatalf("rerun statistics snapshot: %v", err)
	}
	client.AssertDatabaseCount("daily_statistics", 1)
	client.AssertDatabaseCount("daily_revenue", 1)

	client.ActingAs(&owner).Get("/p/" + prop.Code + "/night-audit").
		AssertOK().
		AssertInertia("NightAudit/Index").
		AssertSee("snapshot_statistics")
}
