package commissions

import (
	"context"
	"fmt"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/numeric"

	"app/models"
)

func CurrentCycle(ctx context.Context) date.Date {
	today := malaysiaDate(date.Now(ctx))
	month := date.Of(time.Date(today.In(time.UTC).Year(), today.In(time.UTC).Month(), 15, 0, 0, 0, 0, time.UTC))
	if !today.After(month) {
		return month.AddMonths(-1)
	}
	return month
}

func GenerateVoucher(ctx context.Context, propertyID int64, cutoff date.Date) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		property, err := lockPropertyTx(ctx, propertyID)
		if err != nil {
			return err
		}
		return generateVoucherTx(ctx, property, cutoff)
	})
}

func generateVoucherTx(ctx context.Context, property models.Property, cutoff date.Date) error {
	summary, err := db.SelectOne[struct {
		Total numeric.Decimal
		Count int
	}](ctx, `
        select coalesce(sum(amount), 0) total, count(*) from commission_entries
        where property_id = ? and due_date <= ? and payout_voucher_id is null
    `, property.ID, cutoff)
	if err != nil || summary.Count == 0 {
		return err
	}
	voucher := models.PayoutVoucher{
		PropertyID: property.ID, Number: fmt.Sprintf("PV-%s-%s", cutoff.Format("200601"), property.Code),
		PeriodStart: cutoff.AddMonths(-1).AddDays(1), PeriodEnd: cutoff, DueOn: payoutDate(cutoff),
		Amount: summary.Total, Status: models.VoucherDraft,
	}
	voucher.ID, err = db.SelectOne[int64](ctx, `
        insert into payout_vouchers (property_id, number, period_start, period_end, due_on, amount, status)
        values (?, ?, ?, ?, ?, ?, ?) on conflict (property_id, period_end) do nothing returning id
    `, voucher.PropertyID, voucher.Number, voucher.PeriodStart, voucher.PeriodEnd, voucher.DueOn, voucher.Amount, voucher.Status)
	if db.IsNotFound(err) {
		return nil
	}
	if err != nil {
		return err
	}
	if _, err := db.Exec(ctx, `
        update commission_entries set payout_voucher_id = ?
        where property_id = ? and due_date <= ? and payout_voucher_id is null
    `, voucher.ID, property.ID, cutoff); err != nil {
		return err
	}
	return carrySmallBalanceTx(ctx, voucher)
}

func payoutDate(cutoff date.Date) date.Date {
	due := cutoff.AddMonths(1).AddDays(1 - cutoff.In(time.UTC).Day())
	switch due.Weekday() {
	case time.Saturday:
		return due.AddDays(2)
	case time.Sunday:
		return due.AddDays(1)
	}
	return due
}

func carrySmallBalanceTx(ctx context.Context, voucher models.PayoutVoucher) error {
	if voucher.Amount.Sign() >= 0 || voucher.Amount.Cmp(numeric.FromInt(-50)) <= 0 {
		return nil
	}
	previous, err := db.Select[models.PayoutVoucherStatus](ctx, `
        select status from payout_vouchers where property_id = ? and period_end < ?
        order by period_end desc limit 2
    `, voucher.PropertyID, voucher.PeriodEnd)
	if err != nil {
		return err
	}
	if len(previous) == 2 && previous[0] == models.VoucherCarriedForward && previous[1] == models.VoucherCarriedForward {
		return nil
	}
	entry := models.CommissionEntry{PropertyID: voucher.PropertyID, Kind: models.EntryCarriedForward,
		Amount: voucher.Amount.Neg(), DueDate: voucher.PeriodEnd, PayoutVoucherID: &voucher.ID,
		IdempotencyKey: fmt.Sprintf("carried-out:%d", voucher.ID)}
	if err := appendEntryTx(ctx, entry); err != nil {
		return err
	}
	entry.Amount, entry.PayoutVoucherID = voucher.Amount, nil
	entry.DueDate, entry.IdempotencyKey = voucher.PeriodEnd.AddDays(1), fmt.Sprintf("carried:%d", voucher.ID)
	if err := appendEntryTx(ctx, entry); err != nil {
		return err
	}
	_, err = db.Exec(ctx, "update payout_vouchers set status = ? where property_id = ? and id = ?",
		models.VoucherCarriedForward, voucher.PropertyID, voucher.ID)
	return err
}
