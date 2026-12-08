package ledger

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions/access"
	"app/actions/core"
	"app/models"
)

var (
	ErrNothingChanged          = errors.New("change at least one field before saving")
	ErrEditInvalid             = errors.New("description is required and must be at most 120 characters")
	ErrNightLineUseChangePrice = errors.New("change a room night's rate using Change price")
	ErrNetAmountChanged        = errors.New("recalculating taxes would change the charge's net amount; edit the line instead")
	ErrTaxUnchanged            = errors.New("taxes already match the item's current settings")
)

type EditFolioLineInput struct {
	Description    string
	UnitAmount     numeric.Decimal
	Quantity       int
	TaxIDs         []int64
	Reason         string
	ReasonOption   models.ManualFolioReason
	ReasonDetails  string
	IdempotencyKey string
}

type EditFolioLinePreview struct {
	BeforeNet   string `json:"beforeNet"`
	BeforeTax   string `json:"beforeTax"`
	BeforeTotal string `json:"beforeTotal"`
	AfterNet    string `json:"afterNet"`
	AfterTax    string `json:"afterTax"`
	AfterTotal  string `json:"afterTotal"`
	Difference  string `json:"difference"`
}

type EditFolioLineResult struct {
	Batch    models.FolioManualBatch
	Lines    []models.FolioLine
	Replayed bool
}

type editLinePlan struct {
	folio   models.Folio
	source  models.FolioLine
	desc    string
	unitAmt numeric.Decimal
	qty     int
	taxes   []models.Tax
	taxRes  access.TaxResult
	preview EditFolioLinePreview
}

// PreviewEditFolioLine validates an edit to a posted charge and computes before/after totals without writing.
func PreviewEditFolioLine(ctx context.Context, prop *models.Property, stayID, lineID int64, input EditFolioLineInput) (EditFolioLinePreview, error) {
	folio, source, err := lockLineForManualAction(ctx, prop, stayID, lineID, false)
	if err != nil {
		return EditFolioLinePreview{}, err
	}
	plan, err := planEditFolioLine(ctx, prop, folio, source, input)
	if err != nil {
		return EditFolioLinePreview{}, err
	}
	return plan.preview, nil
}

// EditFolioLine reverses a posted non-night charge and posts a replacement with the new values, preserving service_date and migrated.
func EditFolioLine(ctx context.Context, prop *models.Property, actor *models.User, stayID, lineID int64, input EditFolioLineInput) (EditFolioLineResult, error) {
	reason := models.ResolveManualReasonText(input.ReasonOption, input.ReasonDetails, input.Reason)
	if reason == "" || len([]rune(reason)) > 500 {
		return EditFolioLineResult{}, ErrManualReasonRequired
	}
	key := strings.TrimSpace(input.IdempotencyKey)
	if key == "" {
		key = "edit-batch:" + core.RandomHexToken(12)
	}
	return db.TransactionValue(ctx, func(ctx context.Context) (EditFolioLineResult, error) {
		folio, err := lockActiveFolio(ctx, prop.ID, stayID)
		if err != nil {
			return EditFolioLineResult{}, err
		}
		if replayed, ok, err := replaySingleLineBatch(ctx, prop.ID, folio.ID, key); err != nil || ok {
			return replayed, err
		}
		source, err := validateLineForManualAction(ctx, prop, folio, lineID)
		if err != nil {
			return EditFolioLineResult{}, err
		}
		plan, err := planEditFolioLine(ctx, prop, folio, source, input)
		if err != nil {
			return EditFolioLineResult{}, err
		}
		batch := models.FolioManualBatch{
			PropertyID: prop.ID, FolioID: folio.ID, Reason: reason,
			IdempotencyKey: key, UserID: actorID(actor),
		}
		if err := model.Create(ctx, &batch); err != nil {
			return EditFolioLineResult{}, err
		}
		if _, err := reverseLineTreeWithMeta(ctx, prop, actorID(actor), folio.ID, source, nil, nil, new(batch.ID)); err != nil {
			return EditFolioLineResult{}, err
		}
		item, err := loadOptionalChargeItem(ctx, prop.ID, source.ChargeItemID)
		if err != nil {
			return EditFolioLineResult{}, err
		}
		written, err := writeFolioChargeLinesWithMeta(ctx, prop, actor, folio.ID, source.SourceType, source.SourceID, item, plan.desc, plan.qty, plan.unitAmt, source.ServiceDate, fmt.Sprintf("edit:%d", source.ID), plan.taxes, new(batch.ID), source.Migrated)
		if err != nil {
			return EditFolioLineResult{}, err
		}
		err = core.LogActivity(ctx, new(prop.ID), actor, "folio.line_edited", "folio", folio.ID, map[string]any{
			"folio_line_id": source.ID, "new_line_id": written[0].ID, "manual_batch_id": batch.ID, "reason": batch.Reason,
			"old": map[string]any{"description": source.Description, "unit_amount": source.UnitAmount.String(), "quantity": source.Quantity},
			"new": map[string]any{"description": plan.desc, "unit_amount": plan.unitAmt.String(), "quantity": plan.qty, "tax_ids": input.TaxIDs},
		})
		return EditFolioLineResult{Batch: batch, Lines: written}, err
	})
}

