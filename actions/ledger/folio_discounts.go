package ledger

import (
	"context"
	"errors"
	"fmt"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions/core"
	"app/models"
)

var (
	ErrDiscountNeedsOpenPermission = errors.New("You can apply this discount only at its set amount.")
	ErrNotADiscount                = errors.New("This line is not a discount.")
)

type ApplyDiscountInput struct {
	DiscountID    int64
	Amount        *numeric.Decimal
	Fingerprint   string
	CanSetAmounts bool
}

type discountTaxLine struct {
	TaxID       int64
	Description string
	Amount      numeric.Decimal
}

func ApplyFolioDiscount(ctx context.Context, prop *models.Property, actor *models.User, stayID int64, input ApplyDiscountInput) ([]models.FolioLine, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) ([]models.FolioLine, error) {
		if err := EnsureBusinessDateOpen(ctx, prop.ID, prop.BusinessDate); err != nil {
			return nil, err
		}
		folio, err := lockActiveFolio(ctx, prop.ID, stayID)
		if err != nil {
			return nil, err
		}
		discount, err := model.Query[models.Discount]().WhereEq("property_id", prop.ID).WhereEq("id", input.DiscountID).WhereEq("active", true).First(ctx)
		if db.IsNotFound(err) {
			return nil, ErrDiscountNotFound
		}
		if err != nil {
			return nil, err
		}
		if folio.Status != models.FolioOpen {
			return nil, ErrFolioNotOpen
		}
		quote, err := QuoteFolioDiscount(ctx, prop, folio, discount, input.Amount)
		if err != nil {
			return nil, err
		}
		if err := checkDiscountQuote(quote, input); err != nil {
			return nil, err
		}
		lines, err := postDiscountLines(ctx, prop, actor, folio.ID, discount, quote.Lines)
		if err != nil {
			return nil, err
		}
		if len(lines) == 0 {
			return nil, ErrDiscountNothingEligible
		}
		return lines, core.LogActivity(ctx, &prop.ID, actor, "folio.discount_applied", "stay", stayID,
			map[string]any{"folio_id": folio.ID, "discount_id": discount.ID, "lines": len(quote.Lines)})
	})
}

func checkDiscountQuote(quote DiscountQuote, input ApplyDiscountInput) error {
	switch {
	case len(quote.Lines) == 0:
		return ErrDiscountNothingEligible
	case quote.AmountRefusal != nil:
		return quote.AmountRefusal
	case quote.NeedsOpen && !input.CanSetAmounts:
		return ErrDiscountNeedsOpenPermission
	case quote.Fingerprint != input.Fingerprint:
		return ErrDiscountQuoteChanged
	}
	return nil
}

func postDiscountLines(ctx context.Context, prop *models.Property, actor *models.User, folioID int64, discount models.Discount, shares []DiscountQuoteLine) ([]models.FolioLine, error) {
	var userID *int64
	if actor != nil {
		userID = new(actor.ID)
	}
	name, err := db.SelectOne[string](ctx, "select name from transaction_codes where property_id = ? and id = ?", prop.ID, discount.TransactionCodeID)
	if err != nil {
		return nil, err
	}
	created := []models.FolioLine{}
	for _, share := range shares {
		if share.Share.Sign() <= 0 {
			continue
		}
		line := models.FolioLine{FolioID: folioID, Kind: models.TransactionAdjustment, Description: name, Quantity: 1,
			UnitAmount: share.Share.Neg(), Amount: share.Share.Neg(), PostingDate: prop.BusinessDate, ServiceDate: prop.BusinessDate,
			SourceType: new("discount"), SourceID: new(discount.ID), ParentLineID: new(share.FolioLineID),
			IdempotencyKey: fmt.Sprintf("discount:%d:%d", discount.ID, share.FolioLineID), UserID: userID}
		if err := model.Create(ctx, &line); err != nil {
			return nil, err
		}
		taxes, err := postDiscountTaxes(ctx, prop, line, share)
		if err != nil {
			return nil, err
		}
		created = append(append(created, line), taxes...)
	}
	return created, nil
}

// Only live percent tax lines shrink with the discount; flat taxes, such as tourism tax, stay whole.
func postDiscountTaxes(ctx context.Context, prop *models.Property, line models.FolioLine, share DiscountQuoteLine) ([]models.FolioLine, error) {
	taxes, err := db.Select[discountTaxLine](ctx, `
		select c.tax_id, c.description, c.amount from folio_lines c
		join taxes t on t.id = c.tax_id and t.property_id = ? and t.rate_type = 'percent'
		where c.parent_line_id = ? and c.kind = 'tax' and c.reversal_of_id is null
			and not exists (select 1 from folio_lines r where r.reversal_of_id = c.id)
		order by c.id
	`, prop.ID, share.FolioLineID)
	if err != nil {
		return nil, err
	}
	created := make([]models.FolioLine, 0, len(taxes))
	for _, tax := range taxes {
		amount := tax.Amount.Mul(share.Share).Div(share.Amount, 2).Neg()
		if amount.Sign() == 0 {
			continue
		}
		child := models.FolioLine{FolioID: line.FolioID, TaxID: new(tax.TaxID), Kind: models.TransactionTax, Description: tax.Description,
			Quantity: 1, UnitAmount: amount, Amount: amount, PostingDate: line.PostingDate, ServiceDate: line.ServiceDate,
			ParentLineID: new(line.ID), IdempotencyKey: fmt.Sprintf("%s:tax:%d", line.IdempotencyKey, tax.TaxID), UserID: line.UserID}
		if err := model.Create(ctx, &child); err != nil {
			return nil, err
		}
		created = append(created, child)
	}
	return created, nil
}

func RemoveFolioDiscount(ctx context.Context, prop *models.Property, actor *models.User, stayID, lineID int64) ([]models.FolioLine, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) ([]models.FolioLine, error) {
		if err := EnsureBusinessDateOpen(ctx, prop.ID, prop.BusinessDate); err != nil {
			return nil, err
		}
		folio, err := lockActiveFolio(ctx, prop.ID, stayID)
		if err != nil {
			return nil, err
		}
		line, err := model.Query[models.FolioLine]().WhereEq("id", lineID).WhereEq("folio_id", folio.ID).First(ctx)
		if err != nil {
			return nil, err
		}
		if line.Kind != models.TransactionAdjustment || line.ParentLineID == nil || line.ReversalOfID != nil {
			return nil, ErrNotADiscount
		}
		reversed, err := db.SelectOne[bool](ctx, `select exists(select 1 from folio_lines where reversal_of_id in (?, ?))`, line.ID, *line.ParentLineID)
		if err != nil {
			return nil, err
		}
		if reversed {
			return nil, ErrAlreadyReversed
		}
		if folio.Status != models.FolioOpen {
			return nil, ErrFolioNotOpen
		}
		lines, err := writeLineReversals(ctx, prop, actor, folio.ID, line)
		if err != nil {
			return nil, err
		}
		return lines, core.LogActivity(ctx, &prop.ID, actor, "folio.discount_removed", "stay", stayID, map[string]any{"folio_id": folio.ID, "line_id": line.ID})
	})
}
