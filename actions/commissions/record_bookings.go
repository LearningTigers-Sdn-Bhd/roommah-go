package commissions

import (
	"context"
	"errors"
	"fmt"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/numeric"

	"app/actions/ledger"
	"app/models"
)

type booking struct {
	holdID    *int64
	stayID    *int64
	service   models.CommissionService
	booked    date.Date
	departure date.Date
	stayIDs   []int64
	cap       *numeric.Decimal
}

func RecordDue(ctx context.Context, propertyID int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		property, err := lockPropertyTx(ctx, propertyID)
		if err != nil {
			return err
		}
		return errors.Join(recordDirectTx(ctx, property), recordChannelTx(ctx, property))
	})
}

func lockPropertyTx(ctx context.Context, propertyID int64) (models.Property, error) {
	return db.SelectOne[models.Property](ctx, "select * from properties where id = ? for update", propertyID)
}

func recordChannelTx(ctx context.Context, property models.Property) error {
	stays, err := db.Select[models.Stay](ctx, `
        select s.* from stays s
        where s.property_id = ? and not s.test_booking
        and s.status in ('checked_out','cancelled','no_show')
        and exists (select 1 from channel_booking_revisions r where r.property_id = s.property_id and r.stay_id = s.id)
        and not exists (select 1 from booking_holds h where h.property_id = s.property_id and h.stay_id = s.id)
        and not exists (select 1 from booking_hold_units u where u.property_id = s.property_id and u.stay_id = s.id)
        and (s.departure_date >= ? or exists (
            select 1 from commission_entries e where e.property_id = s.property_id and e.stay_id = s.id and e.kind = 'commission'
        )) order by s.id
    `, property.ID, property.BusinessDate.AddDays(-90))
	if err != nil {
		return err
	}
	for _, stay := range stays {
		b := booking{stayID: &stay.ID, service: models.CommissionChannelManager, booked: malaysiaDate(stay.CreatedAt),
			departure: stay.DepartureDate, stayIDs: []int64{stay.ID}}
		if err := recordFeeTx(ctx, property, b); err != nil {
			return fmt.Errorf("channel stay %d: %w", stay.ID, err)
		}
	}
	return nil
}

func recordFeeTx(ctx context.Context, property models.Property, b booking) error {
	previous, err := latestCommission(ctx, property.ID, b)
	if err != nil {
		return err
	}
	var rate numeric.Decimal
	if previous.ID != 0 {
		rate = *previous.Rate
	} else {
		rate, err = commissionRate(ctx, property.ID, b)
		if err != nil {
			return err
		}
	}
	if rate.Sign() <= 0 {
		return nil
	}
	base, err := ledger.CommissionRevenue(ctx, property.ID, b.stayIDs)
	if err != nil {
		return err
	}
	if b.cap != nil && b.cap.Cmp(base) < 0 {
		base = *b.cap
	}
	if previous.ID != 0 && !previous.Reversed {
		if previous.Basis.Equal(base) {
			return nil
		}
		if err := reverseCommissionTx(ctx, previous.CommissionEntry, property.BusinessDate); err != nil {
			return err
		}
	}
	fee := base.Mul(rate).Div(numeric.FromInt(100), 2)
	if fee.Sign() <= 0 {
		return nil
	}
	return postFeeTx(ctx, property, b, base, rate, fee)
}

func commissionRate(ctx context.Context, propertyID int64, b booking) (numeric.Decimal, error) {
	return db.SelectOne[numeric.Decimal](ctx, `
        select coalesce((
            select r.rate from commission_rates r
            where r.service = ? and r.effective_from <= ?
            and exists (
                select 1 from property_commission_periods p where p.property_id = ?
                and p.service = r.service and p.cancelled_at is null
                and p.starts_on <= ? and (p.ends_on is null or p.ends_on >= ?)
            )
            order by r.effective_from desc limit 1
        ), 0)
    `, b.service, b.booked, propertyID, b.departure, b.departure)
}

type previousCommission struct {
	models.CommissionEntry
	Reversed bool
}

func latestCommission(ctx context.Context, propertyID int64, b booking) (previousCommission, error) {
	entry, err := db.SelectOne[previousCommission](ctx, `
        select e.*, exists (
            select 1 from commission_entries r where r.property_id = e.property_id and r.reverses_entry_id = e.id
        ) reversed
        from commission_entries e
        where e.property_id = ? and e.service = ? and e.kind = 'commission' and e.reverses_entry_id is null
        and e.booking_hold_id is not distinct from ?::bigint and e.stay_id is not distinct from ?::bigint
        order by e.id desc limit 1
    `, propertyID, b.service, b.holdID, b.stayID)
	if db.IsNotFound(err) {
		return previousCommission{}, nil
	}
	return entry, err
}

func reverseCommissionTx(ctx context.Context, original models.CommissionEntry, due date.Date) error {
	return appendEntryTx(ctx, models.CommissionEntry{
		PropertyID: original.PropertyID, BookingHoldID: original.BookingHoldID, StayID: original.StayID,
		Service: original.Service, Kind: original.Kind, Basis: new(original.Basis.Neg()), Rate: original.Rate,
		Amount: original.Amount.Neg(), DueDate: due, ReversesEntryID: &original.ID,
		IdempotencyKey: fmt.Sprintf("reversal:%d", original.ID),
	})
}

func postFeeTx(ctx context.Context, property models.Property, b booking, base, rate, fee numeric.Decimal) error {
	version, err := db.SelectOne[int](ctx, `
        select count(*) + 1 from commission_entries where property_id = ? and service = ? and kind = 'commission'
        and booking_hold_id is not distinct from ?::bigint and stay_id is not distinct from ?::bigint and reverses_entry_id is null
    `, property.ID, b.service, b.holdID, b.stayID)
	if err != nil {
		return err
	}
	id := b.stayID
	if b.holdID != nil {
		id = b.holdID
	}
	return appendEntryTx(ctx, models.CommissionEntry{
		PropertyID: property.ID, BookingHoldID: b.holdID, StayID: b.stayID, Service: &b.service, Kind: models.EntryCommission,
		Amount: fee.Neg(), Basis: &base, Rate: &rate, DueDate: property.BusinessDate,
		IdempotencyKey: fmt.Sprintf("commission:%s:%d:%d", b.service, *id, version),
	})
}

func appendEntryTx(ctx context.Context, e models.CommissionEntry) error {
	_, err := db.Exec(ctx, `
        insert into commission_entries (property_id, booking_hold_id, stay_id, gateway_payment_id, gateway_refund_id,
            service, kind, amount, basis, rate, due_date, reason, idempotency_key, reverses_entry_id, payout_voucher_id)
        values (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
        on conflict (property_id, idempotency_key) do nothing
    `, e.PropertyID, e.BookingHoldID, e.StayID, e.GatewayPaymentID, e.GatewayRefundID,
		e.Service, e.Kind, e.Amount, e.Basis, e.Rate, e.DueDate, e.Reason, e.IdempotencyKey, e.ReversesEntryID, e.PayoutVoucherID)
	return err
}
