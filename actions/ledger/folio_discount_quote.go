package ledger

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/models"
)

var (
	ErrDiscountNotFound        = errors.New("This discount is not available. Choose an active discount.")
	ErrDiscountNothingEligible = errors.New("No charges on this folio can take this discount.")
	ErrDiscountAmountRequired  = errors.New("Enter the discount amount.")
	ErrDiscountAmountInvalid   = errors.New("Enter an amount above 0.00 and no more than the eligible charges.")
	ErrDiscountOverride        = errors.New("This discount has a set amount that staff cannot change.")
	ErrDiscountQuoteChanged    = errors.New("Folio charges changed. Review the discount again.")
)

type DiscountQuoteLine struct {
	FolioLineID int64           `json:"folio_line_id"`
	Description string          `json:"description"`
	Amount      numeric.Decimal `json:"amount"`
	Share       numeric.Decimal `json:"share"`
}

type DiscountQuote struct {
	Lines         []DiscountQuoteLine `json:"lines"`
	Subtotal      numeric.Decimal     `json:"subtotal"`
	Amount        *numeric.Decimal    `json:"amount"`
	Fingerprint   string              `json:"fingerprint"`
	AmountRefusal error               `json:"-"`
	NeedsOpen     bool                `json:"needs_open"`
}

type discountTarget struct {
	ID          int64
	Description string
	Amount      numeric.Decimal
}

// QuoteFolioDiscount lists the eligible charges and the amount. The caller holds the folio lock when it posts.
func QuoteFolioDiscount(ctx context.Context, prop *models.Property, folio models.Folio, discount models.Discount, entered *numeric.Decimal) (DiscountQuote, error) {
	quote := DiscountQuote{Lines: []DiscountQuoteLine{}, Subtotal: numeric.FromInt(0).Round(2)}
	if folio.Status != models.FolioOpen {
		return quote, nil
	}
	targets, err := discountTargets(ctx, prop, folio.ID, discount)
	if err != nil {
		return quote, err
	}
	for _, target := range targets {
		quote.Subtotal = quote.Subtotal.Add(target.Amount)
	}
	quote.Fingerprint, err = discountFingerprint(ctx, prop, discount, targets)
	if err != nil {
		return quote, err
	}
	amount, needsOpen, refusal := discountAmount(discount, entered, quote.Subtotal)
	quote.Amount, quote.NeedsOpen, quote.AmountRefusal = amount, needsOpen, refusal
	quote.Lines = discountShares(discount, targets, amount, quote.Subtotal)
	return quote, nil
}

func discountTargets(ctx context.Context, prop *models.Property, folioID int64, discount models.Discount) ([]discountTarget, error) {
	return db.Select[discountTarget](ctx, `
		select l.id, l.description, l.amount from folio_lines l
		left join charge_items ci on ci.id = l.charge_item_id and ci.property_id = ?
		left join transaction_codes code on code.property_id = ? and code.id = coalesce(ci.transaction_code_id,
			case when l.source_type = 'stay_night' then (select u.id from transaction_codes u where u.property_id = ? and u.system_key = 'unit_revenue') end)
		where l.folio_id = ? and l.kind = 'charge' and l.parent_line_id is null and l.reversal_of_id is null
			and l.amount > 0 and l.posting_date <= ?
			and not exists (select 1 from folio_lines r where r.reversal_of_id = l.id)
			and not exists (select 1 from folio_lines d where d.parent_line_id = l.id and d.kind = 'adjustment'
				and not exists (select 1 from folio_lines dr where dr.reversal_of_id = d.id))
			and (? = 'all_charges' or (? = 'unit_only' and code.category = 'unit')
				or (? = 'selected' and code.id in (select transaction_code_id from discount_transaction_codes where discount_id = ?)))
		order by l.id
	`, prop.ID, prop.ID, prop.ID, folioID, prop.BusinessDate, discount.Scope, discount.Scope, discount.Scope, discount.ID)
}

