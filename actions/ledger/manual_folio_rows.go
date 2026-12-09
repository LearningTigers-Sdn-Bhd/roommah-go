package ledger

import (
	"context"
	"database/sql"
	"fmt"
	"slices"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/models"
)

func postManualRowTx(
	ctx context.Context,
	prop *models.Property,
	actor *models.User,
	folios map[int64]models.Folio,
	staysByID map[int64]models.Stay,
	defaultFolioID int64,
	batch models.FolioManualBatch,
	floorDate *date.Date,
	index int,
	row ManualBatchRowInput,
) error {
	rowKey := strings.TrimSpace(row.Key)
	if rowKey == "" {
		rowKey = fmt.Sprintf("r%d", index)
	}
	folioID := defaultFolioID
	if row.FolioID != nil {
		folioID = *row.FolioID
	}
	folio, ok := folios[folioID]
	if !ok {
		return sql.ErrNoRows
	}
	if folio.Status != models.FolioOpen {
		return ErrFolioNotOpen
	}
	serviceDate := row.ServiceDate
	if serviceDate.IsZero() {
		serviceDate = prop.BusinessDate
	}
	if serviceDate.After(prop.BusinessDate) {
		return ErrChargeServiceDateInvalid
	}
	switch row.Type {
	case ManualRowCharge:
		return postManualChargeRowTx(ctx, prop, actor, folio, staysByID, batch, floorDate, serviceDate, rowKey, row)
	case ManualRowPayment:
		return postManualPaymentRowTx(ctx, prop, actor, folio, batch, floorDate, serviceDate, rowKey, row)
	case ManualRowRefund:
		return postManualRefundRowTx(ctx, prop, actor, folios, batch, serviceDate, rowKey, row)
	default:
		return ErrManualRowTypeInvalid
	}
}

func postManualChargeRowTx(
	ctx context.Context,
	prop *models.Property,
	actor *models.User,
	folio models.Folio,
	staysByID map[int64]models.Stay,
	batch models.FolioManualBatch,
	floorDate *date.Date,
	serviceDate date.Date,
	rowKey string,
	row ManualBatchRowInput,
) error {
	if floorDate != nil && serviceDate.Before(*floorDate) {
		return ErrServiceDateBeforeGoLive
	}
	var targetStayID int64
	if folio.StayID != nil {
		targetStayID = *folio.StayID
	} else if row.StayID != nil {
		targetStayID = *row.StayID
	} else {
		return ErrManualUnitRequired
	}
	stay, ok := staysByID[targetStayID]
	if !ok {
		return sql.ErrNoRows
	}
	if stay.Status != models.StayCheckedIn && stay.Status != models.StayCheckedOut {
		return ErrStayNotPostable
	}
	qty := row.Quantity
	if qty == 0 {
		qty = 1
	}
	if qty < 1 || qty > 999 {
		return ErrChargeQuantityInvalid
	}
	if row.Amount.Sign() <= 0 || !row.Amount.Equal(row.Amount.Round(2)) {
		return ErrChargeAmountInvalid
	}
	item, desc, unitAmt, err := resolveManualChargeItem(ctx, prop.ID, ManualChargeInput{
		ChargeItemID: row.ChargeItemID, Description: row.Description, Quantity: qty, UnitAmount: row.Amount,
	})
	if err != nil {
		return err
	}
	taxes, err := resolveManualRowTaxes(ctx, prop, stay, item, row.TaxIDs, row.OverrideTaxes)
	if err != nil {
		return err
	}
	src := "stay"
	_, err = writeFolioChargeLinesWithMeta(ctx, prop, actor, folio.ID, &src, &stay.ID, item, desc, qty, unitAmt, serviceDate, "manual:"+batch.IdempotencyKey+":"+rowKey, taxes, new(batch.ID), false)
	return err
}

func resolveManualRowTaxes(ctx context.Context, prop *models.Property, stay models.Stay, item *models.ChargeItem, taxIDs []int64, override bool) ([]models.Tax, error) {
	if !override {
		return TaxesForStayItem(ctx, prop, stay, item)
	}
	if len(taxIDs) == 0 {
		return []models.Tax{}, nil
	}
	unique := slices.Compact(slices.Sorted(slices.Values(taxIDs)))
	taxes, err := db.Select[models.Tax](ctx, "select * from taxes where property_id = ? and enabled and id = any(?) order by id", prop.ID, unique)
	if err != nil {
		return nil, err
	}
	if len(taxes) != len(unique) {
		return nil, ErrTaxNotAvailable
	}
	return guestTaxes(ctx, prop, stay, taxes, nil, true)
}

