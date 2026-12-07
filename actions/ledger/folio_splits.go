package ledger

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions/access"
	"app/actions/core"
	"app/models"
)

const maxSplitParts = 20

var (
	ErrSplitParts         = errors.New("Split into 2 to 20 parts, each above 0.00.")
	ErrSplitTotalMismatch = errors.New("The parts must add up to the charge's entered amount.")
	ErrLineHasDiscount    = errors.New("Remove the discount on this charge before you split it.")
)

type SplitPart struct {
	FolioID int64           `json:"folio_id"`
	Amount  numeric.Decimal `json:"amount"`
}

// SplitGroupLine reverses a charge and posts one charge per part, each taxed again on its own amount.
// A flat tax is charged once, on the first part, for the line's whole quantity.
func SplitGroupLine(ctx context.Context, prop *models.Property, actor *models.User, groupID, lineID int64, parts []SplitPart, key string) error {
	if len(parts) < 2 || len(parts) > maxSplitParts {
		return ErrSplitParts
	}
	return db.Transaction(ctx, func(ctx context.Context) error {
		folios, err := lockGroupFolios(ctx, prop.ID, groupID)
		if err != nil {
			return err
		}
		if done, err := model.Query[models.FolioLine]().WhereEq("idempotency_key", fmt.Sprintf("split:%s:0", key)).Exists(ctx); err != nil || done {
			return err
		}
		line, taxes, err := splittableLine(ctx, folios, lineID, parts)
		if err != nil {
			return err
		}
		if err := EnsureBusinessDateOpen(ctx, prop.ID, prop.BusinessDate); err != nil {
			return err
		}
		if err := writeSplitParts(ctx, prop, actor, line, parts, taxes, key); err != nil {
			return err
		}
		var userID *int64
		if actor != nil {
			userID = new(actor.ID)
		}
		if _, err := reverseLineTree(ctx, prop, userID, line.FolioID, line, nil); err != nil {
			return err
		}
		return core.LogActivity(ctx, &prop.ID, actor, "folio.line_split", "stay_group", groupID, map[string]any{"line_id": line.ID, "parts": len(parts)})
	})
}

func splittableLine(ctx context.Context, folios map[int64]models.Folio, lineID int64, parts []SplitPart) (models.FolioLine, []models.Tax, error) {
	line, err := model.Query[models.FolioLine]().WhereEq("id", lineID).First(ctx)
	if err != nil {
		return line, nil, err
	}
	source, ok := folios[line.FolioID]
	if !ok {
		return line, nil, sql.ErrNoRows
	}
	if err := checkLineMovable(ctx, line); err != nil {
		return line, nil, err
	}
	if source.Status != models.FolioOpen {
		return line, nil, ErrFolioNotOpen
	}
	total := numeric.FromInt(0)
	for _, part := range parts {
		folio, ok := folios[part.FolioID]
		if !ok {
			return line, nil, ErrMoveTargetNotGroup
		}
		if folio.Status != models.FolioOpen {
			return line, nil, ErrFolioNotOpen
		}
		if part.Amount.Sign() <= 0 || !part.Amount.Equal(part.Amount.Round(2)) {
			return line, nil, ErrSplitParts
		}
		total = total.Add(part.Amount)
	}
	if !total.Equal(line.UnitAmount.Mul(numeric.FromInt(int64(line.Quantity))).Round(2)) {
		return line, nil, ErrSplitTotalMismatch
	}
	discounted, err := db.SelectOne[bool](ctx, `select exists(select 1 from folio_lines d where d.parent_line_id = ? and d.kind = 'adjustment'
		and not exists (select 1 from folio_lines r where r.reversal_of_id = d.id))`, line.ID)
	if err != nil {
		return line, nil, err
	}
	if discounted {
		return line, nil, ErrLineHasDiscount
	}
	taxes, err := db.Select[models.Tax](ctx, `select t.* from taxes t join folio_lines c on c.tax_id = t.id
		where c.parent_line_id = ? and c.kind = 'tax' and c.reversal_of_id is null
		and not exists (select 1 from folio_lines r where r.reversal_of_id = c.id) order by t.id`, line.ID)
	return line, taxes, err
}

func writeSplitParts(ctx context.Context, prop *models.Property, actor *models.User, line models.FolioLine, parts []SplitPart, taxes []models.Tax, key string) error {
	var userID *int64
	if actor != nil {
		userID = new(actor.ID)
	}
	percentOnly := make([]models.Tax, 0, len(taxes))
	for _, tax := range taxes {
		if tax.RateType == models.TaxRatePercent {
			percentOnly = append(percentOnly, tax)
		}
	}
	for i, part := range parts {
		partTaxes, taxQuantity := percentOnly, 1
		if i == 0 {
			partTaxes, taxQuantity = taxes, line.Quantity
		}
		result, err := access.CalculateTaxes(part.Amount, taxQuantity, partTaxes)
		if err != nil {
			return err
		}
		charge := models.FolioLine{FolioID: part.FolioID, ChargeItemID: line.ChargeItemID, Kind: models.TransactionCharge,
			Description: line.Description, Quantity: 1, UnitAmount: part.Amount, Amount: result.Net.Round(2),
			PostingDate: prop.BusinessDate, ServiceDate: line.ServiceDate, SourceType: line.SourceType, SourceID: line.SourceID,
			IdempotencyKey: fmt.Sprintf("split:%s:%d", key, i), UserID: userID}
		if err := model.Create(ctx, &charge); err != nil {
			return err
		}
		for _, comp := range result.Taxes {
			tax := models.FolioLine{FolioID: part.FolioID, TaxID: new(comp.TaxID), Kind: models.TransactionTax, Description: comp.Name,
				Quantity: 1, UnitAmount: comp.Amount.Round(2), Amount: comp.Amount.Round(2), PostingDate: prop.BusinessDate,
				ServiceDate: line.ServiceDate, ParentLineID: new(charge.ID), IdempotencyKey: fmt.Sprintf("%s:tax:%d", charge.IdempotencyKey, comp.TaxID), UserID: userID}
			if err := model.Create(ctx, &tax); err != nil {
				return err
			}
		}
	}
	return nil
}
