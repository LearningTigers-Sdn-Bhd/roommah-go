package ledger

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions/access"
	"app/actions/core"
	"app/models"
)

var (
	ErrNotAChargeLine     = errors.New("Taxes can only change on a posted charge that is not reversed.")
	ErrTaxNotAvailable    = errors.New("Choose an enabled tax of this property.")
	ErrTaxAlreadyOnLine   = errors.New("This charge already has that tax.")
	ErrTaxInclusiveOnLine = errors.New("A tax included in the price cannot be added: it would change the charge's net amount.")
	ErrTaxNotOnLine       = errors.New("This tax line is not a live tax of the charge.")
)

// AddLineTax posts the chosen taxes under a posted charge, worked out on its net amount. The charge stays as it is.
func AddLineTax(ctx context.Context, prop *models.Property, actor *models.User, stayID, lineID int64, taxIDs []int64, key string) error {
	key = strings.TrimSpace(key)
	return db.Transaction(ctx, func(ctx context.Context) error {
		folio, line, err := lockLineForTaxEdit(ctx, prop, stayID, lineID)
		if err != nil {
			return err
		}
		if done, err := db.SelectOne[bool](ctx, "select exists(select 1 from folio_lines where folio_id = ? and idempotency_key like ?)", folio.ID, "tax-add:"+key+":%"); err != nil || done {
			return err
		}
		taxes, err := addableTaxes(ctx, prop.ID, line.ID, taxIDs)
		if err != nil {
			return err
		}
		result, err := access.CalculateTaxes(line.Amount, line.Quantity, taxes)
		if err != nil {
			return err
		}
		for _, comp := range result.Taxes {
			tax := models.FolioLine{FolioID: folio.ID, TaxID: new(comp.TaxID), Kind: models.TransactionTax, Description: comp.Name,
				Quantity: 1, UnitAmount: comp.Amount.Round(2), Amount: comp.Amount.Round(2), PostingDate: prop.BusinessDate,
				ServiceDate: line.ServiceDate, ParentLineID: new(line.ID), IdempotencyKey: fmt.Sprintf("tax-add:%s:%d", key, comp.TaxID), UserID: actorID(actor)}
			if err := model.Create(ctx, &tax); err != nil {
				return err
			}
		}
		return core.LogActivity(ctx, &prop.ID, actor, "folio.line_tax_added", "folio", folio.ID, map[string]any{"line_id": line.ID, "tax_ids": taxIDs})
	})
}

// RemoveLineTax reverses one tax line of a posted charge. The charge and its other taxes stay.
func RemoveLineTax(ctx context.Context, prop *models.Property, actor *models.User, stayID, lineID, taxLineID int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		folio, line, err := lockLineForTaxEdit(ctx, prop, stayID, lineID)
		if err != nil {
			return err
		}
		taxLine, err := db.SelectOne[models.FolioLine](ctx, `select * from folio_lines t where t.id = ? and t.parent_line_id = ? and t.kind = 'tax'
			and t.reversal_of_id is null and not exists (select 1 from folio_lines r where r.reversal_of_id = t.id)`, taxLineID, line.ID)
		if db.IsNotFound(err) {
			return ErrTaxNotOnLine
		}
		if err != nil {
			return err
		}
		if _, err := writeLineReversals(ctx, prop, actor, folio.ID, taxLine); err != nil {
			return err
		}
		return core.LogActivity(ctx, &prop.ID, actor, "folio.line_tax_removed", "folio", folio.ID, map[string]any{"line_id": line.ID, "tax_line_id": taxLine.ID})
	})
}

func lockLineForTaxEdit(ctx context.Context, prop *models.Property, stayID, lineID int64) (models.Folio, models.FolioLine, error) {
	if err := EnsureBusinessDateOpen(ctx, prop.ID, prop.BusinessDate); err != nil {
		return models.Folio{}, models.FolioLine{}, err
	}
	folio, err := lockActiveFolio(ctx, prop.ID, stayID)
	if err != nil {
		return folio, models.FolioLine{}, err
	}
	line, err := model.Query[models.FolioLine]().WhereEq("id", lineID).WhereEq("folio_id", folio.ID).First(ctx)
	if err != nil {
		return folio, line, err
	}
	if folio.Status != models.FolioOpen {
		return folio, line, ErrFolioNotOpen
	}
	if err := checkLineMovable(ctx, line); err != nil {
		return folio, line, ErrNotAChargeLine
	}
	discounted, err := db.SelectOne[bool](ctx, `select exists(select 1 from folio_lines d where d.parent_line_id = ? and d.kind = 'adjustment'
		and not exists (select 1 from folio_lines r where r.reversal_of_id = d.id))`, line.ID)
	if err == nil && discounted {
		err = ErrLineHasDiscount
	}
	return folio, line, err
}

func addableTaxes(ctx context.Context, propertyID, lineID int64, taxIDs []int64) ([]models.Tax, error) {
	taxIDs = slices.Compact(slices.Sorted(slices.Values(taxIDs)))
	taxes, err := db.Select[models.Tax](ctx, "select * from taxes where property_id = ? and enabled and id = any(?) order by id", propertyID, taxIDs)
	if err != nil {
		return nil, err
	}
	if len(taxIDs) == 0 || len(taxes) != len(taxIDs) {
		return nil, ErrTaxNotAvailable
	}
	if slices.ContainsFunc(taxes, func(tax models.Tax) bool { return tax.IsInclusive }) {
		return nil, ErrTaxInclusiveOnLine
	}
	onLine, err := db.SelectOne[bool](ctx, `select exists(select 1 from folio_lines t where t.parent_line_id = ? and t.kind = 'tax' and t.tax_id = any(?)
		and t.reversal_of_id is null and not exists (select 1 from folio_lines r where r.reversal_of_id = t.id))`, lineID, taxIDs)
	if err == nil && onLine {
		err = ErrTaxAlreadyOnLine
	}
	return taxes, err
}
