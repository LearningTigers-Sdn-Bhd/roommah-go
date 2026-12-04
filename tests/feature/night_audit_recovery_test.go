package feature_test

import (
	"errors"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions"
	"app/models"
	"app/tests"
)

func TestNightAuditRefusesBusinessDateThatHasNotEnded(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	prop, owner, _ := seedStayForFolioTests(t, client)

	kl, err := time.LoadLocation("Asia/Kuala_Lumpur")
	if err != nil {
		t.Fatal(err)
	}
	today := date.TodayIn(ctx, kl)
	if _, err := db.Exec(ctx, "update properties set business_date = ? where id = ?", today, prop.ID); err != nil {
		t.Fatal(err)
	}
	prop.BusinessDate = today

	// Forcing skips blockers, never the date.
	for _, forced := range []bool{false, true} {
		_, err := actions.RunNightAudit(ctx, &prop, &owner, models.AuditTriggerManual, forced, "Late checkout")
		if !errors.Is(err, actions.ErrBusinessDateNotOver) {
			t.Fatalf("forced=%v: expected ErrBusinessDateNotOver, got %v", forced, err)
		}
	}
	client.AssertDatabaseCount("night_audits", 0)
	client.AssertDatabaseMissing("business_dates", db.Values{"property_id": prop.ID, "status": "auditing"})
}

func TestFailedNightAuditResumesInsteadOfStickingInAuditing(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	prop, owner, _ := seedStayForFolioTests(t, client)

	// A run that died after claiming: the date is Auditing and its audit is Failed.
	bd := models.BusinessDate{PropertyID: prop.ID, Date: prop.BusinessDate, Status: models.BusinessDateAuditing, OpenedAt: date.Now(ctx)}
	if err := model.Create(ctx, &bd); err != nil {
		t.Fatal(err)
	}
	audit := models.NightAudit{
		PropertyID: prop.ID, BusinessDateID: bd.ID, Trigger: models.AuditTriggerScheduled,
		Status: models.AuditStatusRunning, StartedAt: date.Now(ctx),
	}
	if err := model.Create(ctx, &audit); err != nil {
		t.Fatal(err)
	}

	// While it is still Running, a second run is refused.
	if _, err := actions.RunNightAudit(ctx, &prop, &owner, models.AuditTriggerManual, false, ""); !errors.Is(err, actions.ErrAuditAlreadyRunning) {
		t.Fatalf("expected ErrAuditAlreadyRunning, got %v", err)
	}

	if _, err := db.Exec(ctx, "update night_audits set status = 'failed' where id = ?", audit.ID); err != nil {
		t.Fatal(err)
	}
	res, err := actions.RunNightAudit(ctx, &prop, &owner, models.AuditTriggerManual, false, "")
	if err != nil {
		t.Fatalf("resume failed audit: %v", err)
	}
	if res.Audit.ID != audit.ID || res.NextDate != prop.BusinessDate.AddDays(1) {
		t.Fatalf("expected audit %d resumed to %s, got %d to %s", audit.ID, prop.BusinessDate.AddDays(1), res.Audit.ID, res.NextDate)
	}
	client.AssertDatabaseHas("night_audits", db.Values{"id": audit.ID, "status": "completed"})
	client.AssertDatabaseHas("business_dates", db.Values{"id": bd.ID, "status": "closed"})
}

func TestFolioThatTookMoneyCannotBeVoided(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	prop, owner, stay := seedStayForFolioTests(t, client)

	pay, err := actions.RecordCashPayment(ctx, &prop, &owner, stay.ID, actions.RecordPaymentInput{
		Purpose: models.PurposeAdvance, Amount: numeric.MustParse("50.00"), IdempotencyKey: "void-guard-pay",
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := actions.RefundPayment(ctx, &prop, &owner, stay.ID, pay.Payment.ID, actions.RefundPaymentInput{
		Amount: numeric.MustParse("50.00"), IdempotencyKey: "void-guard-refund",
	}); err != nil {
		t.Fatal(err)
	}

	// Balance is 0.00, but the folio holds a payment and its refund.
	if _, err := actions.VoidFolio(ctx, &prop, &owner, stay.ID, "Duplicate booking"); !errors.Is(err, actions.ErrFolioHasPayments) {
		t.Fatalf("expected ErrFolioHasPayments, got %v", err)
	}
	client.AssertDatabaseMissing("folios", db.Values{"stay_id": stay.ID, "status": "voided"})
}
