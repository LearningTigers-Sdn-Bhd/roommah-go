package commissions_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions/commissions"
	"app/actions/ledger"
	"app/database/factories"
	"app/models"
	"app/tests"
	"app/tests/fixtures"
)

type directBooking struct {
	client   *laraveltest.Client
	property models.Property
	stay     models.Stay
	folio    models.Folio
	payment  models.Payment
	gateway  models.GatewayPayment
}

func TestCashRefundLeavesPostedRoomCommission(t *testing.T) {
	b := newDirectBooking(t)
	charge := b.charge(t, "200.00", nil)
	b.record(t)
	b.refund(t, "50.00")
	b.record(t)
	b.record(t)
	entries := b.entries(t)
	assertAmounts(t, entries, "200.00", "-20.00", "-50.00", "-0.50")

	b.charge(t, "-200.00", &charge.ID)
	b.charge(t, "60.00", nil)
	b.record(t)
	entries = b.entries(t)
	assertAmounts(t, entries, "200.00", "-20.00", "-50.00", "-0.50", "20.00", "-6.00")
	if entries[4].ReversesEntryID == nil || *entries[4].ReversesEntryID != entries[1].ID ||
		entries[4].IdempotencyKey != fmt.Sprintf("reversal:%d", entries[1].ID) {
		t.Fatalf("incorrect commission reversal: %#v", entries[4])
	}
}

func TestFreeCancellationAndFullRefundRecordCurlecCost(t *testing.T) {
	b := newDirectBooking(t)
	if _, err := db.Exec(b.ctx(), "update stays set status = 'cancelled' where property_id = ? and id = ?", b.property.ID, b.stay.ID); err != nil {
		t.Fatal(err)
	}
	b.refund(t, "200.00")
	b.record(t)
	assertAmounts(t, b.entries(t), "200.00", "-200.00", "-5.22")
}

func TestChangingAFuturePeriodKeepsTheOriginalRateForCorrections(t *testing.T) {
	b := newDirectBooking(t)
	b.client.TravelTo(b.property.BusinessDate.In(time.UTC).Add(4 * time.Hour))
	departure := b.property.BusinessDate.AddDays(2)
	if _, err := db.Exec(b.ctx(), "update stays set departure_date = ? where property_id = ? and id = ?", departure, b.property.ID, b.stay.ID); err != nil {
		t.Fatal(err)
	}
	periodID, err := db.SelectOne[int64](b.ctx(), `
        update property_commission_periods set starts_on = ?, ends_on = null where property_id = ? and service = 'booking_engine'
        returning id
    `, departure, b.property.ID)
	if err != nil {
		t.Fatal(err)
	}
	charge := b.charge(t, "200.00", nil)
	b.record(t)
	owner := b.client.Create(factories.OwnerOf(b.property))
	if err := commissions.EndPeriod(b.ctx(), b.property.ID, periodID, &owner, nil); err != nil {
		t.Fatal(err)
	}
	b.record(t)
	assertAmounts(t, b.entries(t), "200.00", "-20.00")

	b.charge(t, "-200.00", &charge.ID)
	b.charge(t, "80.00", nil)
	b.record(t)
	assertAmounts(t, b.entries(t), "200.00", "-20.00", "20.00", "-8.00")
}

