package inventory

import (
	"context"
	"fmt"
	"slices"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/numeric"

	"app/models"
)

func mapPackageGuests(groups []models.PropertyAgeGroup, adults int, ages []int) (int, []int64, bool, error) {
	groupIDs := make([]int64, 0, len(ages))
	sharesWithChild := false
	for _, age := range ages {
		if age < 0 || age > 17 {
			return 0, nil, false, ErrChildAgesInvalid
		}
		idx := slices.IndexFunc(groups, func(g models.PropertyAgeGroup) bool { return g.MinAge <= age && age <= g.MaxAge })
		if idx < 0 {
			adults++
			continue
		}
		groupIDs = append(groupIDs, groups[idx].ID)
		if idx > 0 || len(groups) == 1 {
			sharesWithChild = true
		}
	}
	return adults, groupIDs, sharesWithChild, nil
}

func computePayingPax(groups []models.PropertyAgeGroup, childPrices []models.RatePlanChildPrice, stayAdults int, stayGroups []int64, party *QuoteParty) (int, error) {
	adults, groupIDs := stayAdults, stayGroups
	if party != nil {
		var err error
		adults, groupIDs, _, err = mapPackageGuests(groups, party.Adults, party.ChildAges)
		if err != nil {
			return 0, err
		}
	}
	freeGroups := make(map[int64]bool)
	for _, cp := range childPrices {
		if cp.Pricing == models.AgePriceFree {
			freeGroups[cp.AgeGroupID] = true
		}
	}
	paying := adults
	for _, gid := range groupIDs {
		if !freeGroups[gid] {
			paying++
		}
	}
	return paying, nil
}

func findPackagePriceRow(ctx context.Context, source models.RatePlan, unitType *models.UnitType, arrival date.Date, payingPax int) (models.PackagePrice, error) {
	q := `select * from package_prices where property_id = ? and rate_plan_id = ? and arrival_from <= ? and arrival_to >= ?
		and (min_pax is null or min_pax <= ?) and (max_pax is null or max_pax >= ?)`
	args := []any{source.PropertyID, source.ID, arrival, arrival, payingPax, payingPax}
	if unitType == nil {
		q += ` and unit_type_id is null`
	} else {
		q += ` and unit_type_id = ?`
		args = append(args, unitType.ID)
	}
	q += ` order by id asc limit 1`
	row, err := db.SelectOne[models.PackagePrice](ctx, q, args...)
	if db.IsNotFound(err) {
		return models.PackagePrice{}, fmt.Errorf("%w (%s)", ErrPackagePriceMissing, arrival)
	}
	if err != nil {
		return models.PackagePrice{}, err
	}
	row.ChildAmounts, err = db.Select[models.PackagePriceChildAmount](ctx, "select * from package_price_child_amounts where package_price_id = ?", row.ID)
	return row, err
}

func buildPackageParts(
	source models.RatePlan,
	unitType *models.UnitType,
	row models.PackagePrice,
	groups []models.PropertyAgeGroup,
	planChildPrices []models.RatePlanChildPrice,
	adults int,
	groupIDs []int64,
	childCount int,
	sharesWithChild bool,
) ([]PackagePricePart, error) {
	amount := row.Amount.Round(2)
	if source.PackageUnit != nil && *source.PackageUnit == models.PackageUnitPerUnit {
		baseOcc := 1
		if unitType != nil {
			baseOcc = unitType.BaseOccupancy
		}
		parts := []PackagePricePart{{Label: "Unit", Quantity: 1, UnitAmount: amount, Amount: amount}}
		if extraAdults := max(0, adults-baseOcc); extraAdults > 0 {
			unitAmt := source.ExtraAdultAmount.Round(2)
			parts = append(parts, PackagePricePart{Label: "Extra adult", Quantity: extraAdults, UnitAmount: unitAmt, Amount: unitAmt.Mul(numeric.FromInt(int64(extraAdults))).Round(2), Extra: true})
		}
		if childCount > 0 {
			unitAmt := source.ExtraChildAmount.Round(2)
			parts = append(parts, PackagePricePart{Label: "Extra child", Quantity: childCount, UnitAmount: unitAmt, Amount: unitAmt.Mul(numeric.FromInt(int64(childCount))).Round(2), Extra: true})
		}
		return parts, nil
	}
	return buildPerGuestPackageParts(source, row, groups, planChildPrices, adults, groupIDs, sharesWithChild)
}

func buildPerGuestPackageParts(
	source models.RatePlan,
	row models.PackagePrice,
	groups []models.PropertyAgeGroup,
	planChildPrices []models.RatePlanChildPrice,
	adults int,
	groupIDs []int64,
	sharesWithChild bool,
) ([]PackagePricePart, error) {
	amount := row.Amount.Round(2)
	adultLabel := "Adults"
	if adults == 1 {
		adultLabel = "Adult"
	}
	parts := []PackagePricePart{{
		Label: adultLabel, Quantity: adults, UnitAmount: amount, Amount: amount.Mul(numeric.FromInt(int64(adults))).Round(2),
	}}
	groupLabels := make(map[int64]string, len(groups))
	for _, g := range groups {
		groupLabels[g.ID] = g.Label
	}
	for _, gid := range groupIDs {
		childAmt, err := packageChildAmount(row, planChildPrices, gid, amount)
		if err != nil {
			return nil, err
		}
		label := groupLabels[gid]
		if label == "" {
			label = "Child"
		}
		parts = append(parts, PackagePricePart{Label: label, Quantity: 1, UnitAmount: childAmt, Amount: childAmt, Extra: true})
	}
	if adults == 1 && !sharesWithChild && source.SingleSupplement.Sign() > 0 {
		sup := source.SingleSupplement.Round(2)
		parts = append(parts, PackagePricePart{Label: "Single supplement", Quantity: 1, UnitAmount: sup, Amount: sup})
	}
	return parts, nil
}

func packageChildAmount(row models.PackagePrice, planPrices []models.RatePlanChildPrice, groupID int64, adultAmount numeric.Decimal) (numeric.Decimal, error) {
	for _, ca := range row.ChildAmounts {
		if ca.AgeGroupID == groupID {
			return ca.Amount.Round(2), nil
		}
	}
	for _, cp := range planPrices {
		if cp.AgeGroupID != groupID {
			continue
		}
		switch cp.Pricing {
		case models.AgePriceFree:
			return numeric.MustParse("0.00"), nil
		case models.AgePriceFixed:
			if cp.Value == nil {
				return numeric.Decimal{}, ErrChildPriceMissing
			}
			return cp.Value.Round(2), nil
		case models.AgePricePercent:
			if cp.Value == nil {
				return numeric.Decimal{}, ErrChildPriceMissing
			}
			return adultAmount.Mul(*cp.Value).Div(numeric.FromInt(100), 2).Round(2), nil
		}
	}
	return numeric.Decimal{}, ErrChildPriceMissing
}