// RecalculateLineTax reverses current live tax children of a charge and posts fresh taxes from the item's current links and guest nationality.
func RecalculateLineTax(ctx context.Context, prop *models.Property, actor *models.User, stayID, lineID int64, reason string, key string) (EditFolioLineResult, error) {
	reason = strings.TrimSpace(reason)
	if reason == "" || len([]rune(reason)) > 500 {
		return EditFolioLineResult{}, ErrManualReasonRequired
	}
	key = strings.TrimSpace(key)
	if key == "" {
		key = "recalc-batch:" + core.RandomHexToken(12)
	}
	return db.TransactionValue(ctx, func(ctx context.Context) (EditFolioLineResult, error) {
		folio, err := lockActiveFolio(ctx, prop.ID, stayID)
		if err != nil {
			return EditFolioLineResult{}, err
		}
		if replayed, ok, err := replaySingleLineBatch(ctx, prop.ID, folio.ID, key); err != nil || ok {
			return replayed, err
		}
		line, err := validateLineForManualAction(ctx, prop, folio, lineID)
		if err != nil {
			return EditFolioLineResult{}, err
		}
		stay, err := LockStay(ctx, prop.ID, stayID)
		if err != nil {
			return EditFolioLineResult{}, err
		}
		item, err := loadOptionalChargeItem(ctx, prop.ID, line.ChargeItemID)
		if err != nil {
			return EditFolioLineResult{}, err
		}
		taxes, err := TaxesForStayItem(ctx, prop, stay, item)
		if err != nil {
			return EditFolioLineResult{}, err
		}
		entered := line.UnitAmount.Mul(numeric.FromInt(int64(line.Quantity))).Round(2)
		calc, err := access.CalculateTaxes(entered, line.Quantity, taxes)
		if err != nil {
			return EditFolioLineResult{}, err
		}
		if !calc.Net.Round(2).Equal(line.Amount.Round(2)) {
			return EditFolioLineResult{}, ErrNetAmountChanged
		}
		liveTaxes, err := liveTaxChildrenTx(ctx, line.ID)
		if err != nil {
			return EditFolioLineResult{}, err
		}
		if sameTaxComponents(liveTaxes, calc.Taxes) {
			return EditFolioLineResult{}, ErrTaxUnchanged
		}
		batch := models.FolioManualBatch{PropertyID: prop.ID, FolioID: folio.ID, Reason: reason, IdempotencyKey: key, UserID: actorID(actor)}
		if err := model.Create(ctx, &batch); err != nil {
			return EditFolioLineResult{}, err
		}
		return applyRecalculatedTaxesTx(ctx, prop, actor, folio, line, liveTaxes, calc, batch)
	})
}