func discountAmount(discount models.Discount, entered *numeric.Decimal, subtotal numeric.Decimal) (*numeric.Decimal, bool, error) {
	if discount.Type == models.DiscountPercent {
		return nil, false, nil
	}
	amount := entered
	if amount == nil {
		amount = discount.Value
	}
	if amount == nil {
		return nil, true, ErrDiscountAmountRequired
	}
	value := *amount
	if value.Sign() <= 0 || !value.Equal(value.Round(2)) || value.Cmp(subtotal) > 0 {
		return nil, true, ErrDiscountAmountInvalid
	}
	changed := discount.Type == models.DiscountOpen || discount.Value == nil || !value.Equal(*discount.Value)
	if changed && discount.Type == models.DiscountFixed && !discount.AllowOverride {
		return nil, true, ErrDiscountOverride
	}
	value = value.Round(2)
	return &value, changed, nil
}

// A fixed or open amount splits in proportion to each net amount; the last charge takes the rounding remainder.
func discountShares(discount models.Discount, targets []discountTarget, amount *numeric.Decimal, subtotal numeric.Decimal) []DiscountQuoteLine {
	lines := make([]DiscountQuoteLine, 0, len(targets))
	left := numeric.FromInt(0)
	if amount != nil {
		left = *amount
	}
	for i, target := range targets {
		line := DiscountQuoteLine{FolioLineID: target.ID, Description: target.Description, Amount: target.Amount}
		switch {
		case discount.Type == models.DiscountPercent:
			line.Share = target.Amount.Mul(*discount.Value).Div(numeric.FromInt(100), 2)
		case amount == nil:
			line.Share = numeric.FromInt(0).Round(2)
		case i == len(targets)-1:
			line.Share = left.Round(2)
		default:
			line.Share = amount.Mul(target.Amount).Div(subtotal, 2)
			left = left.Sub(line.Share)
		}
		lines = append(lines, line)
	}
	return lines
}

func discountFingerprint(ctx context.Context, prop *models.Property, discount models.Discount, targets []discountTarget) (string, error) {
	codes, err := db.Select[int64](ctx, "select transaction_code_id from discount_transaction_codes where discount_id = ? order by transaction_code_id", discount.ID)
	if err != nil {
		return "", err
	}
	value := ""
	if discount.Value != nil {
		value = discount.Value.String()
	}
	var b strings.Builder
	fmt.Fprintf(&b, "%d|%s|%s|%s|%s|%v|%s", discount.ID, discount.UpdatedAt.UTC().Format("2006-01-02T15:04:05.000000"),
		discount.Type, value, discount.Scope, codes, prop.BusinessDate)
	for _, target := range targets {
		fmt.Fprintf(&b, "|%d:%s", target.ID, target.Amount.Round(2))
	}
	sum := sha256.Sum256([]byte(b.String()))
	return hex.EncodeToString(sum[:]), nil
}

// QuoteStayDiscount quotes a discount for the stay's live folio, for the review step on the folio page.
func QuoteStayDiscount(ctx context.Context, prop *models.Property, stayID, discountID int64, entered *numeric.Decimal) (DiscountQuote, error) {
	folio, ok, err := loadActiveFolio(ctx, prop.ID, stayID)
	if err != nil {
		return DiscountQuote{}, err
	}
	if !ok {
		return DiscountQuote{}, ErrDiscountNothingEligible
	}
	discount, err := model.Query[models.Discount]().WhereEq("property_id", prop.ID).WhereEq("id", discountID).WhereEq("active", true).First(ctx)
	if db.IsNotFound(err) {
		return DiscountQuote{}, ErrDiscountNotFound
	}
	if err != nil {
		return DiscountQuote{}, err
	}
	return QuoteFolioDiscount(ctx, prop, folio, discount, entered)
}

type FolioDiscountOption struct {
	ID            int64               `json:"id"`
	Name          string              `json:"name"`
	Type          models.DiscountType `json:"type"`
	Value         *numeric.Decimal    `json:"value"`
	AllowOverride bool                `json:"allow_override"`
}

func FolioDiscountOptions(ctx context.Context, propertyID int64) ([]FolioDiscountOption, error) {
	return db.Select[FolioDiscountOption](ctx, `select d.id, c.name, d.type, d.value, d.allow_override
		from discounts d join transaction_codes c on c.id = d.transaction_code_id and c.property_id = d.property_id
		where d.property_id = ? and d.active order by d.position, d.id`, propertyID)
}
