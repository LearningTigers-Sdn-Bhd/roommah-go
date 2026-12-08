package inventory

import (
	"context"
	"errors"
	"math"
	"slices"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions/core"
	"app/models"
)

var (
	ErrPackagePricingNotPackage = errors.New("Package pricing is only available on active package plans.")
	ErrPackagePricingOverlap    = errors.New("Arrival periods overlap for the same unit type and guest count.")
	ErrPackagePricingInvalid    = errors.New("Enter valid package pricing rows and arrival weekdays.")
	ErrPackagePricingStale      = errors.New("The package plan, unit types or age groups changed. Reload the page and try again.")
)

type PackagePriceInput struct {
	ID           *int64                    `json:"id"`
	UnitTypeID   *int64                    `json:"unit_type_id"`
	ArrivalFrom  date.Date                 `json:"arrival_from"`
	ArrivalTo    date.Date                 `json:"arrival_to"`
	MinPax       *int                      `json:"min_pax"`
	MaxPax       *int                      `json:"max_pax"`
	Amount       numeric.Decimal           `json:"amount"`
	ChildAmounts map[int64]numeric.Decimal `json:"child_amounts"`
}

func FirstPackagePriceOverlap(prices []PackagePriceInput) int {
	for i, cur := range prices {
		for j := range i {
			prev := prices[j]
			if !equalInt64Ptr(prev.UnitTypeID, cur.UnitTypeID) {
				continue
			}
			if cur.ArrivalFrom.After(prev.ArrivalTo) || prev.ArrivalFrom.After(cur.ArrivalTo) {
				continue
			}
			curMin, curMax := paxBounds(cur.MinPax, cur.MaxPax)
			prevMin, prevMax := paxBounds(prev.MinPax, prev.MaxPax)
			if curMin <= prevMax && prevMin <= curMax {
				return i
			}
		}
	}
	return -1
}

func paxBounds(minPax, maxPax *int) (int, int) {
	lo, hi := 1, math.MaxInt
	if minPax != nil {
		lo = *minPax
	}
	if maxPax != nil {
		hi = *maxPax
	}
	return lo, hi
}

func PackagePricesForPlan(ctx context.Context, propertyID, planID int64) ([]models.PackagePrice, error) {
	return model.Query[models.PackagePrice]().
		WhereEq("property_id", propertyID).
		WhereEq("rate_plan_id", planID).
		With("child_amounts").
		OrderBy("unit_type_id").
		OrderBy("arrival_from").
		OrderBy("min_pax").
		OrderBy("id").
		Get(ctx)
}

func PlanArrivalWeekdays(ctx context.Context, planID int64) ([]models.Weekday, error) {
	rows, err := model.Query[models.RatePlanArrivalWeekday]().WhereEq("rate_plan_id", planID).Get(ctx)
	if err != nil {
		return nil, err
	}
	days := make([]models.Weekday, len(rows))
	for i, r := range rows {
		days[i] = r.Weekday
	}
	slices.SortFunc(days, func(a, b models.Weekday) int { return a.ISONumber() - b.ISONumber() })
	return days, nil
}

func SavePackagePricing(
	ctx context.Context,
	prop *models.Property,
	actor *models.User,
	planID int64,
	prices []PackagePriceInput,
	weekdays []models.Weekday,
) error {
	if err := validatePackagePriceInputs(prices, weekdays); err != nil {
		return err
	}
	changed, err := db.TransactionValue(ctx, func(ctx context.Context) (bool, error) {
		plan, err := lockRatePlan(ctx, prop.ID, planID)
		if err != nil {
			return false, err
		}
		if plan.IsArchived() || !plan.IsPackage() || (plan.ParentRatePlanID != nil && len(prices) > 0) {
			return false, ErrPackagePricingNotPackage
		}
		if err := verifyPackagePriceScope(ctx, plan, prices); err != nil {
			return false, err
		}
		pricesChanged, err := syncPackagePricesTx(ctx, plan, prices)
		if err != nil {
			return false, err
		}
		daysChanged, err := syncArrivalWeekdaysTx(ctx, plan.ID, weekdays)
		if err != nil {
			return false, err
		}
		if pricesChanged || daysChanged {
			if err := core.LogActivity(ctx, new(prop.ID), actor, "rate_plan.package_pricing_updated", "rate_plan", plan.ID, nil); err != nil {
				return false, err
			}
		}
		return pricesChanged || daysChanged, nil
	})
	if err == nil && changed {
		notifyRatePlanPrices(ctx, prop.ID, planID)
	}
	return err
}

