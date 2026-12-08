package ledger

import (
	"context"
	"fmt"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/numeric"

	"app/actions/core"
	"app/models"
)

func (s *groupCheckOutState) runMovesAndOnePayment(ctx context.Context) error {
	if s.input.OnePayment != nil {
		if payerBal, err := FolioBalance(ctx, s.payerFolio.ID); err != nil {
			return err
		} else if payerBal.Sign() > 0 {
			s.pool = s.pool.Add(payerBal)
		}
	}
	for _, row := range s.input.Rows {
		pooled := s.input.OnePayment != nil && row.Choice == GroupChoiceCollect && row.StayID != s.input.OnePayment.PayerStayID
		if row.Choice != GroupChoiceMove && !pooled {
			continue
		}
		target := s.master
		if pooled {
			target = s.payerFolio
		}
		if target == nil {
			if row.Choice == GroupChoiceMove {
				return ErrGroupNoMasterFolio
			}
			return ErrGroupInvalidPayer
		}
		moved, err := s.moveStayChargesAndRefundHeld(ctx, row.StayID, target.ID)
		if err != nil {
			return err
		}
		s.handled[row.StayID] = true
		if row.Choice == GroupChoiceMove {
			s.result.MovedToMaster = s.result.MovedToMaster.Add(moved).Round(2)
		} else {
			s.pool = s.pool.Add(moved).Round(2)
		}
	}
	if s.input.OnePayment != nil {
		return s.takeOnePaymentTx(ctx)
	}
	return nil
}

func (s *groupCheckOutState) moveStayChargesAndRefundHeld(ctx context.Context, stayID, targetFolioID int64) (numeric.Decimal, error) {
	zero := numeric.FromInt(0).Round(2)
	folio, err := lockActiveFolio(ctx, s.prop.ID, stayID)
	if db.IsNotFound(err) {
		return zero, nil
	}
	if err != nil {
		return zero, err
	}
	if folio.Status != models.FolioOpen {
		return zero, ErrFolioNotOpen
	}
	lines, err := db.Select[models.FolioLine](ctx, `
		select l.* from folio_lines l
		where l.folio_id = ? and l.kind = 'charge' and l.parent_line_id is null and l.reversal_of_id is null
			and not exists (select 1 from folio_lines r where r.reversal_of_id = l.id)
		order by l.id
	`, folio.ID)
	if err != nil {
		return zero, err
	}
	if len(lines) == 0 {
		bal, err := FolioBalance(ctx, folio.ID)
		if err != nil {
			return zero, err
		}
		if !bal.IsZero() {
			return zero, ErrNothingToMove
		}
		return zero, nil
	}
	refundable, err := totalRefundableHeldTx(ctx, s.prop.ID, folio.ID)
	if err != nil {
		return zero, err
	}
	if refundable.Sign() > 0 && !s.input.CanRefund {
		return zero, ErrGroupPermissionRequired
	}
	moved, err := transferLines(ctx, s.prop, s.actor, targetFolioID, lines, core.RandomHexToken(8))
	if err != nil {
		return zero, err
	}
	if refundable.Sign() > 0 {
		if err := s.refundOnUnitFolioTx(ctx, folio, refundable, fmt.Sprintf("%s:%d:held", s.input.IdempotencyKey, stayID)); err != nil {
			return zero, err
		}
	}
	return moved.Round(2), nil
}

