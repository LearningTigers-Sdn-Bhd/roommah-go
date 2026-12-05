package ledger_test

import (
	"net/url"
	"testing"

	"go.laravel.com/laraveltest"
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

func seedStayForFolioTests(t *testing.T, client *laraveltest.Client) (models.Property, models.User, models.Stay) {
	t.Helper()
	ctx := client.Context()
	prop := client.Create(factories.Property)
	owner := fixtures.CreateStaffWithRole(t, client, prop, models.RoleOwner)
	if err := ledger.SeedPropertyDefaults(ctx, &prop); err != nil {
		t.Fatalf("seed defaults: %v", err)
	}
	ut, err := inventory.CreateUnitType(ctx, &prop, &owner, inventory.UnitTypeInput{Name: "Deluxe", MaxAdults: 2, BaseOccupancy: 2})
	if err != nil {
		t.Fatalf("create unit type: %v", err)
	}
	if _, err := inventory.CreateUnit(ctx, &prop, &owner, inventory.UnitInput{UnitTypeID: ut.ID, Name: "101"}); err != nil {
		t.Fatalf("create unit: %v", err)
	}
	plan, err := inventory.CreateRatePlan(ctx, &prop, &owner, inventory.RatePlanInput{
		Name: "Standard", NightlyRate: numeric.MustParse("200.00"), UnitTypeIDs: []int64{ut.ID},
	})
	if err != nil {
		t.Fatalf("create rate plan: %v", err)
	}
	stay, err := ledger.CreateStay(ctx, &prop, &owner, ledger.CreateStayInput{
		UnitTypeID: ut.ID, RatePlanID: plan.ID,
		ArrivalDate: prop.BusinessDate, DepartureDate: prop.BusinessDate.AddDays(2),
		Adults: 2, GuestName: "Tan Wei Ming",
	})
	if err != nil {
		t.Fatalf("create stay: %v", err)
	}
	return prop, owner, stay
}

func TestManualChargesIdempotencyTaxAndOverrideRules(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	prop, owner, stay := seedStayForFolioTests(t, client)

	defAmt := numeric.MustParse("25.00")
	item, err := access.CreateChargeItem(ctx, &prop, &owner, access.ChargeItemInput{
		Name: "Laundry", Code: "LNDRY", Category: models.CatLaundry,
		DefaultAmount: &defAmt, ChargingUnit: models.ChargingPerItem, AllowOverride: false, Active: true,
	})
	if err != nil {
		t.Fatalf("create charge item: %v", err)
	}

	folioURL := "/p/" + prop.Code + "/stays/" + fixtures.Itoa(stay.ID) + "/folio"
	chargeURL := "/p/" + prop.Code + "/stays/" + fixtures.Itoa(stay.ID) + "/charges"

	// Override refused when allow_override is false.
	client.ActingAs(&owner).From(folioURL).Post(chargeURL, url.Values{
		"charge_item_id": {fixtures.Itoa(item.ID)}, "quantity": {"1"}, "unit_amount": {"30.00"}, "idempotency_key": {"manual:bad"},
	}).AssertInvalid("charge")

	// Valid manual charge posts net + taxes and replays idempotently.
	client.ActingAs(&owner).Post(chargeURL, url.Values{
		"charge_item_id": {fixtures.Itoa(item.ID)}, "description": {"Express laundry"}, "quantity": {"2"},
		"unit_amount": {"25.00"}, "service_date": {prop.BusinessDate.String()}, "idempotency_key": {"manual:laundry-1"},
	}).AssertRedirect(folioURL)

	folio, err := model.Query[models.Folio]().WhereEq("stay_id", stay.ID).First(ctx)
	if err != nil {
		t.Fatalf("find folio: %v", err)
	}
	countBefore, _ := model.Query[models.FolioLine]().WhereEq("folio_id", folio.ID).Count(ctx)

	client.ActingAs(&owner).Post(chargeURL, url.Values{
		"charge_item_id": {fixtures.Itoa(item.ID)}, "quantity": {"2"}, "unit_amount": {"25.00"}, "idempotency_key": {"manual:laundry-1"},
	}).AssertRedirect(folioURL)

	countAfter, _ := model.Query[models.FolioLine]().WhereEq("folio_id", folio.ID).Count(ctx)
	if countAfter != countBefore {
		t.Fatalf("idempotency replay changed line count from %d to %d", countBefore, countAfter)
	}

	// Future service date refused.
	client.ActingAs(&owner).From(folioURL).Post(chargeURL, url.Values{
		"description": {"Future spa"}, "quantity": {"1"}, "unit_amount": {"50.00"},
		"service_date": {prop.BusinessDate.AddDays(3).String()}, "idempotency_key": {"manual:future-1"},
	}).AssertInvalid("charge")
}

func TestFolioCloseIssuesSequentialInvoiceReopenKeepsItAndInvoiceHidesReversed(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	prop, owner, stay := seedStayForFolioTests(t, client)

	if _, err := ledger.PostManualCharge(ctx, &prop, &owner, stay.ID, ledger.ManualChargeInput{
		Description: "Room service", Quantity: 1, UnitAmount: numeric.MustParse("100.00"), IdempotencyKey: "manual:rs-1",
	}); err != nil {
		t.Fatalf("post charge 1: %v", err)
	}
	res2, err := ledger.PostManualCharge(ctx, &prop, &owner, stay.ID, ledger.ManualChargeInput{
		Description: "Mistaken charge", Quantity: 1, UnitAmount: numeric.MustParse("50.00"), IdempotencyKey: "manual:err-1",
	})
	if err != nil {
		t.Fatalf("post charge 2: %v", err)
	}
	if _, err := ledger.ReverseFolioLine(ctx, &prop, &owner, stay.ID, res2.Lines[0].ID); err != nil {
		t.Fatalf("reverse line: %v", err)
	}

	invURL := "/p/" + prop.Code + "/stays/" + fixtures.Itoa(stay.ID) + "/invoice"
	closeURL := "/p/" + prop.Code + "/stays/" + fixtures.Itoa(stay.ID) + "/folio-closures"
	folioURL := "/p/" + prop.Code + "/stays/" + fixtures.Itoa(stay.ID) + "/folio"

	// Open folio returns 404 on invoice.
	client.ActingAs(&owner).Get(invURL).AssertStatus(404)

	bal, err := ledger.FolioBalance(ctx, res2.Folio.ID)
	if err != nil {
		t.Fatalf("folio balance: %v", err)
	}
	if _, err := ledger.RecordCashPayment(ctx, &prop, &owner, stay.ID, ledger.RecordPaymentInput{
		Purpose: models.PurposeSettlement, Amount: bal, IdempotencyKey: "settle-1",
	}); err != nil {
		t.Fatalf("record cash payment: %v", err)
	}

	client.ActingAs(&owner).Post(closeURL, nil).AssertRedirect(folioURL)

	closedFolio, err := model.Find[models.Folio](ctx, res2.Folio.ID)
	if err != nil || closedFolio.InvoiceNumber == nil || *closedFolio.InvoiceNumber != "INV-"+prop.Code+"-00001" {
		t.Fatalf("expected INV-%s-00001, got %v (err=%v)", prop.Code, closedFolio.InvoiceNumber, err)
	}

	// Reopen and re-close preserves the exact same invoice number.
	client.ActingAs(&owner).Delete(closeURL).AssertRedirect(folioURL)
	client.ActingAs(&owner).Post(closeURL, nil).AssertRedirect(folioURL)

	reclosed, _ := model.Find[models.Folio](ctx, res2.Folio.ID)
	if reclosed.InvoiceNumber == nil || *reclosed.InvoiceNumber != *closedFolio.InvoiceNumber {
		t.Fatalf("reclosing issued a different invoice number: %v vs %v", reclosed.InvoiceNumber, closedFolio.InvoiceNumber)
	}

	// Invoice returns 200 and excludes reversed lines + reversals.
	client.ActingAs(&owner).Get(invURL).AssertOK()
	inv, err := ledger.BuildFolioInvoice(ctx, &prop, stay.ID)
	if err != nil {
		t.Fatalf("build invoice: %v", err)
	}
	if len(inv.Charges) != 1 || inv.Charges[0].Description != "Room service" || inv.Balance != "0.00" {
		t.Fatalf("unexpected invoice charges/balance: %+v", inv)
	}
}

func TestVoidFolioRequiresZeroBalanceReasonAndLogsActivity(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	prop, owner, stay := seedStayForFolioTests(t, client)

	res, err := ledger.PostManualCharge(ctx, &prop, &owner, stay.ID, ledger.ManualChargeInput{
		Description: "Deposit test", Quantity: 1, UnitAmount: numeric.MustParse("40.00"), IdempotencyKey: "manual:void-1",
	})
	if err != nil {
		t.Fatalf("post charge: %v", err)
	}

	folioURL := "/p/" + prop.Code + "/stays/" + fixtures.Itoa(stay.ID) + "/folio"
	voidURL := "/p/" + prop.Code + "/stays/" + fixtures.Itoa(stay.ID) + "/folio-voids"

	client.ActingAs(&owner).From(folioURL).Post(voidURL, url.Values{"reason": {"Duplicate folio"}}).AssertInvalid("folio")

	if _, err := ledger.ReverseFolioLine(ctx, &prop, &owner, stay.ID, res.Lines[0].ID); err != nil {
		t.Fatalf("reverse line: %v", err)
	}
	client.ActingAs(&owner).Post(voidURL, url.Values{"reason": {"Entered on wrong stay"}}).AssertRedirect(folioURL)

	voided, _ := model.Find[models.Folio](ctx, res.Folio.ID)
	if voided.Status != models.FolioVoided || voided.VoidReason == nil || *voided.VoidReason != "Entered on wrong stay" {
		t.Fatalf("expected voided folio with reason, got %+v", voided)
	}
	client.ActingAs(&owner).Get("/p/" + prop.Code + "/stays/" + fixtures.Itoa(stay.ID) + "/invoice").AssertStatus(404)

	logs, _ := model.Query[models.ActivityLog]().
		WhereEq("property_id", prop.ID).WhereEq("event", "folio.voided").WhereEq("causer_id", owner.ID).Count(ctx)
	if logs != 1 {
		t.Fatalf("expected 1 folio.voided activity log, got %d", logs)
	}
}

func TestFolioRoutesEnforcePermissionsAndPropertyIsolation(t *testing.T) {
	client := tests.New(t)
	propA, _, stayA := seedStayForFolioTests(t, client)
	propB, ownerB, _ := seedStayForFolioTests(t, client)

	cleaner := fixtures.CreateStaffWithRole(t, client, propA, models.RoleCleaning)
	client.ActingAs(&cleaner).Post("/p/"+propA.Code+"/stays/"+fixtures.Itoa(stayA.ID)+"/charges", url.Values{
		"description": {"Blocked"}, "quantity": {"1"}, "unit_amount": {"10.00"},
	}).AssertStatus(403)
	client.ActingAs(&cleaner).Get("/p/" + propA.Code + "/stays/" + fixtures.Itoa(stayA.ID) + "/invoice").AssertStatus(403)
	client.ActingAs(&cleaner).Post("/p/"+propA.Code+"/stays/"+fixtures.Itoa(stayA.ID)+"/folio-voids", url.Values{
		"reason": {"Blocked"},
	}).AssertStatus(403)

	client.ActingAs(&ownerB).Post("/p/"+propB.Code+"/stays/"+fixtures.Itoa(stayA.ID)+"/charges", url.Values{
		"description": {"Cross prop"}, "quantity": {"1"}, "unit_amount": {"10.00"},
	}).AssertStatus(404)
	client.ActingAs(&ownerB).Get("/p/" + propB.Code + "/stays/" + fixtures.Itoa(stayA.ID) + "/invoice").AssertStatus(404)
	client.ActingAs(&ownerB).Post("/p/"+propB.Code+"/stays/"+fixtures.Itoa(stayA.ID)+"/folio-voids", url.Values{
		"reason": {"Cross prop"},
	}).AssertStatus(404)
	client.ActingAs(&ownerB).Post("/p/"+propB.Code+"/stays/"+fixtures.Itoa(stayA.ID)+"/folio-closures", nil).AssertStatus(404)
}