func applyRecalculatedTaxesTx(ctx context.Context, prop *models.Property, actor *models.User, folio models.Folio, line models.FolioLine, liveTaxes []models.FolioLine, calc access.TaxResult, batch models.FolioManualBatch) (EditFolioLineResult, error) {
	var written []models.FolioLine
	for _, taxLine := range liveTaxes {
		rev, err := reverseSingleLineWithBatchTx(ctx, prop, actorID(actor), folio.ID, taxLine, nil, nil, new(batch.ID))
		if err != nil {
			return EditFolioLineResult{}, err
		}
		written = append(written, rev)
	}
	run := 0
	for {
		exists, err := db.SelectOne[bool](ctx, "select exists(select 1 from folio_lines where idempotency_key like ?)", fmt.Sprintf("tax-recalc:%d:%d:%%", line.ID, run))
		if err != nil {
			return EditFolioLineResult{}, err
		}
		if !exists {
			break
		}
		run++
	}
	for _, comp := range calc.Taxes {
		tl := models.FolioLine{
			FolioID: folio.ID, TaxID: new(comp.TaxID), Kind: models.TransactionTax, Description: comp.Name,
			Quantity: 1, UnitAmount: comp.Amount.Round(2), Amount: comp.Amount.Round(2),
			PostingDate: prop.BusinessDate, ServiceDate: line.ServiceDate,
			ParentLineID: new(line.ID), ManualBatchID: new(batch.ID),
			IdempotencyKey: fmt.Sprintf("tax-recalc:%d:%d:tax:%d", line.ID, run, comp.TaxID), UserID: actorID(actor),
		}
		if err := model.Create(ctx, &tl); err != nil {
			return EditFolioLineResult{}, err
		}
		written = append(written, tl)
	}
	err := core.LogActivity(ctx, new(prop.ID), actor, "folio.line_tax_recalculated", "folio", folio.ID, map[string]any{
		"folio_line_id": line.ID, "manual_batch_id": batch.ID, "reason": batch.Reason,
	})
	return EditFolioLineResult{Batch: batch, Lines: written}, err
}

func lockLineForManualAction(ctx context.Context, prop *models.Property, stayID, lineID int64, lock bool) (models.Folio, models.FolioLine, error) {
	var folio models.Folio
	var err error
	if lock {
		folio, err = lockActiveFolio(ctx, prop.ID, stayID)
	} else {
		folio, err = db.SelectOne[models.Folio](ctx, "select * from folios where stay_id = ? and property_id = ? and status <> 'voided'", stayID, prop.ID)
	}
	if err != nil {
		return models.Folio{}, models.FolioLine{}, err
	}
	line, err := validateLineForManualAction(ctx, prop, folio, lineID)
	return folio, line, err
}

func validateLineForManualAction(ctx context.Context, prop *models.Property, folio models.Folio, lineID int64) (models.FolioLine, error) {
	if err := EnsureBusinessDateOpen(ctx, prop.ID, prop.BusinessDate); err != nil {
		return models.FolioLine{}, err
	}
	line, err := model.Query[models.FolioLine]().WhereEq("id", lineID).WhereEq("folio_id", folio.ID).First(ctx)
	if err != nil {
		return models.FolioLine{}, err
	}
	if folio.Status != models.FolioOpen {
		return line, ErrFolioNotOpen
	}
	if line.ParentLineID != nil {
		return line, ErrLineIsChild
	}
	if line.ReversalOfID != nil {
		return line, ErrLineIsReversal
	}
	if line.Kind == models.TransactionPayment || line.Kind == models.TransactionRefund {
		return line, ErrPaymentLine
	}
	reversed, err := model.Query[models.FolioLine]().WhereEq("reversal_of_id", line.ID).Exists(ctx)
	if err != nil {
		return line, err
	}
	if reversed {
		return line, ErrAlreadyReversed
	}
	discounted, err := db.SelectOne[bool](ctx, `select exists(select 1 from folio_lines d where d.parent_line_id = ? and d.kind = 'adjustment'
		and not exists (select 1 from folio_lines r where r.reversal_of_id = d.id))`, line.ID)
	if err == nil && discounted {
		err = ErrLineHasDiscount
	}
	return line, err
}

