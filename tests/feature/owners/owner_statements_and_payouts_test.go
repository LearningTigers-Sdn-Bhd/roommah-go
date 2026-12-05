package owners_test

import (
	"errors"
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions/owners"
	"app/models"
	"app/tests"
	"app/tests/fixtures"
)

func TestOwnerStatementsIssueReissueImmutabilityArchiveAndPeriodLock(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	prop, manager, u1, _ := fixtures.SeedUnitOwnerWorld(t, client)
	prop.BusinessDate = date.Date{Year: 2027, Month: 6, Day: 5}
	_ = model.Save(ctx, &prop)

	o1, _ := owners.CreateUnitOwner(ctx, &prop, &manager, owners.UnitOwnerInput{Kind: models.OwnerKindIndividual, Name: "Statement Owner"}, "/owner", "/login")
	p1 := mustPeriod(t, client, &prop, &manager, owners.OwnershipPeriodInput{
		UnitID: u1.ID, StartsOn: date.Date{Year: 2027, Month: 5, Day: 1}, ManagementFeePercent: numeric.MustParse("30.00"),
		Shares: []owners.OwnershipShareInput{{UnitOwnerID: o1.Owner.ID, SharePercent: numeric.MustParse("100.00")}},
	})
	seedPostedNightForOwnerTest(t, client, prop, manager, u1, nil, date.Date{Year: 2027, Month: 5, Day: 3}, 2, "500.00", true)

	// Incomplete current month (2027-06) cannot be issued.
	if _, err := owners.IssueOwnerStatement(ctx, &prop, &manager, o1.Owner.ID, date.Date{Year: 2027, Month: 6, Day: 1}, nil); !errors.Is(err, owners.ErrStatementMonthNotCompleted) {
		t.Fatalf("expected ErrStatementMonthNotCompleted, got %v", err)
	}

	// Issue Revision 1 for May 2027 -> OS-{CODE}-00001, 1000 rev, 700 owner.
	may := date.Date{Year: 2027, Month: 5, Day: 1}
	rev1, err := owners.IssueOwnerStatement(ctx, &prop, &manager, o1.Owner.ID, may, new(0))
	if err != nil {
		t.Fatal(err)
	}
	if rev1.Number != "OS-"+prop.Code+"-00001" || rev1.Revision != 1 || rev1.RevisionLabel() != "Revision 1" || rev1.OwnerAmount.Round(2).String() != "700.00" {
		t.Fatalf("unexpected rev1: %+v", rev1)
	}

	// Postgres trigger blocks mutating amounts or deleting issued statements.
	if _, err := db.Exec(ctx, "update owner_statements set owner_amount = 999.00 where id = ?", rev1.ID); err == nil {
		t.Fatal("expected immutability trigger to reject UPDATE on owner_amount")
	}
	if _, err := db.Exec(ctx, "delete from owner_statements where id = ?", rev1.ID); err == nil {
		t.Fatal("expected immutability trigger to reject DELETE on owner_statements")
	}

	// Ownership period is now locked by the issued statement.
	if _, err := owners.UpdateUnitOwnershipPeriod(ctx, &prop, &manager, p1.ID, numeric.MustParse("20.00"), []owners.OwnershipShareInput{{UnitOwnerID: o1.Owner.ID, SharePercent: numeric.MustParse("100.00")}}); !errors.Is(err, owners.ErrOwnershipLockedByStatement) {
		t.Fatalf("expected ErrOwnershipLockedByStatement, got %v", err)
	}

	// Add a cost -> stale expected_revision=0 refused; reissue creates Revision 2 (OS-{CODE}-00002) and marks Rev 1 superseded.
	mustCost(t, client, &prop, &manager, owners.PropertyCostInput{
		Name: "Late Repair", Category: models.CostCatMaintenance, Amount: numeric.MustParse("100.00"),
		Recurrence: models.CostOnce, StartsOn: date.Date{Year: 2027, Month: 5, Day: 20}, Scope: models.CostScopeChosenUnits, Allocation: models.CostAllocEqually, UnitIDs: []int64{u1.ID},
	})
	if _, err := owners.IssueOwnerStatement(ctx, &prop, &manager, o1.Owner.ID, may, new(0)); !errors.Is(err, owners.ErrStatementRevisionConflict) {
		t.Fatalf("expected ErrStatementRevisionConflict, got %v", err)
	}
	rev2, err := owners.IssueOwnerStatement(ctx, &prop, &manager, o1.Owner.ID, may, new(1))
	if err != nil {
		t.Fatal(err)
	}
	rev1Fresh, _ := model.Find[models.OwnerStatement](ctx, rev1.ID)
	if rev2.Number != "OS-"+prop.Code+"-00002" || rev2.Revision != 2 || rev2.OwnerAmount.Round(2).String() != "630.00" {
		t.Fatalf("unexpected rev2: %+v", rev2)
	}
	if rev1Fresh.Status != models.OwnerStatementSuperseded || rev1Fresh.SupersededByID == nil || *rev1Fresh.SupersededByID != rev2.ID {
		t.Fatalf("expected rev1 superseded by rev2, got %+v", rev1Fresh)
	}

	// Archive superseded rev1 succeeds; IssueAll skips up-to-date rev2.
	if _, err := owners.ArchiveOwnerStatement(ctx, &prop, &manager, rev1.ID); err != nil {
		t.Fatalf("expected archiving superseded rev1 to succeed: %v", err)
	}
	if issued, skipped, err := owners.IssueAllOwnerStatements(ctx, &prop, &manager, may); err != nil || issued != 0 || skipped != 1 {
		t.Fatalf("expected issueAll 0 issued 1 skipped, got %d/%d err=%v", issued, skipped, err)
	}
}