func newDirectBooking(t *testing.T) directBooking {
	t.Helper()
	client := tests.New(t)
	fx := fixtures.CreateStayFixture(client)
	ctx := client.Context()
	stay := client.Create(factories.Stay.For("property", fx.Prop).For("unit_type", fx.UnitType).
		For("rate_plan", fx.Plan).For("unit", fx.UnitA), func(stay *models.Stay) {
		stay.Status = models.StayCheckedOut
		stay.ArrivalDate = fx.Prop.BusinessDate.AddDays(-1)
		stay.DepartureDate = fx.Prop.BusinessDate
	})
	capture, err := ledger.PostCurlecStayPayment(ctx, &fx.Prop, stay, numeric.FromInt(200), "order-1", "pay-1", "commission-capture")
	if err != nil {
		t.Fatal(err)
	}
	holdID := makeHold(t, ctx, fx, stay)
	gateway := models.GatewayPayment{PropertyID: fx.Prop.ID, BookingHoldID: &holdID, OrderID: "order-1",
		GatewayAccount: "primary", Mode: "live", GatewayPaymentID: new("pay-1"), Amount: numeric.FromInt(200),
		GatewayPayload: new(`{"payload":{"payment":{"entity":{"fee":472}}}}`), Status: models.GatewayPaymentPaid}
	if err := model.Create(ctx, &gateway); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(ctx, `
        insert into property_commission_periods (property_id, service, starts_on, ends_on) values (?, 'booking_engine', ?, ?)
    `, fx.Prop.ID, stay.ArrivalDate, stay.DepartureDate); err != nil {
		t.Fatal(err)
	}
	return directBooking{client, fx.Prop, stay, capture.Folio, capture.Payment, gateway}
}

func makeHold(t *testing.T, ctx context.Context, fx fixtures.StayFixture, stay models.Stay) int64 {
	t.Helper()
	id, err := db.SelectOne[int64](ctx, `
        insert into booking_holds (property_id, unit_id, unit_type_id, rate_plan_id, token_digest, status,
            arrival_date, departure_date, adults, children, total, due_now, quote_version,
            cancellation_days, cancellation_percent, expires_at, stay_id, accepted_nights, created_at)
        values (?, ?, ?, ?, repeat('a',64), 'confirmed', ?, ?, 2, 0, 200, 200, repeat('b',64),
            0, 0, now(), ?, '{"total":"200.00"}'::jsonb, '2026-10-01T00:00:00Z')
        returning id
    `, fx.Prop.ID, fx.UnitA.ID, fx.UnitType.ID, fx.Plan.ID, stay.ArrivalDate, stay.DepartureDate, stay.ID)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func (b directBooking) ctx() context.Context { return b.client.Context() }

func (b directBooking) charge(t *testing.T, amount string, reverses *int64) models.FolioLine {
	t.Helper()
	return b.client.Create(factories.FolioLine.For("folio", b.folio), func(line *models.FolioLine) {
		line.UnitAmount = numeric.MustParse(amount)
		line.Amount = line.UnitAmount
		line.ReversalOfID = reverses
		line.SourceType = new("stay_night")
		line.SourceID = &b.stay.ID
		line.PostingDate, line.ServiceDate = b.property.BusinessDate, b.property.BusinessDate
	})
}

func (b directBooking) refund(t *testing.T, amount string) {
	t.Helper()
	refund := models.GatewayRefund{PropertyID: b.property.ID, FolioID: b.folio.ID, PaymentID: b.payment.ID,
		GatewayPaymentID: b.gateway.ID, IdempotencyKey: "refund-" + amount, Status: models.GatewayRefundProcessed,
		Amount: numeric.MustParse(amount), UpdatedAt: date.Now(b.ctx())}
	if err := model.Create(b.ctx(), &refund); err != nil {
		t.Fatal(err)
	}
}

func (b directBooking) record(t *testing.T) {
	t.Helper()
	if err := commissions.RecordDue(b.ctx(), b.property.ID); err != nil {
		t.Fatal(err)
	}
}

func (b directBooking) entries(t *testing.T) []models.CommissionEntry {
	t.Helper()
	entries, err := model.Query[models.CommissionEntry]().WhereEq("property_id", b.property.ID).OrderBy("id").Get(b.ctx())
	if err != nil {
		t.Fatal(err)
	}
	return entries
}

func assertAmounts(t *testing.T, entries []models.CommissionEntry, amounts ...string) {
	t.Helper()
	if len(entries) != len(amounts) {
		t.Fatalf("got %d entries, want %d: %#v", len(entries), len(amounts), entries)
	}
	for i, entry := range entries {
		if !entry.Amount.Equal(numeric.MustParse(amounts[i])) {
			t.Errorf("entry %d (%s): got %s, want %s", i, entry.Kind, entry.Amount, amounts[i])
		}
	}
}