func planEditFolioLine(ctx context.Context, prop *models.Property, folio models.Folio, source models.FolioLine, input EditFolioLineInput) (editLinePlan, error) {
	if strings.HasPrefix(source.IdempotencyKey, "night:") {
		return editLinePlan{}, ErrNightLineUseChangePrice
	}
	desc := strings.TrimSpace(input.Description)
	if desc == "" || len([]rune(desc)) > 120 {
		return editLinePlan{}, ErrEditInvalid
	}
	if input.Quantity < 1 || input.Quantity > 999 {
		return editLinePlan{}, ErrChargeQuantityInvalid
	}
	if input.UnitAmount.Sign() <= 0 || !input.UnitAmount.Equal(input.UnitAmount.Round(2)) {
		return editLinePlan{}, ErrChargeAmountInvalid
	}
	unitAmt := input.UnitAmount.Round(2)
	uniqueTaxIDs := slices.Compact(slices.Sorted(slices.Values(input.TaxIDs)))
	var taxes []models.Tax
	if len(uniqueTaxIDs) > 0 {
		var err error
		taxes, err = db.Select[models.Tax](ctx, "select * from taxes where property_id = ? and enabled and id = any(?) order by id", prop.ID, uniqueTaxIDs)
		if err != nil {
			return editLinePlan{}, err
		}
		if len(taxes) != len(uniqueTaxIDs) {
			return editLinePlan{}, ErrTaxNotAvailable
		}
	}
	liveTaxes, err := liveTaxChildrenTx(ctx, source.ID)
	if err != nil {
		return editLinePlan{}, err
	}
	liveTaxIDs := make([]int64, 0, len(liveTaxes))
	beforeTax := numeric.FromInt(0).Round(2)
	for _, tl := range liveTaxes {
		beforeTax = beforeTax.Add(tl.Amount).Round(2)
		if tl.TaxID != nil {
			liveTaxIDs = append(liveTaxIDs, *tl.TaxID)
		}
	}
	slices.Sort(liveTaxIDs)
	if desc == source.Description && unitAmt.Equal(source.UnitAmount.Round(2)) && input.Quantity == source.Quantity && slices.Equal(liveTaxIDs, uniqueTaxIDs) {
		return editLinePlan{}, ErrNothingChanged
	}
	gross := unitAmt.Mul(numeric.FromInt(int64(input.Quantity))).Round(2)
	taxRes, err := access.CalculateTaxes(gross, input.Quantity, taxes)
	if err != nil {
		return editLinePlan{}, err
	}
	beforeTotal := source.Amount.Add(beforeTax).Round(2)
	afterTax := taxRes.Gross.Sub(taxRes.Net).Round(2)
	afterTotal := taxRes.Gross.Round(2)
	return editLinePlan{
		folio: folio, source: source, desc: desc, unitAmt: unitAmt, qty: input.Quantity, taxes: taxes, taxRes: taxRes,
		preview: EditFolioLinePreview{
			BeforeNet: source.Amount.Round(2).String(), BeforeTax: beforeTax.String(), BeforeTotal: beforeTotal.String(),
			AfterNet: taxRes.Net.Round(2).String(), AfterTax: afterTax.String(), AfterTotal: afterTotal.String(),
			Difference: afterTotal.Sub(beforeTotal).Round(2).String(),
		},
	}, nil
}

func replaySingleLineBatch(ctx context.Context, propertyID, folioID int64, key string) (EditFolioLineResult, bool, error) {
	existing, err := model.Query[models.FolioManualBatch]().WhereEq("idempotency_key", key).First(ctx)
	if db.IsNotFound(err) {
		return EditFolioLineResult{}, false, nil
	}
	if err != nil {
		return EditFolioLineResult{}, false, err
	}
	if existing.PropertyID != propertyID || existing.FolioID != folioID {
		return EditFolioLineResult{}, false, ErrManualBatchKeyMismatch
	}
	lines, err := model.Query[models.FolioLine]().WhereEq("manual_batch_id", existing.ID).OrderBy("id").Get(ctx)
	return EditFolioLineResult{Batch: existing, Lines: lines, Replayed: true}, true, err
}

func liveTaxChildrenTx(ctx context.Context, lineID int64) ([]models.FolioLine, error) {
	return db.Select[models.FolioLine](ctx, `select * from folio_lines t where t.parent_line_id = ? and t.kind = 'tax'
		and t.reversal_of_id is null and not exists (select 1 from folio_lines r where r.reversal_of_id = t.id) order by t.id`, lineID)
}

func sameTaxComponents(live []models.FolioLine, computed []access.TaxComponent) bool {
	if len(live) != len(computed) {
		return false
	}
	liveMap := make(map[int64]numeric.Decimal, len(live))
	for _, tl := range live {
		if tl.TaxID == nil {
			return false
		}
		liveMap[*tl.TaxID] = tl.Amount.Round(2)
	}
	for _, comp := range computed {
		got, ok := liveMap[comp.TaxID]
		if !ok || !got.Equal(comp.Amount.Round(2)) {
			return false
		}
	}
	return true
}

func loadOptionalChargeItem(ctx context.Context, propertyID int64, itemID *int64) (*models.ChargeItem, error) {
	if itemID == nil {
		return nil, nil
	}
	item, err := model.Query[models.ChargeItem]().WhereEq("property_id", propertyID).WhereEq("id", *itemID).First(ctx)
	if db.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &item, nil
}