func TestOwnerPayoutsImmutabilityIdempotencyCapAndCrossRevision(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	prop, manager, u1, u2 := fixtures.SeedUnitOwnerWorld(t, client)
	prop.BusinessDate = date.Date{Year: 2027, Month: 6, Day: 10}
	_ = model.Save(ctx, &prop)

	oPos, _ := owners.CreateUnitOwner(ctx, &prop, &manager, owners.UnitOwnerInput{Kind: models.OwnerKindIndividual, Name: "Paid Owner"}, "/owner", "/login")
	oNeg, _ := owners.CreateUnitOwner(ctx, &prop, &manager, owners.UnitOwnerInput{Kind: models.OwnerKindIndividual, Name: "Negative Owner"}, "/owner", "/login")
	_, _ = owners.SaveUnitOwnerBankAccount(ctx, &prop, &manager, oPos.Owner.ID, owners.BankAccountInput{BankName: "Maybank", AccountName: "Paid Owner", AccountNumber: "112233445566"}, owners.BankUpdatedByOperator)

	may := date.Date{Year: 2027, Month: 5, Day: 1}
	mustPeriod(t, client, &prop, &manager, owners.OwnershipPeriodInput{UnitID: u1.ID, StartsOn: may, ManagementFeePercent: numeric.MustParse("0.00"), Shares: []owners.OwnershipShareInput{{UnitOwnerID: oPos.Owner.ID, SharePercent: numeric.MustParse("100.00")}}})
	mustPeriod(t, client, &prop, &manager, owners.OwnershipPeriodInput{UnitID: u2.ID, StartsOn: may, ManagementFeePercent: numeric.MustParse("0.00"), Shares: []owners.OwnershipShareInput{{UnitOwnerID: oNeg.Owner.ID, SharePercent: numeric.MustParse("100.00")}}})
	seedPostedNightForOwnerTest(t, client, prop, manager, u1, nil, date.Date{Year: 2027, Month: 5, Day: 2}, 1, "500.00", true)
	mustCost(t, client, &prop, &manager, owners.PropertyCostInput{Name: "Repair U2", Category: models.CostCatMaintenance, Amount: numeric.MustParse("150.00"), Recurrence: models.CostOnce, StartsOn: date.Date{Year: 2027, Month: 5, Day: 5}, Scope: models.CostScopeChosenUnits, Allocation: models.CostAllocEqually, UnitIDs: []int64{u2.ID}})

	stPos, _ := owners.IssueOwnerStatement(ctx, &prop, &manager, oPos.Owner.ID, may, nil)
	stNeg, _ := owners.IssueOwnerStatement(ctx, &prop, &manager, oNeg.Owner.ID, may, nil)
	payDate := date.Date{Year: 2027, Month: 6, Day: 5}

	if _, err := owners.RecordOwnerPayout(ctx, &prop, &manager, stNeg.ID, owners.OwnerPayoutInput{Amount: numeric.MustParse("10.00"), PaidOn: payDate, Method: models.PayoutCash, IdempotencyKey: "neg-1"}); !errors.Is(err, owners.ErrPayoutNothingOwed) {
		t.Fatalf("expected ErrPayoutNothingOwed, got %v", err)
	}

	pRes1, err := owners.RecordOwnerPayout(ctx, &prop, &manager, stPos.ID, owners.OwnerPayoutInput{Amount: numeric.MustParse("300.00"), PaidOn: payDate, Method: models.PayoutBankTransfer, IdempotencyKey: "pay-1"})
	if err != nil || pRes1.Replayed || pRes1.Payout.Number != "OP-"+prop.Code+"-00001" || pRes1.Payout.BankSnapshot.V == nil || pRes1.Payout.BankSnapshot.V.AccountNumberMasked != "••••5566" {
		t.Fatalf("unexpected payout 1: %+v err=%v", pRes1, err)
	}
	if replay, err := owners.RecordOwnerPayout(ctx, &prop, &manager, stPos.ID, owners.OwnerPayoutInput{Amount: numeric.MustParse("300.00"), PaidOn: payDate, Method: models.PayoutBankTransfer, IdempotencyKey: "pay-1"}); err != nil || !replay.Replayed || replay.Payout.ID != pRes1.Payout.ID {
		t.Fatalf("expected idempotent replay, got %+v err=%v", replay, err)
	}
	if _, err := owners.RecordOwnerPayout(ctx, &prop, &manager, stPos.ID, owners.OwnerPayoutInput{Amount: numeric.MustParse("200.01"), PaidOn: payDate, Method: models.PayoutCash, IdempotencyKey: "pay-over"}); !errors.Is(err, owners.ErrPayoutExceedsOwed) {
		t.Fatalf("expected ErrPayoutExceedsOwed, got %v", err)
	}
	if _, err := owners.ArchiveOwnerStatement(ctx, &prop, &manager, stPos.ID); !errors.Is(err, owners.ErrStatementHasPayoutsNoArchive) {
		t.Fatalf("expected ErrStatementHasPayoutsNoArchive, got %v", err)
	}
	if _, err := db.Exec(ctx, "delete from owner_payouts where id = ?", pRes1.Payout.ID); err == nil {
		t.Fatal("expected owner_payouts immutability trigger to reject DELETE")
	}

	// Reissue lower statement (400.00 after 100.00 cost) -> only 100.00 remaining across revisions!
	mustCost(t, client, &prop, &manager, owners.PropertyCostInput{Name: "Late Deduction", Category: models.CostCatOther, Amount: numeric.MustParse("100.00"), Recurrence: models.CostOnce, StartsOn: date.Date{Year: 2027, Month: 5, Day: 15}, Scope: models.CostScopeChosenUnits, Allocation: models.CostAllocEqually, UnitIDs: []int64{u1.ID}})
	stPosRev2, _ := owners.IssueOwnerStatement(ctx, &prop, &manager, oPos.Owner.ID, may, new(1))
	if _, err := owners.RecordOwnerPayout(ctx, &prop, &manager, stPosRev2.ID, owners.OwnerPayoutInput{Amount: numeric.MustParse("100.01"), PaidOn: payDate, Method: models.PayoutCash, IdempotencyKey: "pay-rev2-over"}); !errors.Is(err, owners.ErrPayoutExceedsOwed) {
		t.Fatalf("expected cross-revision cap ErrPayoutExceedsOwed, got %v", err)
	}
	// A late double submit on the superseded revision still replays the original payout.
	if replay, err := owners.RecordOwnerPayout(ctx, &prop, &manager, stPos.ID, owners.OwnerPayoutInput{Amount: numeric.MustParse("300.00"), PaidOn: payDate, Method: models.PayoutBankTransfer, IdempotencyKey: "pay-1"}); err != nil || !replay.Replayed || replay.Payout.ID != pRes1.Payout.ID {
		t.Fatalf("expected replay on superseded statement, got %+v err=%v", replay, err)
	}
}

