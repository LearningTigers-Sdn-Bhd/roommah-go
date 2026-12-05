package commissions

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"unicode"

	"go.laravel.com/crypt"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/numeric"

	"app/actions/core"
	"app/models"
)

var ErrVoucherState = errors.New("The voucher has already moved to a different status.")
var ErrMissingPayoutAccount = errors.New("Save a payout bank account for this property before approving.")
var ErrTransfer = errors.New("Enter a transfer reference and a date no later than today.")
var ErrAdjustment = errors.New("Enter a nonzero amount, a reason, and a request reference.")
var ErrAccount = errors.New("Enter a bank name, account holder and account number.")

func ApproveVoucher(ctx context.Context, propertyID, voucherID int64, actor *models.User) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		voucher, err := lockVoucherTx(ctx, propertyID, voucherID)
		if err != nil {
			return err
		}
		if voucher.Status == models.VoucherApproved {
			return nil
		}
		if voucher.Status != models.VoucherDraft {
			return ErrVoucherState
		}
		snapshot, err := approvalSnapshot(ctx, voucher)
		if err != nil {
			return err
		}
		if _, err := db.Exec(ctx, `
            update payout_vouchers set status = 'approved', approved_by = ?, approved_at = ?, snapshot = ?::jsonb
            where property_id = ? and id = ?
        `, actor.ID, date.Now(ctx), snapshot, propertyID, voucherID); err != nil {
			return err
		}
		return core.LogActivity(ctx, &propertyID, actor, "payout.approved", "payout_voucher", voucherID, nil)
	})
}

func PayVoucher(ctx context.Context, propertyID, voucherID int64, actor *models.User, paid date.Date, reference string) error {
	reference = strings.TrimSpace(reference)
	if paid.IsZero() || paid.After(malaysiaDate(date.Now(ctx))) || reference == "" || len(reference) > 120 {
		return ErrTransfer
	}
	return db.Transaction(ctx, func(ctx context.Context) error {
		voucher, err := lockVoucherTx(ctx, propertyID, voucherID)
		if err != nil {
			return err
		}
		if voucher.Status == models.VoucherPaid && *voucher.PaidOn == paid && *voucher.PaidReference == reference {
			return nil
		}
		if voucher.Status != models.VoucherApproved {
			return ErrVoucherState
		}
		if _, err := db.Exec(ctx, `
            update payout_vouchers set status = 'paid', paid_by = ?, paid_on = ?, paid_reference = ?
            where property_id = ? and id = ?
        `, actor.ID, paid, reference, propertyID, voucherID); err != nil {
			return err
		}
		return core.LogActivity(ctx, &propertyID, actor, "payout.paid", "payout_voucher", voucherID,
			map[string]any{"paid_on": paid, "reference": reference})
	})
}

func AdjustVoucher(ctx context.Context, propertyID, voucherID int64, actor *models.User, amount numeric.Decimal, reason, key string) error {
	reason, key = strings.TrimSpace(reason), strings.TrimSpace(key)
	if amount.IsZero() || !amount.Round(2).Equal(amount) || reason == "" || len(reason) > 500 || key == "" || len(key) > 120 {
		return ErrAdjustment
	}
	return db.Transaction(ctx, func(ctx context.Context) error {
		voucher, err := lockVoucherTx(ctx, propertyID, voucherID)
		if err != nil {
			return err
		}
		if voucher.Status != models.VoucherDraft {
			return ErrVoucherState
		}
		return adjustVoucherTx(ctx, voucher, actor, amount, reason, key)
	})
}

func adjustVoucherTx(ctx context.Context, v models.PayoutVoucher, actor *models.User, amount numeric.Decimal, reason, key string) error {
	key = fmt.Sprintf("adjustment:%d:%s", v.ID, key)
	id, err := db.SelectOne[int64](ctx, `
        insert into commission_entries (property_id, kind, amount, due_date, reason, idempotency_key, payout_voucher_id)
        values (?, 'adjustment', ?, ?, ?, ?, ?) on conflict (property_id, idempotency_key) do nothing returning id
    `, v.PropertyID, amount, v.PeriodEnd, reason, key, v.ID)
	if db.IsNotFound(err) {
		return nil
	}
	if err != nil {
		return err
	}
	if _, err := db.Exec(ctx, "update payout_vouchers set amount = amount + ? where property_id = ? and id = ?",
		amount, v.PropertyID, v.ID); err != nil {
		return err
	}
	return core.LogActivity(ctx, &v.PropertyID, actor, "payout.adjusted", "commission_entry", id,
		map[string]any{"amount": amount, "voucher_id": v.ID})
}

type VoucherBank struct {
	BankName         string `json:"bank_name"`
	Beneficiary      string `json:"beneficiary"`
	LastFour         string `json:"last_four"`
	EncryptedAccount string `json:"encrypted_account"`
}

func approvalSnapshot(ctx context.Context, v models.PayoutVoucher) (string, error) {
	account, err := PayoutAccount(ctx, v.PropertyID)
	if err != nil && !db.IsNotFound(err) {
		return "", err
	}
	if db.IsNotFound(err) && v.Amount.Sign() > 0 {
		return "", ErrMissingPayoutAccount
	}
	snapshot, err := json.Marshal(struct {
		Bank   VoucherBank     `json:"bank"`
		Amount numeric.Decimal `json:"amount"`
	}{
		Bank:   VoucherBank{account.BankName, account.Beneficiary, account.LastFour, account.EncryptedAccount},
		Amount: v.Amount,
	})
	return string(snapshot), err
}

func lockVoucherTx(ctx context.Context, propertyID, voucherID int64) (models.PayoutVoucher, error) {
	return db.SelectOne[models.PayoutVoucher](ctx, "select * from payout_vouchers where property_id = ? and id = ? for update",
		propertyID, voucherID)
}

func SavePayoutAccount(ctx context.Context, propertyID int64, actor *models.User, bank, beneficiary, account string) error {
	bank, beneficiary = strings.TrimSpace(bank), strings.TrimSpace(beneficiary)
	account = strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) || r == '-' {
			return -1
		}
		return r
	}, account)
	if bank == "" || len(bank) > 120 || beneficiary == "" || len(beneficiary) > 120 || len(account) < 5 || len(account) > 32 ||
		strings.IndexFunc(account, func(r rune) bool { return r < '0' || r > '9' }) >= 0 {
		return ErrAccount
	}
	encrypted, err := crypt.EncryptString(ctx, account)
	if err != nil {
		return err
	}
	return db.Transaction(ctx, func(ctx context.Context) error {
		if _, err := db.Exec(ctx, `
            insert into property_payout_accounts (property_id, bank_name, beneficiary, encrypted_account, last_four)
            values (?, ?, ?, ?, ?) on conflict (property_id) do update set
            bank_name = excluded.bank_name, beneficiary = excluded.beneficiary,
            encrypted_account = excluded.encrypted_account, last_four = excluded.last_four
        `, propertyID, bank, beneficiary, encrypted, account[len(account)-4:]); err != nil {
			return err
		}
		return core.LogActivity(ctx, &propertyID, actor, "payout.bank_changed", "property", propertyID, nil)
	})
}
