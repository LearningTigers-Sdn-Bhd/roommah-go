package ledger

import (
	"context"
	"errors"
	"strings"
	"unicode/utf8"

	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/actions/core"
	"app/models"
)

var (
	ErrArAllocationAlreadyReversed = errors.New("This allocation is already reversed.")
	ErrArAllocationReasonRequired  = errors.New("Enter a reason for reversing the allocation.")
	ErrArAllocationReasonTooLong   = errors.New("Use at most 500 characters for the reversal reason.")
	ErrArPaymentHasAllocations     = errors.New("Reverse all active allocations before voiding the payment.")
	ErrArPaymentAlreadyVoid        = errors.New("This payment is already voided.")
)

func ReverseArAllocation(ctx context.Context, actor *models.User, propertyID, companyID, paymentID, allocationID int64, reason string) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		payment, err := lockArPayment(ctx, propertyID, companyID, paymentID)
		if err != nil {
			return err
		}
		allocation, err := db.SelectOne[models.ArAllocation](ctx, `select * from ar_allocations
			where property_id = ? and ar_payment_id = ? and id = ? for update`, propertyID, payment.ID, allocationID)
		if err != nil {
			return err
		}
		if err := core.RequireSupportMoneyCorrection(ctx, propertyID); err != nil {
			return err
		}
		if allocation.Status() == models.ArAllocationReversed {
			return ErrArAllocationAlreadyReversed
		}
		reason = strings.TrimSpace(reason)
		if reason == "" {
			return ErrArAllocationReasonRequired
		}
		if utf8.RuneCountInString(reason) > 500 {
			return ErrArAllocationReasonTooLong
		}
		return reverseArAllocationTx(ctx, actor, payment, allocation, reason)
	})
}

func reverseArAllocationTx(ctx context.Context, actor *models.User, payment models.ArPayment, allocation models.ArAllocation, reason string) error {
	invoice, err := lockArInvoice(ctx, payment.PropertyID, allocation.ArInvoiceID)
	if err != nil {
		return err
	}
	now := date.Now(ctx)
	if _, err := db.Exec(ctx, `update ar_allocations set reversed_at = ?, reversed_by = ?, reversal_reason = ?, updated_at = ?
		where property_id = ? and id = ?`, now, actor.ID, reason, now, payment.PropertyID, allocation.ID); err != nil {
		return err
	}
	balance, err := arInvoiceBalance(ctx, invoice)
	if err != nil {
		return err
	}
	if err := syncArInvoiceStatusTx(ctx, invoice, balance); err != nil {
		return err
	}
	return logArPayment(ctx, actor, payment, "ar_allocation.reversed", map[string]any{
		"ar_allocation_id": allocation.ID, "ar_invoice_id": invoice.ID, "amount": allocation.Amount.String(), "reason": reason,
	})
}

func VoidArPayment(ctx context.Context, actor *models.User, propertyID, companyID, paymentID int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		payment, err := lockArPayment(ctx, propertyID, companyID, paymentID)
		if err != nil {
			return err
		}
		if err := core.RequireSupportMoneyCorrection(ctx, propertyID); err != nil {
			return err
		}
		if payment.Status() == models.ArPaymentVoided {
			return ErrArPaymentAlreadyVoid
		}
		active, err := db.SelectOne[bool](ctx, `select exists (select 1 from ar_allocations
			where property_id = ? and ar_payment_id = ? and reversed_at is null)`, propertyID, paymentID)
		if err != nil {
			return err
		}
		if active {
			return ErrArPaymentHasAllocations
		}
		now := date.Now(ctx)
		if _, err := db.Exec(ctx, `update ar_payments set voided_at = ?, voided_by = ?, updated_at = ?
			where property_id = ? and id = ?`, now, actor.ID, now, propertyID, paymentID); err != nil {
			return err
		}
		return logArPayment(ctx, actor, payment, "ar_payment.voided", map[string]any{"amount": payment.Amount.String()})
	})
}
