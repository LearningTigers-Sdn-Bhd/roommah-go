package facilities_test

import (
	"net/http"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/feature"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions/access"
	"app/actions/ledger"
	"app/actions/reports"
	"app/database/factories"
	"app/features"
	"app/models"
	"app/tests/fixtures"
)

func TestEventLifecycleAndPayerUpdate(t *testing.T) {
	w := newWorld(t)
	ctx := w.client.Context()

	tentative := w.event("Sabah Tourism", models.EventTentative, "2026-10-20", "2026-10-20")
	if !strings.HasPrefix(tentative.Number, "EV-"+w.prop.Code+"-") {
		t.Fatalf("number = %s", tentative.Number)
	}
	folio, err := ledger.EventFolio(ctx, w.prop.ID, tentative.ID)
	if err != nil || folio.Status != models.FolioOpen || folio.StayID != nil || *folio.EventID != tentative.ID {
		t.Fatalf("event folio = %+v %v", folio, err)
	}
	// Tentative on or before business date is refused.
	_, err = ledger.CreateEvent(ctx, w.prop, w.owner, ledger.EventInput{
		Name: "Today hold", Status: models.EventTentative, StartsOn: day("2026-10-14"), EndsOn: day("2026-10-14"), NewGuestName: "Ali",
	})
	w.refusal(err, "event_tentative_started")

	// Updating payer moves the Open folio to the new company payer.
	company := w.client.Create(factories.Company.For("property", *w.prop), func(c *models.Company) {
		c.DirectBillEnabled = true
	})
	if _, err := ledger.UpdateEvent(ctx, w.prop, w.owner, tentative.ID, ledger.EventInput{
		Name: "Sabah Tourism meeting", StartsOn: day("2026-10-20"), EndsOn: day("2026-10-21"), PayerCompanyID: &company.ID,
	}); err != nil {
		t.Fatal(err)
	}
	folio, _ = ledger.EventFolio(ctx, w.prop.ID, tentative.ID)
	if folio.PayerCompanyID == nil || *folio.PayerCompanyID != company.ID || folio.PayerGuestID != nil {
		t.Fatalf("payer not updated on open folio: %+v", folio)
	}

	// Confirm, then close completes it, reopen confirms it again.
	if _, err := ledger.ConfirmEvent(ctx, w.prop, w.owner, tentative.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := ledger.CloseEventFolio(ctx, w.prop, w.owner, tentative.ID); err != nil {
		t.Fatal(err)
	}
	ev, _ := ledger.FindEvent(ctx, w.prop.ID, tentative.ID)
	if ev.Status != models.EventCompleted {
		t.Fatalf("status after close = %s", ev.Status)
	}
	if _, err := ledger.ReopenEventFolio(ctx, w.prop, w.owner, tentative.ID); err != nil {
		t.Fatal(err)
	}
	ev, _ = ledger.FindEvent(ctx, w.prop.ID, tentative.ID)
	if ev.Status != models.EventConfirmed {
		t.Fatalf("status after reopen = %s", ev.Status)
	}

	// Closing a cancelled event keeps it Cancelled.
	if _, err := ledger.CancelEvent(ctx, w.prop, w.owner, tentative.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := ledger.CloseEventFolio(ctx, w.prop, w.owner, tentative.ID); err != nil {
		t.Fatal(err)
	}
	ev, _ = ledger.FindEvent(ctx, w.prop.ID, tentative.ID)
	if ev.Status != models.EventCancelled {
		t.Fatalf("cancelled event status after close = %s", ev.Status)
	}
}

func TestEventFolioChargesReplayAndPayments(t *testing.T) {
	w := newWorld(t)
	ctx := w.client.Context()
	hall := w.taxedHall()
	e := w.weddingOn20Oct()
	folio, _ := ledger.EventFolio(ctx, w.prop.ID, e.ID)

	// 1000.00 + 8% exclusive tax = 1080.00; repeat key returns same 2 lines without duplicating.
	lines, err := ledger.PostEventCharge(ctx, w.prop, w.owner, e.ID, ledger.ManualChargeInput{
		ChargeItemID: &hall.ChargeItemID, Quantity: 1, UnitAmount: numeric.MustParse("1000.00"), IdempotencyKey: "ev-chg-1",
	})
	if err != nil || len(lines) != 2 {
		t.Fatalf("post charge = %d %v", len(lines), err)
	}
	again, err := ledger.PostEventCharge(ctx, w.prop, w.owner, e.ID, ledger.ManualChargeInput{
		ChargeItemID: &hall.ChargeItemID, Quantity: 1, UnitAmount: numeric.MustParse("1000.00"), IdempotencyKey: "ev-chg-1",
	})
	if err != nil || len(again) != 2 {
		t.Fatalf("replay = %d %v", len(again), err)
	}
	bal, _ := ledger.FolioBalance(ctx, folio.ID)
	if bal.String() != "1080.00" {
		t.Fatalf("balance = %s, want 1080.00", bal)
	}

	// Advance deposit before starts_on (20 Oct vs business date 14 Oct); security deposit refused.
	if err := access.SeedCatalogues(ctx, w.prop); err != nil {
		t.Fatal(err)
	}
	cash, err := model.Query[models.PaymentMethodConfig]().WhereEq("property_id", w.prop.ID).WhereEq("type", models.MethodCash).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	adv, err := ledger.RecordEventPayment(ctx, w.prop, w.owner, e.ID, ledger.RecordPaymentInput{
		PaymentMethodID: &cash.ID, Purpose: models.PurposeAdvance, Amount: numeric.MustParse("500.00"), IdempotencyKey: "ev-pay-1",
	})
	if err != nil || adv.Payment.Purpose != models.PurposeAdvance {
		t.Fatalf("advance = %+v %v", adv, err)
	}
	_, err = ledger.RecordEventPayment(ctx, w.prop, w.owner, e.ID, ledger.RecordPaymentInput{
		PaymentMethodID: &cash.ID, Purpose: models.PurposeSecurityDeposit, Amount: numeric.MustParse("100.00"), IdempotencyKey: "ev-pay-sec",
	})
	w.refusal(err, "event_payment_purpose")

	// OTA collected refused.
	ota, _ := model.Query[models.PaymentMethodConfig]().WhereEq("property_id", w.prop.ID).WhereEq("type", models.MethodOtaCollected).First(ctx)
	if ota.ID != 0 {
		if _, err := ledger.RecordEventPayment(ctx, w.prop, w.owner, e.ID, ledger.RecordPaymentInput{
			PaymentMethodID: &ota.ID, Purpose: models.PurposeAdvance, Amount: numeric.MustParse("100.00"), IdempotencyKey: "ev-pay-ota",
		}); err != ledger.ErrMethodNotAvailable {
			t.Fatalf("ota payment err = %v", err)
		}
	}

	// Same-day event records Settlement.
	todayEv := w.event("Walk-in lunch", models.EventConfirmed, "2026-10-14", "2026-10-14")
	settle, err := ledger.RecordEventPayment(ctx, w.prop, w.owner, todayEv.ID, ledger.RecordPaymentInput{
		PaymentMethodID: &cash.ID, Purpose: models.PurposeAdvance, Amount: numeric.MustParse("200.00"), IdempotencyKey: "ev-pay-today",
	})
	if err != nil || settle.Payment.Purpose != models.PurposeSettlement {
		t.Fatalf("same-day purpose = %+v %v", settle, err)
	}
}

func TestEventCompanySettlesToCityLedgerAndFinanceReports(t *testing.T) {
	w := newWorld(t)
	ctx := w.client.Context()
	hall := w.taxedHall()
	if err := access.SeedCatalogues(ctx, w.prop); err != nil {
		t.Fatal(err)
	}
	// Create open business date row for AR settlement check.
	if _, err := db.Exec(ctx, `insert into business_dates (property_id, date, status) values (?, ?, 'open') on conflict do nothing`, w.prop.ID, w.prop.BusinessDate); err != nil {
		t.Fatal(err)
	}
	company := w.client.Create(factories.Company.For("property", *w.prop), func(c *models.Company) {
		c.DirectBillEnabled = true
	})
	ev, err := ledger.CreateEvent(ctx, w.prop, w.owner, ledger.EventInput{
		Name: "WWF Gala", Status: models.EventConfirmed, StartsOn: day("2026-10-14"), EndsOn: day("2026-10-14"), PayerCompanyID: &company.ID,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ledger.PostEventCharge(ctx, w.prop, w.owner, ev.ID, ledger.ManualChargeInput{
		ChargeItemID: &hall.ChargeItemID, Quantity: 1, UnitAmount: numeric.MustParse("1000.00"), IdempotencyKey: "cl-ev-1",
	}); err != nil {
		t.Fatal(err)
	}

	// Before settlement, event folio shows up in Outstanding balance & Folio ledger reports.
	outRep, _ := reports.Find("outstanding-balance")
	res, err := reports.Build(ctx, w.prop, outRep, reports.Filters{From: day("2026-10-14"), To: day("2026-10-14")})
	if err != nil || len(res.Sections[0].Rows) != 1 || res.Sections[0].Rows[0][1] != ev.Number || res.Sections[0].Rows[0][4] != "1080.00" {
		t.Fatalf("outstanding report = %+v %v", res.Sections, err)
	}

	inv, err := ledger.SettleEventToCityLedger(ctx, w.prop, w.owner, ev.ID)
	if err != nil || inv.CompanyID != company.ID || inv.Amount.String() != "1080.00" {
		t.Fatalf("ar invoice = %+v %v", inv, err)
	}
	folio, _ := ledger.EventFolio(ctx, w.prop.ID, ev.ID)
	updated, _ := ledger.FindEvent(ctx, w.prop.ID, ev.ID)
	if folio.Status != models.FolioClosed || updated.Status != models.EventCompleted {
		t.Fatalf("post-settlement folio=%s event=%s", folio.Status, updated.Status)
	}
}

func TestEventRoutesScopePermissionsAndFeatureFlag(t *testing.T) {
	w := newWorld(t)
	ctx := w.client.Context()
	base := "/p/" + w.prop.Code + "/events"

	w.client.ActingAs(w.owner).Get(base).AssertOK()
	w.client.ActingAs(w.owner).Get(base + "/new").AssertOK()
	w.client.ActingAs(w.owner).WithoutRedirects().PostJSON(base, map[string]any{
		"name": "Board dinner", "starts_on": "2026-10-20", "ends_on": "2026-10-20", "status": "tentative", "new_guest_name": "Aminah Yusof",
	}).AssertStatus(http.StatusFound)

	ev, err := model.Query[models.Event]().WhereEq("property_id", w.prop.ID).WhereEq("name", "Board dinner").First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	w.client.ActingAs(w.owner).Get(base + "/" + itoa(ev.ID)).AssertOK()
	w.client.ActingAs(w.owner).PostJSON(base+"/"+itoa(ev.ID)+"/confirmation", nil).AssertRedirect(base + "/" + itoa(ev.ID))
	w.client.ActingAs(w.owner).PostJSON(base+"/"+itoa(ev.ID)+"/closure", nil).AssertRedirect(base + "/" + itoa(ev.ID))
	w.client.ActingAs(w.owner).PostJSON(base+"/"+itoa(ev.ID)+"/reopening", nil).AssertRedirect(base + "/" + itoa(ev.ID))
	w.client.ActingAs(w.owner).PostJSON(base+"/"+itoa(ev.ID)+"/cancellation", nil).AssertRedirect(base + "/" + itoa(ev.ID))

	// Cross-property event returns 404.
	otherFx := fixtures.CreateStayFixture(w.client)
	otherEv, err := ledger.CreateEvent(ctx, &otherFx.Prop, &otherFx.User, ledger.EventInput{
		Name: "Other", Status: models.EventConfirmed, StartsOn: otherFx.Prop.BusinessDate, EndsOn: otherFx.Prop.BusinessDate, NewGuestName: "X",
	})
	if err != nil {
		t.Fatal(err)
	}
	w.client.ActingAs(w.owner).Get(base + "/" + itoa(otherEv.ID)).AssertNotFound()

	// Staff without events.view gets 403.
	cleaner := w.staff(models.RoleCleaning)
	w.client.ActingAs(&cleaner).Get(base).AssertStatus(http.StatusForbidden)

	// Feature off returns 404.
	if err := feature.For(w.prop).Deactivate(ctx, features.Facilities); err != nil {
		t.Fatal(err)
	}
	w.client.ActingAs(w.owner).Get(base).AssertNotFound()
}
