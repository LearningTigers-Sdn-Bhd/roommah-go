package commissions

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/numeric"

	"app/models"
)

func recordDirectTx(ctx context.Context, property models.Property, changed *time.Time) error {
	holds, err := db.Select[models.BookingHold](ctx, `
        select h.* from booking_holds h join stays s on s.id = h.stay_id and s.property_id = h.property_id
        where h.property_id = ? and h.status = 'confirmed' and not s.test_booking
        and s.status in ('checked_out','cancelled','no_show')
        and not exists (
            select 1 from booking_hold_units u
            left join stays x on x.id = u.stay_id and x.property_id = u.property_id
            where u.property_id = h.property_id and u.booking_hold_id = h.id
            and (x.id is null or x.status not in ('checked_out','cancelled','no_show'))
        )
        and (s.departure_date >= ? or exists (
            select 1 from commission_entries e where e.property_id = h.property_id and e.booking_hold_id = h.id
        ) and (?::timestamptz is null or h.updated_at >= ?
            or exists (select 1 from stays x where x.property_id = h.property_id and x.updated_at >= ?
                and (x.id = h.stay_id or x.id in (select u.stay_id from booking_hold_units u where u.booking_hold_id = h.id)))
            or h.stay_id in (`+changedFolioStays+`)
            or exists (select 1 from booking_hold_units u where u.booking_hold_id = h.id and u.stay_id in (`+changedFolioStays+`))
            or exists (select 1 from gateway_payments g where g.booking_hold_id = h.id and (g.updated_at >= ? or exists (
                select 1 from gateway_refunds r where r.gateway_payment_id = g.id and r.updated_at >= ?)))
        ))
        and exists (
            select 1 from gateway_payments g where g.property_id = h.property_id and g.booking_hold_id = h.id
            and g.status = 'paid' and g.mode = 'live'
        ) order by h.id
    `, property.ID, property.BusinessDate.AddDays(-90), changed, changed, changed,
		property.ID, changed, property.ID, changed, property.ID, changed, property.ID, changed, changed, changed)
	if err != nil {
		return err
	}
	for _, hold := range holds {
		if err := recordDirectBookingTx(ctx, property, hold); err != nil {
			return fmt.Errorf("booking hold %d: %w", hold.ID, err)
		}
	}
	return nil
}

type directUnit struct {
	models.Stay
	Quote *string
}

func recordDirectBookingTx(ctx context.Context, property models.Property, hold models.BookingHold) error {
	units, err := db.Select[directUnit](ctx, `
        select s.*, h.accepted_nights as quote
        from booking_holds h join stays s on s.id = h.stay_id and s.property_id = h.property_id
        where h.property_id = ? and h.id = ?
        union all
        select s.*, u.accepted_nights as quote
        from booking_hold_units u join stays s on s.id = u.stay_id and s.property_id = u.property_id
        where u.property_id = ? and u.booking_hold_id = ?
    `, property.ID, hold.ID, property.ID, hold.ID)
	if err != nil {
		return err
	}
	b, err := directBooking(hold, units)
	if err != nil {
		return err
	}
	if err := recordCaptureAndRefundsTx(ctx, property, b); err != nil {
		return err
	}
	return recordFeeTx(ctx, property, b)
}

func directBooking(hold models.BookingHold, units []directUnit) (booking, error) {
	b := booking{holdID: &hold.ID, service: models.CommissionBookingEngine, booked: malaysiaDate(hold.CreatedAt)}
	hasCap := true
	var cap numeric.Decimal
	for _, unit := range units {
		b.stayIDs = append(b.stayIDs, unit.ID)
		if unit.DepartureDate.After(b.departure) {
			b.departure = unit.DepartureDate
		}
		if unit.Quote == nil {
			hasCap = false
			continue
		}
		var quote struct{ Total *numeric.Decimal }
		if err := json.Unmarshal([]byte(*unit.Quote), &quote); err != nil {
			return b, err
		}
		if quote.Total == nil {
			hasCap = false
			continue
		}
		cap = cap.Add(*quote.Total)
	}
	if hasCap {
		b.cap = &cap
	}
	return b, nil
}

type capture struct {
	ID           int64
	PostedAmount numeric.Decimal
	FeeSen       int64
}

func recordCaptureAndRefundsTx(ctx context.Context, property models.Property, b booking) error {
	captures, err := db.Select[capture](ctx, `
        select g.id, sum(p.amount) as posted_amount,
        coalesce((g.gateway_payload #>> '{payload,payment,entity,fee}')::bigint, 0) as fee_sen
        from gateway_payments g join payments p on p.property_id = g.property_id and p.reference = g.gateway_payment_id
        join folios f on f.id = p.folio_id and f.property_id = g.property_id
        where g.property_id = ? and g.booking_hold_id = ? and g.status = 'paid' and g.mode = 'live'
        and f.stay_id = any(?) and p.method = 'online' and p.refund_of_id is null and p.status = 'completed'
        group by g.id
    `, property.ID, b.holdID, b.stayIDs)
	if err != nil {
		return err
	}
	for _, capture := range captures {
		e := models.CommissionEntry{PropertyID: property.ID, BookingHoldID: b.holdID, GatewayPaymentID: &capture.ID,
			DueDate: property.BusinessDate, Kind: models.EntryCollected, Amount: capture.PostedAmount,
			IdempotencyKey: fmt.Sprintf("collected:%d", capture.ID)}
		if err := appendEntryTx(ctx, e); err != nil {
			return err
		}
		if err := recordRefundsTx(ctx, e, capture); err != nil {
			return err
		}
	}
	return nil
}

func recordRefundsTx(ctx context.Context, entry models.CommissionEntry, captured capture) error {
	refunds, err := db.Select[models.GatewayRefund](ctx, `
        select * from gateway_refunds where property_id = ? and gateway_payment_id = ? and status = 'processed'
        order by updated_at, id
    `, entry.PropertyID, captured.ID)
	if err != nil {
		return err
	}
	var refunded numeric.Decimal
	for _, refund := range refunds {
		previous := refunded
		refunded = refunded.Add(refund.Amount)
		entry.Kind, entry.GatewayRefundID, entry.Amount = models.EntryRefunded, &refund.ID, refund.Amount.Neg()
		entry.IdempotencyKey = fmt.Sprintf("refunded:%d", refund.ID)
		if err := appendEntryTx(ctx, entry); err != nil {
			return err
		}
		fee := numeric.New(50, 2)
		if previous.Cmp(captured.PostedAmount) < 0 && refunded.Cmp(captured.PostedAmount) >= 0 && captured.FeeSen > 0 {
			fee = fee.Add(numeric.New(captured.FeeSen, 2))
		}
		entry.Kind, entry.Amount = models.EntryRefundFee, fee.Neg()
		entry.IdempotencyKey = fmt.Sprintf("refund-fee:%d", refund.ID)
		if err := appendEntryTx(ctx, entry); err != nil {
			return err
		}
	}
	return nil
}