func validatePackagePriceInputs(prices []PackagePriceInput, weekdays []models.Weekday) error {
	for _, w := range weekdays {
		if !w.IsValid() {
			return ErrPackagePricingInvalid
		}
	}
	for _, p := range prices {
		if p.ArrivalFrom.IsZero() || p.ArrivalTo.IsZero() || p.ArrivalTo.Before(p.ArrivalFrom) {
			return ErrPackagePricingInvalid
		}
		if p.Amount.Sign() < 0 || !p.Amount.Equal(p.Amount.Round(2)) {
			return ErrPackagePricingInvalid
		}
		if (p.MinPax != nil && (*p.MinPax < 1 || *p.MinPax > 99)) || (p.MaxPax != nil && (*p.MaxPax < 1 || *p.MaxPax > 99)) {
			return ErrPackagePricingInvalid
		}
		if p.MinPax != nil && p.MaxPax != nil && *p.MinPax > *p.MaxPax {
			return ErrPackagePricingInvalid
		}
		for _, amt := range p.ChildAmounts {
			if amt.Sign() < 0 || !amt.Equal(amt.Round(2)) {
				return ErrPackagePricingInvalid
			}
		}
	}
	if FirstPackagePriceOverlap(prices) >= 0 {
		return ErrPackagePricingOverlap
	}
	return nil
}

func verifyPackagePriceScope(ctx context.Context, plan models.RatePlan, prices []PackagePriceInput) error {
	linkedTypes, err := RatePlanUnitTypeIDs(ctx, plan)
	if err != nil {
		return err
	}
	ageGroups, err := core.PropertyAgeGroups(ctx, plan.PropertyID)
	if err != nil {
		return err
	}
	validGroups := make(map[int64]bool, len(ageGroups))
	for _, g := range ageGroups {
		validGroups[g.ID] = true
	}
	for _, p := range prices {
		if plan.IsDayPackage() {
			if p.UnitTypeID != nil {
				return ErrPackagePricingStale
			}
		} else if p.UnitTypeID == nil || !slices.Contains(linkedTypes, *p.UnitTypeID) {
			return ErrPackagePricingStale
		}
		for gid := range p.ChildAmounts {
			if !validGroups[gid] {
				return ErrPackagePricingStale
			}
		}
	}
	return nil
}

func syncPackagePricesTx(ctx context.Context, plan models.RatePlan, prices []PackagePriceInput) (bool, error) {
	existing, err := PackagePricesForPlan(ctx, plan.PropertyID, plan.ID)
	if err != nil {
		return false, err
	}
	byID := make(map[int64]models.PackagePrice, len(existing))
	for _, row := range existing {
		byID[row.ID] = row
	}
	kept := make(map[int64]bool, len(prices))
	changed := false
	for _, input := range prices {
		var row *models.PackagePrice
		if input.ID != nil {
			found, ok := byID[*input.ID]
			if !ok {
				return false, ErrPackagePricingStale
			}
			row = &found
			kept[found.ID] = true
		}
		saved, rowChanged, err := upsertPackagePriceRow(ctx, plan, row, input)
		if err != nil {
			return false, err
		}
		childChanged, err := syncPackagePriceChildAmounts(ctx, saved, input.ChildAmounts)
		if err != nil {
			return false, err
		}
		changed = changed || rowChanged || childChanged
	}
	for _, row := range existing {
		if !kept[row.ID] {
			if _, err := db.Exec(ctx, "delete from package_prices where id = ? and rate_plan_id = ?", row.ID, plan.ID); err != nil {
				return false, err
			}
			changed = true
		}
	}
	return changed, nil
}