func (s *groupCheckOutState) takeOnePaymentTx(ctx context.Context) error {
	op := s.input.OnePayment
	if !s.input.CanCollect {
		return ErrGroupPermissionRequired
	}
	lineKey := fmt.Sprintf("payment:%s:all", s.input.IdempotencyKey)
	if exists, err := db.SelectOne[bool](ctx, "select exists(select 1 from folio_lines where idempotency_key = ?)", lineKey); err != nil || exists {
		return err
	}
	expected, err := numeric.Parse(strings.TrimSpace(op.Amount))
	if err != nil || expected.Sign() <= 0 || !expected.Equal(expected.Round(2)) {
		return ErrAmountInvalid
	}
	if !s.pool.Round(2).Equal(expected.Round(2)) {
		return ErrOnePaymentAmountChanged
	}
	ref := core.TrimOptional(&op.Reference)
	payInput := RecordPaymentInput{
		PaymentMethodID: op.PaymentMethodID, Purpose: models.PurposeSettlement,
		Amount: expected.Round(2), Reference: ref, IdempotencyKey: s.input.IdempotencyKey + ":all",
	}
	if err := validatePaymentInput(s.prop, payInput); err != nil {
		return err
	}
	methodCfg, methodKind, methodLabel, err := resolvePaymentMethod(ctx, s.prop.ID, payInput)
	if err != nil {
		return err
	}
	quote, err := QuotePayment(ctx, s.prop, methodCfg, payInput.Amount)
	if err != nil {
		return err
	}
	res, err := WritePaymentLedger(ctx, s.prop, s.actor, *s.payerFolio, op.PayerStayID, methodCfg, methodKind, methodLabel, quote, payInput, s.prop.BusinessDate, lineKey)
	if err != nil {
		return err
	}
	if !res.Replayed {
		s.result.Collected = s.result.Collected.Add(expected.Round(2)).Round(2)
	}
	return nil
}

func (s *groupCheckOutState) collectOnUnitFolioTx(ctx context.Context, stay models.Stay, row GroupCheckOutRowInput) error {
	key := fmt.Sprintf("%s:%d:collect", s.input.IdempotencyKey, stay.ID)
	lineKey := "payment:" + key
	if _, ok, err := FindRecordedPayment(ctx, s.prop.ID, stay.ID, lineKey); err != nil || ok {
		return err
	}
	amount, err := numeric.Parse(strings.TrimSpace(row.Amount))
	if err != nil || amount.Sign() <= 0 || !amount.Equal(amount.Round(2)) {
		return ErrAmountInvalid
	}
	payInput := RecordPaymentInput{
		PaymentMethodID: row.PaymentMethodID, Purpose: models.PurposeSettlement,
		Amount: amount.Round(2), Reference: core.TrimOptional(&row.Reference), IdempotencyKey: key,
	}
	if err := validatePaymentInput(s.prop, payInput); err != nil {
		return err
	}
	methodCfg, methodKind, methodLabel, err := resolvePaymentMethod(ctx, s.prop.ID, payInput)
	if err != nil {
		return err
	}
	quote, err := QuotePayment(ctx, s.prop, methodCfg, payInput.Amount)
	if err != nil {
		return err
	}
	folio, err := FindOrCreateFolio(ctx, s.prop, &stay)
	if err != nil {
		return err
	}
	if folio.Status != models.FolioOpen {
		return ErrFolioNotOpen
	}
	res, err := WritePaymentLedger(ctx, s.prop, s.actor, folio, stay.ID, methodCfg, methodKind, methodLabel, quote, payInput, s.prop.BusinessDate, lineKey)
	if err != nil {
		return err
	}
	if !res.Replayed {
		s.result.Collected = s.result.Collected.Add(amount.Round(2)).Round(2)
	}
	return nil
}

func (s *groupCheckOutState) refundOnUnitFolioTx(ctx context.Context, folio models.Folio, amount numeric.Decimal, key string) error {
	if done, err := creditRefundReplayed(ctx, s.prop.ID, folio.ID, key); err != nil || done {
		return err
	}
	pool, err := creditRefundPool(ctx, s.prop.ID, folio.ID, amount)
	if err != nil {
		return err
	}
	reason := "Group check-out refund"
	online, err := refundCreditParts(ctx, s.prop, s.actor, folio, pool, RefundPaymentInput{
		Amount: amount, Reason: &reason, IdempotencyKey: key,
	})
	if err != nil {
		return err
	}
	for _, item := range online {
		s.online = append(s.online, groupOnlineRefund{folio: folio, refund: item})
	}
	s.result.Refunded = s.result.Refunded.Add(amount).Round(2)
	return nil
}
