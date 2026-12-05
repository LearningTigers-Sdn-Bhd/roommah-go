package commissions

import (
	"context"
	"encoding/json"

	"go.laravel.com/crypt"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions/core"
	"app/models"
)

func PayoutsVisible(ctx context.Context, propertyID int64) (bool, error) {
	today := malaysiaDate(date.Now(ctx))
	return db.SelectOne[bool](ctx, `
        select exists (select 1 from payout_vouchers where property_id = ? and status <> 'draft') or exists (
            select 1 from property_commission_periods where property_id = ? and cancelled_at is null
            and starts_on <= ? and (ends_on is null or ends_on >= ?)
        )
    `, propertyID, propertyID, today, today)
}

func Voucher(ctx context.Context, propertyID, voucherID int64, showDraft bool) (models.PayoutVoucher, error) {
	q := model.Query[models.PayoutVoucher]().WhereEq("property_id", propertyID)
	if !showDraft {
		q = q.WhereIn("status", []models.PayoutVoucherStatus{models.VoucherApproved, models.VoucherPaid, models.VoucherCarriedForward})
	}
	return q.Find(ctx, voucherID)
}

func VoucherBankDetails(ctx context.Context, v models.PayoutVoucher) (VoucherBank, error) {
	if v.Snapshot != nil {
		var snapshot struct{ Bank VoucherBank }
		err := json.Unmarshal([]byte(*v.Snapshot), &snapshot)
		return snapshot.Bank, err
	}
	account, err := PayoutAccount(ctx, v.PropertyID)
	if db.IsNotFound(err) {
		return VoucherBank{}, nil
	}
	return VoucherBank{account.BankName, account.Beneficiary, account.LastFour, account.EncryptedAccount}, err
}

func RevealVoucherAccount(ctx context.Context, v models.PayoutVoucher, actor *models.User) (string, error) {
	if v.Status != models.VoucherApproved {
		return "", ErrVoucherState
	}
	account, err := VoucherBankDetails(ctx, v)
	if err != nil || account.EncryptedAccount == "" {
		return "", err
	}
	plain, err := crypt.DecryptString(ctx, account.EncryptedAccount)
	if err != nil {
		return "", err
	}
	err = core.LogActivity(ctx, &v.PropertyID, actor, "payout.bank_revealed", "payout_voucher", v.ID, nil)
	return plain, err
}

type PayoutSummary struct {
	NextAmount numeric.Decimal       `json:"next_amount"`
	NextDate   date.Date             `json:"next_date"`
	LastPaid   *models.PayoutVoucher `json:"last_paid"`
}

func Summary(ctx context.Context, propertyID int64) (PayoutSummary, error) {
	var summary PayoutSummary
	q := model.Query[models.PayoutVoucher]().WhereEq("property_id", propertyID)
	paid, err := q.WhereEq("status", models.VoucherPaid).OrderByDesc("paid_on").OrderByDesc("id").First(ctx)
	if err == nil {
		summary.LastPaid = &paid
	} else if !db.IsNotFound(err) {
		return summary, err
	}
	open, err := q.WhereIn("status", []models.PayoutVoucherStatus{models.VoucherDraft, models.VoucherApproved}).OrderBy("due_on").First(ctx)
	if err == nil {
		summary.NextAmount, summary.NextDate = open.Amount, open.DueOn
		return summary, nil
	}
	if !db.IsNotFound(err) {
		return summary, err
	}
	cutoff := CurrentCycle(ctx).AddMonths(1)
	summary.NextDate = payoutDate(cutoff)
	summary.NextAmount, err = db.SelectOne[numeric.Decimal](ctx, `
        select coalesce(sum(amount), 0) from commission_entries where property_id = ? and due_date <= ?
        and payout_voucher_id is null
    `, propertyID, cutoff)
	return summary, err
}

func PayoutAccount(ctx context.Context, propertyID int64) (models.PropertyPayoutAccount, error) {
	return db.SelectOne[models.PropertyPayoutAccount](ctx, "select * from property_payout_accounts where property_id = ?", propertyID)
}
