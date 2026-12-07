package ledger

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/numeric"

	"app/actions/core"
	"app/models"
	"app/services"
)

var ErrCreditNotRefundable = errors.New("This folio has no credit to give back, or the amount is more than the credit or than its payments still hold.")

type heldPayment struct {
	payment   models.Payment
	available numeric.Decimal
}

type reservedOnlineRefund struct {
	refund  models.GatewayRefund
	gateway models.GatewayPayment
}

// RefundFolioCredit gives back the credit of an open folio without a check-out. The parts come from the payments the
// folio still holds: the newest first, because an overpayment is usually the latest, and security deposits last,
// because the guest is still in house. Each part uses the key `{key}:{payment id}`; sending the key again writes
// nothing. Online parts are reserved with the rest and sent to Curlec after the commit. It returns the parts written.
func RefundFolioCredit(ctx context.Context, prop *models.Property, actor *models.User, stayID int64, input RefundPaymentInput) (int, error) {
	if input.Amount.Sign() <= 0 || !input.Amount.Equal(input.Amount.Round(2)) {
		return 0, ErrAmountInvalid
	}
	input.IdempotencyKey = strings.TrimSpace(input.IdempotencyKey)
	var folio models.Folio
	var online []reservedOnlineRefund
	parts, err := db.TransactionValue(ctx, func(ctx context.Context) (int, error) {
		var err error
		if folio, err = lockCreditFolio(ctx, prop, stayID); err != nil {
			return 0, err
		}
		if done, err := creditRefundReplayed(ctx, prop.ID, folio.ID, input.IdempotencyKey); err != nil || done {
			return 0, err
		}
		pool, err := creditRefundPool(ctx, prop.ID, folio.ID, input.Amount)
		if err != nil {
			return 0, err
		}
		online, err = refundCreditParts(ctx, prop, actor, folio, pool, input)
		return len(pool), err
	})
	if err != nil {
		return 0, err
	}
	for _, r := range online {
		if _, err := SubmitOnlineRefund(ctx, prop, actor, r.refund, r.gateway, folio); err != nil {
			return parts, err
		}
	}
	return parts, nil
}

func lockCreditFolio(ctx context.Context, prop *models.Property, stayID int64) (models.Folio, error) {
	if err := core.RequireSupportMoneyCorrection(ctx, prop.ID); err != nil {
		return models.Folio{}, err
	}
	if err := EnsureBusinessDateOpen(ctx, prop.ID, prop.BusinessDate); err != nil {
		return models.Folio{}, err
	}
	folio, err := lockActiveFolio(ctx, prop.ID, stayID)
	if err == nil && folio.Status != models.FolioOpen {
		err = ErrFolioNotOpen
	}
	return folio, err
}

func creditRefundReplayed(ctx context.Context, propertyID, folioID int64, key string) (bool, error) {
	return db.SelectOne[bool](ctx, `select exists(select 1 from folio_lines where folio_id = ? and idempotency_key like ?)
		or exists(select 1 from gateway_refunds where property_id = ? and idempotency_key like ?)`,
		folioID, "refund:"+key+":%", propertyID, key+":%")
}

// creditRefundPool picks the payments that give back the amount, in refund order, each with the part it gives.
func creditRefundPool(ctx context.Context, propertyID, folioID int64, amount numeric.Decimal) ([]heldPayment, error) {
	balance, err := db.SelectOne[numeric.Decimal](ctx, "select coalesce(sum(amount), 0) from folio_lines where folio_id = ?", folioID)
	if err != nil {
		return nil, err
	}
	if balance.Neg().Cmp(amount) < 0 {
		return nil, ErrCreditNotRefundable
	}
	payments, err := db.Select[models.Payment](ctx, `select * from payments where property_id = ? and folio_id = ? and refund_of_id is null
		and status = ? order by purpose = ?, id desc for update`, propertyID, folioID, models.PaymentCompleted, models.PurposeSecurityDeposit)
	if err != nil {
		return nil, err
	}
	left := amount
	var pool []heldPayment
	for _, p := range payments {
		if left.Sign() == 0 {
			break
		}
		available, err := RemainingRefundableAmountTx(ctx, p)
		if err != nil {
			return nil, err
		}
		if available.Sign() <= 0 {
			continue
		}
		part := left
		if available.Cmp(left) < 0 {
			part = available
		}
		pool = append(pool, heldPayment{payment: p, available: part})
		left = left.Sub(part)
	}
	if left.Sign() > 0 {
		return nil, ErrCreditNotRefundable
	}
	return pool, nil
}

func refundCreditParts(ctx context.Context, prop *models.Property, actor *models.User, folio models.Folio, pool []heldPayment, input RefundPaymentInput) ([]reservedOnlineRefund, error) {
	var online []reservedOnlineRefund
	for _, held := range pool {
		part := input
		part.Amount = held.available
		key := fmt.Sprintf("%s:%d", input.IdempotencyKey, held.payment.ID)
		if held.payment.Method != models.PaymentOnline {
			if _, err := refundOnFolioTx(ctx, prop, actor, folio, held.payment, part, "refund:"+key); err != nil {
				return nil, err
			}
			continue
		}
		if input.TargetMethodID != nil {
			return nil, ErrOnlineRefundOnly
		}
		gr, gp, err := createPendingGatewayRefundTx(ctx, prop.ID, actor, folio.ID, held.payment, key, part)
		if err != nil {
			return nil, err
		}
		if gateway, _, _ := services.From(ctx).CurlecFor(models.GatewayMode(gp.Mode)); gateway == nil {
			return nil, ErrCurlecNotConfigured
		}
		if err := core.RecordSupportCorrection(ctx, prop, &folio, models.SupportOnlineRefund, gr.Amount); err != nil {
			return nil, err
		}
		online = append(online, reservedOnlineRefund{refund: gr, gateway: gp})
	}
	return online, nil
}
