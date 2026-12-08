package inventory

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/models"
)

type PackageLineInput struct {
	UnitTypeID int64 `json:"unit_type_id"`
	Adults     int   `json:"adults"`
	ChildAges  []int `json:"child_ages"`
}

type PackageRoomQuote struct {
	UnitTypeName string             `json:"unit_type_name"`
	Adults       int                `json:"adults"`
	Children     int                `json:"children"`
	Parts        []PackagePricePart `json:"parts"`
	Total        numeric.Decimal    `json:"total"`
}

type PackageMultiLineQuote struct {
	Total     numeric.Decimal    `json:"total"`
	Totals    []numeric.Decimal  `json:"totals"`
	Rooms     []PackageRoomQuote `json:"rooms"`
	PayingPax int                `json:"paying_pax"`
	MinPax    *int               `json:"min_pax"`
	MaxPax    *int               `json:"max_pax"`
}

func QuoteDayPackage(ctx context.Context, plan models.RatePlan, day date.Date, adults int, childAges []int) (PackageBreakdown, error) {
	if !plan.IsDayPackage() {
		return PackageBreakdown{}, ErrDayUsePlan
	}
	if plan.IsArchived() {
		return PackageBreakdown{}, ErrRatePlanArchived
	}
	if adults < 1 || adults > 99 {
		return PackageBreakdown{}, ErrStayAdultsInvalid
	}
	if len(childAges) > 50 {
		return PackageBreakdown{}, ErrChildAgesInvalid
	}
	source, err := packageDaySource(ctx, plan)
	if err != nil {
		return PackageBreakdown{}, err
	}
	breakdown, _, err := resolvePackageBreakdown(ctx, plan, source, nil, day, adults, len(childAges), childAges, nil)
	if err != nil {
		return PackageBreakdown{}, err
	}
	if plan.ParentRatePlanID != nil && plan.Derivation != nil && *plan.Derivation == models.DeriveRatePercent && plan.DerivationValue != nil {
		breakdown = applyPackageDerivationToBreakdown(breakdown, *plan.DerivationValue)
	}
	return breakdown, nil
}

func packageDaySource(ctx context.Context, plan models.RatePlan) (models.RatePlan, error) {
	if plan.ParentRatePlanID == nil {
		return plan, nil
	}
	parent, err := model.Query[models.RatePlan]().WhereEq("property_id", plan.PropertyID).WhereEq("id", *plan.ParentRatePlanID).First(ctx)
	if db.IsNotFound(err) {
		return parent, ErrRateParentInvalid
	}
	if err != nil {
		return parent, err
	}
	if parent.IsArchived() {
		return parent, ErrRatePlanArchived
	}
	return parent, nil
}

func applyPackageDerivationToBreakdown(breakdown PackageBreakdown, percent numeric.Decimal) PackageBreakdown {
	factor := numeric.FromInt(1).Add(percent.Div(numeric.FromInt(100), 8))
	total := numeric.MustParse("0.00")
	parts := make([]PackagePricePart, len(breakdown.Parts))
	for i, p := range breakdown.Parts {
		unitAmt := nonnegativeRate(p.UnitAmount.Mul(factor).Round(2))
		amt := nonnegativeRate(p.Amount.Mul(factor).Round(2))
		parts[i] = PackagePricePart{Label: p.Label, Quantity: p.Quantity, UnitAmount: unitAmt, Amount: amt, Extra: p.Extra}
		total = total.Add(amt).Round(2)
	}
	breakdown.Parts = parts
	breakdown.Total = total
	return breakdown
}

func QuotePackageLines(ctx context.Context, plan models.RatePlan, packageStart date.Date, lines []PackageLineInput) (PackageMultiLineQuote, error) {
	if !plan.IsPackage() || plan.IsDayPackage() || plan.FixedNights == nil {
		return PackageMultiLineQuote{}, ErrDayUsePlan
	}
	party := QuoteParty{}
	for _, line := range lines {
		party.Adults += line.Adults
		party.ChildAges = append(party.ChildAges, line.ChildAges...)
	}
	departure := packageStart.AddDays(*plan.FixedNights)
	res := PackageMultiLineQuote{
		Total:  numeric.MustParse("0.00"),
		Totals: make([]numeric.Decimal, 0, len(lines)),
		Rooms:  make([]PackageRoomQuote, 0, len(lines)),
	}
	for i, line := range lines {
		ut, err := model.Query[models.UnitType]().WhereEq("property_id", plan.PropertyID).WhereEq("id", line.UnitTypeID).WhereNull("archived_at").First(ctx)
		if err != nil {
			return PackageMultiLineQuote{}, err
		}
		quote, err := QuotePackageStayWithParty(ctx, plan, ut, packageStart, departure, line.Adults, len(line.ChildAges), line.ChildAges, &party)
		if err != nil {
			return PackageMultiLineQuote{}, err
		}
		source, err := ratePlanPriceSource(ctx, plan, ut.ID)
		if err != nil {
			return PackageMultiLineQuote{}, err
		}
		bd, _, err := resolvePackageBreakdown(ctx, plan, source, &ut, packageStart, line.Adults, len(line.ChildAges), line.ChildAges, &party)
		if err != nil {
			return PackageMultiLineQuote{}, err
		}
		if plan.ParentRatePlanID != nil && plan.DerivationValue != nil {
			bd = applyPackageDerivationToBreakdown(bd, *plan.DerivationValue)
		}
		if i == 0 {
			res.PayingPax, res.MinPax, res.MaxPax = bd.PayingPax, bd.MinPax, bd.MaxPax
		}
		res.Totals = append(res.Totals, quote.Total)
		res.Total = res.Total.Add(quote.Total).Round(2)
		res.Rooms = append(res.Rooms, PackageRoomQuote{
			UnitTypeName: ut.Name,
			Adults:       line.Adults,
			Children:     len(line.ChildAges),
			Parts:        bd.Parts,
			Total:        quote.Total,
		})
	}
	return res, nil
}

// PackageCalendarAmount returns the lowest-pax package price row for the date, adjusted if derived.
func PackageCalendarAmount(ctx context.Context, plan models.RatePlan, unitTypeID int64, day date.Date) (*numeric.Decimal, error) {
	source, err := ratePlanPriceSource(ctx, plan, unitTypeID)
	if err != nil {
		return nil, err
	}
	var row models.PackagePrice
	if source.IsDayPackage() {
		row, err = db.SelectOne[models.PackagePrice](ctx, `
			select * from package_prices
			where property_id = ? and rate_plan_id = ? and unit_type_id is null and arrival_from <= ? and arrival_to >= ?
			order by coalesce(min_pax, 1) asc, id asc limit 1
		`, source.PropertyID, source.ID, day, day)
	} else {
		row, err = db.SelectOne[models.PackagePrice](ctx, `
			select * from package_prices
			where property_id = ? and rate_plan_id = ? and unit_type_id = ? and arrival_from <= ? and arrival_to >= ?
			order by coalesce(min_pax, 1) asc, id asc limit 1
		`, source.PropertyID, source.ID, unitTypeID, day, day)
	}
	if db.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	amt := row.Amount.Round(2)
	if plan.ParentRatePlanID != nil && plan.Derivation != nil && *plan.Derivation == models.DeriveRatePercent && plan.DerivationValue != nil {
		factor := numeric.FromInt(1).Add(plan.DerivationValue.Div(numeric.FromInt(100), 8))
		amt = nonnegativeRate(amt.Mul(factor).Round(2))
	}
	return &amt, nil
}