func TestOwnerStatementsPayoutsPermissionsAndPortalIsolation(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	propA, managerA, uA1, uA2 := fixtures.SeedUnitOwnerWorld(t, client)
	propB, managerB, uB1, _ := fixtures.SeedUnitOwnerWorld(t, client)
	propA.BusinessDate, propB.BusinessDate = date.Date{Year: 2027, Month: 6, Day: 5}, date.Date{Year: 2027, Month: 6, Day: 5}
	_ = model.Save(ctx, &propA)
	_ = model.Save(ctx, &propB)
	opsA := fixtures.CreateStaffWithRole(t, client, propA, models.RoleOperations)

	oA1, uA1User, _ := createActiveOwnerWithLogin(t, client, propA, "Portal Owner A1", "oa1@owner.test")
	oA2, _, _ := createActiveOwnerWithLogin(t, client, propA, "Portal Owner A2", "oa2@owner.test")
	oB1, _, _ := createActiveOwnerWithLogin(t, client, propB, "Portal Owner B1", "ob1@owner.test")

	may := date.Date{Year: 2027, Month: 5, Day: 1}
	mustPeriod(t, client, &propA, &managerA, owners.OwnershipPeriodInput{UnitID: uA1.ID, StartsOn: may, ManagementFeePercent: numeric.MustParse("30.00"), Shares: []owners.OwnershipShareInput{{UnitOwnerID: oA1.ID, SharePercent: numeric.MustParse("100.00")}}})
	mustPeriod(t, client, &propA, &managerA, owners.OwnershipPeriodInput{UnitID: uA2.ID, StartsOn: may, ManagementFeePercent: numeric.MustParse("20.00"), Shares: []owners.OwnershipShareInput{{UnitOwnerID: oA2.ID, SharePercent: numeric.MustParse("100.00")}}})
	mustPeriod(t, client, &propB, &managerB, owners.OwnershipPeriodInput{UnitID: uB1.ID, StartsOn: may, ManagementFeePercent: numeric.MustParse("20.00"), Shares: []owners.OwnershipShareInput{{UnitOwnerID: oB1.ID, SharePercent: numeric.MustParse("100.00")}}})

	seedPostedNightForOwnerTest(t, client, propA, managerA, uA1, nil, date.Date{Year: 2027, Month: 5, Day: 2}, 1, "100.00", true)
	mustCost(t, client, &propA, &managerA, owners.PropertyCostInput{Name: "Heavy Repair", Category: models.CostCatMaintenance, Amount: numeric.MustParse("250.00"), Recurrence: models.CostOnce, StartsOn: date.Date{Year: 2027, Month: 5, Day: 4}, Scope: models.CostScopeChosenUnits, Allocation: models.CostAllocEqually, UnitIDs: []int64{uA1.ID}})
	seedPostedNightForOwnerTest(t, client, propA, managerA, uA2, nil, date.Date{Year: 2027, Month: 5, Day: 2}, 1, "400.00", true)
	seedPostedNightForOwnerTest(t, client, propB, managerB, uB1, nil, date.Date{Year: 2027, Month: 5, Day: 2}, 1, "400.00", true)

	stA1, _ := owners.IssueOwnerStatement(ctx, &propA, &managerA, oA1.ID, may, nil) // net -150 -> owner -105.00
	stA2, _ := owners.IssueOwnerStatement(ctx, &propA, &managerA, oA2.ID, may, nil)
	stB1, _ := owners.IssueOwnerStatement(ctx, &propB, &managerB, oB1.ID, may, nil)
	payA2, _ := owners.RecordOwnerPayout(ctx, &propA, &managerA, stA2.ID, owners.OwnerPayoutInput{Amount: numeric.MustParse("100.00"), PaidOn: date.Date{Year: 2027, Month: 6, Day: 3}, Method: models.PayoutCash, IdempotencyKey: "oa2-pay"})

	// Staff 403 without permission + 404 for cross-property IDs.
	client.ActingAs(&opsA).Get("/p/" + propA.Code + "/finance/owner-statements").AssertStatus(403)
	client.ActingAs(&opsA).Post("/p/"+propA.Code+"/finance/owner-statements/issue-all", url.Values{"month": {"2027-05"}}).AssertStatus(403)
	client.ActingAs(&managerA).Get("/p/" + propA.Code + "/finance/owner-statements/" + fixtures.Itoa(oB1.ID) + "/2027-05").AssertStatus(404)
	client.ActingAs(&managerA).Post("/p/"+propA.Code+"/finance/statements/"+fixtures.Itoa(stB1.ID)+"/archive", nil).AssertStatus(404)
	client.ActingAs(&managerA).Post("/p/"+propA.Code+"/finance/statements/"+fixtures.Itoa(stB1.ID)+"/payouts", url.Values{
		"amount": {"10.00"}, "paid_on": {"2027-06-03"}, "method": {"cash"}, "idempotency_key": {"cross-prop"},
	}).AssertStatus(404)

	// Owner A1 sees own negative statement (-105.00), ZERO managementFeeAmount, and gets 404 on A2's & B1's IDs!
	resp := client.ActingAs(&uA1User).Get("/owner/" + propA.Code + "/statements/" + fixtures.Itoa(stA1.ID)).AssertOK().AssertInertia("Owner/StatementShow")
	if !strings.Contains(resp.Body, "-105.00") || strings.Contains(resp.Body, "managementFeeAmount") {
		t.Fatalf("expected -105.00 and zero managementFeeAmount in owner statement body")
	}
	client.ActingAs(&uA1User).Get("/owner/" + propA.Code + "/statements").AssertOK().AssertInertia("Owner/Statements")
	client.ActingAs(&uA1User).Get("/owner/" + propA.Code + "/payouts").AssertOK().AssertInertia("Owner/Payouts")
	client.ActingAs(&uA1User).Get("/owner/" + propA.Code + "/statements/" + fixtures.Itoa(stA2.ID)).AssertStatus(404)
	client.ActingAs(&uA1User).Get("/owner/" + propA.Code + "/statements/" + fixtures.Itoa(stB1.ID)).AssertStatus(404)
	client.ActingAs(&uA1User).Get("/owner/" + propA.Code + "/payouts/" + fixtures.Itoa(payA2.Payout.ID)).AssertStatus(404)
}
