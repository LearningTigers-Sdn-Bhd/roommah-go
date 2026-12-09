package ledger

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions/access"
	"app/actions/core"
	"app/models"
)

var (
	ErrChargeNotFound            = errors.New("charge item not found or inactive")
	ErrChargeQuantityInvalid     = errors.New("quantity must be between 1 and 999")
	ErrChargeAmountInvalid       = errors.New("unit amount must be greater than 0.00 with at most 2 decimals")
	ErrChargeOverrideNotAllowed  = errors.New("this charge item does not allow overriding its default amount")
	ErrChargeServiceDateInvalid  = errors.New("service date cannot be after the current business date")
	ErrChargeIdempotencyMismatch = errors.New("idempotency key belongs to another reservation")
)

type ManualChargeInput struct {
	// TaxOverride replaces the charge item taxes. Only internal callers set it (cancellation fees); handlers never copy it from a request.
	TaxOverride    []models.Tax
	ChargeItemID   *int64
	Description    string
	Quantity       int
	UnitAmount     numeric.Decimal
	ServiceDate    *date.Date
	IdempotencyKey string
}

type ManualChargeResult struct {
	Folio    models.Folio
	Lines    []models.FolioLine
	Replayed bool
}

func manualChargeDateAndKey(prop *models.Property, input ManualChargeInput) (date.Date, string, error) {
	if input.Quantity < 1 || input.Quantity > 999 {
		return date.Date{}, "", ErrChargeQuantityInvalid
	}
	if input.UnitAmount.Sign() <= 0 || !input.UnitAmount.Equal(input.UnitAmount.Round(2)) {
		return date.Date{}, "", ErrChargeAmountInvalid
	}
	serviceDate := prop.BusinessDate
	if input.ServiceDate != nil {
		if input.ServiceDate.After(prop.BusinessDate) {
			return date.Date{}, "", ErrChargeServiceDateInvalid
		}
		serviceDate = *input.ServiceDate
	}
	key := strings.TrimSpace(input.IdempotencyKey)
	if key == "" {
		key = "manual:" + core.RandomHexToken(12)
	}
	return serviceDate, key, nil
}

func PostManualCharge(ctx context.Context, prop *models.Property, actor *models.User, stayID int64, input ManualChargeInput) (ManualChargeResult, error) {
	serviceDate, key, err := manualChargeDateAndKey(prop, input)
	if err != nil {
		return ManualChargeResult{}, err
	}
	return db.TransactionValue(ctx, func(ctx context.Context) (ManualChargeResult, error) {
		if err := EnsureBusinessDateOpen(ctx, prop.ID, prop.BusinessDate); err != nil {
			return ManualChargeResult{}, err
		}
		stay, err := LockStay(ctx, prop.ID, stayID)
		if err != nil {
			return ManualChargeResult{}, err
		}
		if !stay.Status.HoldsInventory() {
			return ManualChargeResult{}, ErrStayNotPostable
		}

		if replayed, ok, err := findReplayedManualCharge(ctx, prop.ID, stay.ID, key); err != nil || ok {
			return replayed, err
		}

		item, desc, unitAmt, err := resolveManualChargeItem(ctx, prop.ID, input)
		if err != nil {
			return ManualChargeResult{}, err
		}

		target, err := itemChargeRoutingKey(ctx, prop.ID, item)
		if err != nil {
			return ManualChargeResult{}, err
		}
		folio, err := targetFolioForCharge(ctx, prop, stay, target)
		if err != nil {
			return ManualChargeResult{}, err
		}
		if err := requireChargeFolioOpen(ctx, prop.ID, folio); err != nil {
			return ManualChargeResult{}, err
		}

		taxes := input.TaxOverride
		if taxes == nil {
			taxes, err = PostingTaxesForStayItem(ctx, prop, stay, item)
			if err != nil {
				return ManualChargeResult{}, err
			}
		}
		lines, err := writeFolioChargeLines(ctx, prop, actor, folio.ID, "stay", stay.ID, item, desc, input.Quantity, unitAmt, serviceDate, key, taxes)
		if err != nil {
			return ManualChargeResult{}, err
		}

		err = core.LogActivity(ctx, new(prop.ID), actor, "folio.charge_posted", "folio", folio.ID, map[string]any{
			"description": desc, "quantity": input.Quantity, "unit_amount": unitAmt.String(),
		})
		return ManualChargeResult{Folio: folio, Lines: lines}, err
	})
}