func upsertPackagePriceRow(ctx context.Context, plan models.RatePlan, existing *models.PackagePrice, input PackagePriceInput) (models.PackagePrice, bool, error) {
	amt := input.Amount.Round(2)
	if existing == nil {
		rec := models.PackagePrice{
			PropertyID: plan.PropertyID, RatePlanID: plan.ID, UnitTypeID: input.UnitTypeID,
			ArrivalFrom: input.ArrivalFrom, ArrivalTo: input.ArrivalTo,
			MinPax: input.MinPax, MaxPax: input.MaxPax, Amount: amt,
		}
		return rec, true, model.Create(ctx, &rec)
	}
	if equalInt64Ptr(existing.UnitTypeID, input.UnitTypeID) &&
		existing.ArrivalFrom == input.ArrivalFrom && existing.ArrivalTo == input.ArrivalTo &&
		equalIntPtr(existing.MinPax, input.MinPax) && equalIntPtr(existing.MaxPax, input.MaxPax) &&
		existing.Amount.Round(2).Equal(amt) {
		return *existing, false, nil
	}
	existing.UnitTypeID, existing.ArrivalFrom, existing.ArrivalTo = input.UnitTypeID, input.ArrivalFrom, input.ArrivalTo
	existing.MinPax, existing.MaxPax, existing.Amount = input.MinPax, input.MaxPax, amt
	return *existing, true, model.Save(ctx, existing)
}

func syncPackagePriceChildAmounts(ctx context.Context, row models.PackagePrice, wanted map[int64]numeric.Decimal) (bool, error) {
	current := make(map[int64]numeric.Decimal, len(row.ChildAmounts))
	for _, c := range row.ChildAmounts {
		current[c.AgeGroupID] = c.Amount.Round(2)
	}
	if childAmountMapsEqual(current, wanted) {
		return false, nil
	}
	if _, err := db.Exec(ctx, "delete from package_price_child_amounts where package_price_id = ?", row.ID); err != nil {
		return false, err
	}
	for gid, amt := range wanted {
		rec := models.PackagePriceChildAmount{PackagePriceID: row.ID, AgeGroupID: gid, Amount: amt.Round(2)}
		if err := model.Create(ctx, &rec); err != nil {
			return false, err
		}
	}
	return true, nil
}

func childAmountMapsEqual(a, b map[int64]numeric.Decimal) bool {
	if len(a) != len(b) {
		return false
	}
	for k, va := range a {
		vb, ok := b[k]
		if !ok || !va.Round(2).Equal(vb.Round(2)) {
			return false
		}
	}
	return true
}

func syncArrivalWeekdaysTx(ctx context.Context, planID int64, weekdays []models.Weekday) (bool, error) {
	unique := make([]models.Weekday, 0, len(weekdays))
	seen := make(map[models.Weekday]bool, len(weekdays))
	for _, w := range weekdays {
		if !seen[w] {
			seen[w] = true
			unique = append(unique, w)
		}
	}
	if len(unique) == len(models.AllWeekdays()) {
		unique = nil
	}
	slices.SortFunc(unique, func(a, b models.Weekday) int { return a.ISONumber() - b.ISONumber() })
	current, err := PlanArrivalWeekdays(ctx, planID)
	if err != nil {
		return false, err
	}
	if slices.Equal(current, unique) {
		return false, nil
	}
	if _, err := db.Exec(ctx, "delete from rate_plan_arrival_weekdays where rate_plan_id = ?", planID); err != nil {
		return false, err
	}
	for _, w := range unique {
		rec := models.RatePlanArrivalWeekday{RatePlanID: planID, Weekday: w}
		if err := model.Create(ctx, &rec); err != nil {
			return false, err
		}
	}
	return true, nil
}

func equalIntPtr(a, b *int) bool {
	if a == nil && b == nil {
		return true
	}
	if a == nil || b == nil {
		return false
	}
	return *a == *b
}