func postManualPaymentRowTx(
	ctx context.Context,
	prop *models.Property,
	actor *models.User,
	folio models.Folio,
	batch models.FolioManualBatch,
	floorDate *date.Date,
	serviceDate date.Date,
	rowKey string,
	row ManualBatchRowInput,
) error {
	purpose := row.Purpose
	if purpose == "" {
		purpose = models.PurposeSettlement
	}
	if err := validateManualPaymentPurpose(folio, purpose); err != nil {
		return err
	}
	payInput := RecordPaymentInput{
		PaymentMethodID: row.PaymentMethodID, Purpose: purpose, Amount: row.Amount.Round(2),
		ReceivedOn: &serviceDate, ServiceDate: &serviceDate, ManualBatchID: new(batch.ID),
		Reference: row.Reference, IdempotencyKey: batch.IdempotencyKey + ":" + rowKey,
	}
	if err := validatePaymentInput(prop, payInput); err != nil {
		return err
	}
	methodCfg, methodKind, methodLabel, err := resolvePaymentMethod(ctx, prop.ID, payInput)
	if err != nil {
		return err
	}
	if floorDate != nil && serviceDate.Before(*floorDate) && methodKind != models.PaymentOldSystem {
		return ErrServiceDateBeforeGoLive
	}
	quote, err := QuotePayment(ctx, prop, methodCfg, payInput.Amount)
	if err != nil {
		return err
	}
	var stayID int64
	if folio.StayID != nil {
		stayID = *folio.StayID
	}
	_, err = WritePaymentLedger(ctx, prop, actor, folio, stayID, methodCfg, methodKind, methodLabel, quote, payInput, serviceDate, "payment:"+payInput.IdempotencyKey)
	return err
}

func validateManualPaymentPurpose(folio models.Folio, purpose models.PaymentPurpose) error {
	if purpose != models.PurposeAdvance && purpose != models.PurposeSettlement && purpose != models.PurposeSecurityDeposit {
		return ErrPurposeInvalid
	}
	if folio.StayID != nil {
		return nil
	}
	if folio.MasterStayGroupID != nil {
		if purpose == models.PurposeSecurityDeposit {
			return ErrDepositOnUnitOnly
		}
		return nil
	}
	if purpose != models.PurposeSettlement {
		return ErrPurposeNotOffered
	}
	return nil
}

func postManualRefundRowTx(
	ctx context.Context,
	prop *models.Property,
	actor *models.User,
	folios map[int64]models.Folio,
	batch models.FolioManualBatch,
	serviceDate date.Date,
	rowKey string,
	row ManualBatchRowInput,
) error {
	if row.PaymentID == nil {
		return ErrNotRefundable
	}
	if row.Amount.Sign() <= 0 || !row.Amount.Equal(row.Amount.Round(2)) {
		return ErrAmountInvalid
	}
	orig, err := db.SelectOne[models.Payment](ctx, "select * from payments where property_id = ? and id = ? for update", prop.ID, *row.PaymentID)
	if db.IsNotFound(err) {
		return sql.ErrNoRows
	}
	if err != nil {
		return err
	}
	folio, ok := folios[orig.FolioID]
	if !ok {
		return sql.ErrNoRows
	}
	if folio.Status != models.FolioOpen {
		return ErrFolioNotOpen
	}
	if orig.RefundOfID != nil || orig.Status != models.PaymentCompleted {
		return ErrNotRefundable
	}
	_, err = refundOnFolioTx(ctx, prop, actor, folio, orig, RefundPaymentInput{
		Amount: row.Amount.Round(2), Reference: row.Reference, ServiceDate: &serviceDate,
		ManualBatchID: new(batch.ID), IdempotencyKey: batch.IdempotencyKey + ":" + rowKey,
	}, "refund:"+batch.IdempotencyKey+":"+rowKey)
	return err
}