func resolveManualChargeItem(ctx context.Context, propertyID int64, input ManualChargeInput) (*models.ChargeItem, string, numeric.Decimal, error) {
	unitAmt := input.UnitAmount.Round(2)
	desc := strings.TrimSpace(input.Description)
	if input.ChargeItemID == nil {
		if desc == "" {
			return nil, "", numeric.Decimal{}, ErrChargeNotFound
		}
		return nil, desc, unitAmt, nil
	}

	item, err := model.Query[models.ChargeItem]().
		WhereEq("id", *input.ChargeItemID).
		WhereEq("property_id", propertyID).
		WhereEq("active", true).
		First(ctx)
	if db.IsNotFound(err) {
		return nil, "", numeric.Decimal{}, ErrChargeNotFound
	}
	if err != nil {
		return nil, "", numeric.Decimal{}, err
	}

	if item.DefaultAmount != nil && !item.AllowOverride && !unitAmt.Equal(item.DefaultAmount.Round(2)) {
		return nil, "", numeric.Decimal{}, ErrChargeOverrideNotAllowed
	}
	if desc == "" {
		desc = item.Name
	}
	return &item, desc, unitAmt, nil
}

func findReplayedManualCharge(ctx context.Context, propertyID, stayID int64, key string) (ManualChargeResult, bool, error) {
	line, err := model.Query[models.FolioLine]().WhereEq("idempotency_key", key).First(ctx)
	if db.IsNotFound(err) {
		return ManualChargeResult{}, false, nil
	}
	if err != nil {
		return ManualChargeResult{}, false, err
	}

	folio, err := model.Query[models.Folio]().WhereEq("id", line.FolioID).WhereEq("property_id", propertyID).First(ctx)
	if db.IsNotFound(err) || (err == nil && !manualChargeMatchesStay(line, folio, stayID)) {
		return ManualChargeResult{}, false, ErrChargeIdempotencyMismatch
	}
	if err != nil {
		return ManualChargeResult{}, false, err
	}

	children, err := model.Query[models.FolioLine]().WhereEq("parent_line_id", line.ID).OrderBy("id").Get(ctx)
	if err != nil {
		return ManualChargeResult{}, false, err
	}
	return ManualChargeResult{Folio: folio, Lines: append([]models.FolioLine{line}, children...), Replayed: true}, true, nil
}

func manualChargeMatchesStay(line models.FolioLine, folio models.Folio, stayID int64) bool {
	if line.SourceType != nil && *line.SourceType == "stay" && line.SourceID != nil {
		return *line.SourceID == stayID
	}
	return folio.StayID != nil && *folio.StayID == stayID
}

func writeFolioChargeLines(
	ctx context.Context,
	prop *models.Property,
	actor *models.User,
	folioID int64,
	sourceType string,
	sourceID int64,
	item *models.ChargeItem,
	desc string,
	qty int,
	unitAmt numeric.Decimal,
	serviceDate date.Date,
	key string,
	taxes []models.Tax,
) ([]models.FolioLine, error) {
	return writeFolioChargeLinesWithMeta(ctx, prop, actor, folioID, &sourceType, &sourceID, item, desc, qty, unitAmt, serviceDate, key, taxes, nil, false)
}

func writeFolioChargeLinesWithMeta(
	ctx context.Context,
	prop *models.Property,
	actor *models.User,
	folioID int64,
	sourceType *string,
	sourceID *int64,
	item *models.ChargeItem,
	desc string,
	qty int,
	unitAmt numeric.Decimal,
	serviceDate date.Date,
	key string,
	taxes []models.Tax,
	manualBatchID *int64,
	migrated bool,
) ([]models.FolioLine, error) {
	gross := unitAmt.Mul(numeric.FromInt(int64(qty))).Round(2)
	taxRes, err := access.CalculateTaxes(gross, qty, taxes)
	if err != nil {
		return nil, err
	}

	var userID, itemID *int64
	if actor != nil {
		userID = new(actor.ID)
	}
	if item != nil {
		itemID = new(item.ID)
	}

	charge := models.FolioLine{
		FolioID: folioID, ChargeItemID: itemID, Kind: models.TransactionCharge,
		Description: desc, Quantity: qty, UnitAmount: unitAmt, Amount: taxRes.Net.Round(2),
		PostingDate: prop.BusinessDate, ServiceDate: serviceDate,
		SourceType: sourceType, SourceID: sourceID, ManualBatchID: manualBatchID, Migrated: migrated,
		IdempotencyKey: key, UserID: userID,
	}
	if err := model.Create(ctx, &charge); err != nil {
		return nil, err
	}

	lines := []models.FolioLine{charge}
	for _, comp := range taxRes.Taxes {
		taxLine := models.FolioLine{
			FolioID: folioID, TaxID: new(comp.TaxID), Kind: models.TransactionTax, Description: comp.Name,
			Quantity: 1, UnitAmount: comp.Amount.Round(2), Amount: comp.Amount.Round(2),
			PostingDate: prop.BusinessDate, ServiceDate: serviceDate,
			ParentLineID: new(charge.ID), ManualBatchID: manualBatchID, Migrated: migrated,
			IdempotencyKey: fmt.Sprintf("%s:tax:%d", key, comp.TaxID), UserID: userID,
		}
		if err := model.Create(ctx, &taxLine); err != nil {
			return nil, err
		}
		lines = append(lines, taxLine)
	}
	return lines, nil
}
