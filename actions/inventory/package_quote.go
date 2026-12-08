package inventory

import (
	"context"
	"errors"
	"fmt"

	"go.laravel.com/date"
	"go.laravel.com/numeric"

	"app/actions/core"
	"app/models"
)

var (
	ErrStayLengthMismatch     = errors.New("stay_length_mismatch")
	ErrPackagePriceMissing    = errors.New("package_price_missing")
	ErrPackageBelowInclusions = errors.New("The package price is less than its inclusions.")
	ErrRateBelowInclusions    = errors.New("rate_below_inclusions")
)

type QuoteParty struct {
	Adults    int   `json:"adults"`
	ChildAges []int `json:"child_ages"`
}

type PackagePricePart struct {
	Label      string          `json:"label"`
	Quantity   int             `json:"quantity"`
	UnitAmount numeric.Decimal `json:"unit_amount"`
	Amount     numeric.Decimal `json:"amount"`
	Extra      bool            `json:"extra"`
}

type PackageBreakdown struct {
	Parts     []PackagePricePart `json:"parts"`
	PayingPax int                `json:"paying_pax"`
	MinPax    *int               `json:"min_pax"`
	MaxPax    *int               `json:"max_pax"`
	Total     numeric.Decimal    `json:"total"`
}

func SpreadByInclusions(total numeric.Decimal, firstNight []bool, inclusions []models.RatePlanInclusion, guests int) ([]numeric.Decimal, error) {
	if len(firstNight) == 0 {
		return nil, nil
	}
	if guests < 1 {
		return nil, ErrInclusionGuestsRequired
	}
	nightIncs := make([]numeric.Decimal, len(firstNight))
	incSum := numeric.MustParse("0.00")
	for i, first := range firstNight {
		amt := InclusionTotal(inclusions, guests, first)
		nightIncs[i] = amt
		incSum = incSum.Add(amt).Round(2)
	}
	room := total.Round(2).Sub(incSum).Round(2)
	if room.Sign() < 0 {
		return nil, ErrPackageBelowInclusions
	}
	shares := core.AllocateEvenCentsFloorToFirst(room, len(firstNight))
	out := make([]numeric.Decimal, len(firstNight))
	for i := range firstNight {
		out[i] = nightIncs[i].Add(shares[i]).Round(2)
	}
	return out, nil
}

func FitPackageInclusions(nights []QuotedNight, inclusions []models.RatePlanInclusion, guests int) ([]QuotedNight, error) {
	if len(nights) == 0 {
		return nights, nil
	}
	baseSum := numeric.MustParse("0.00")
	extraSum := numeric.MustParse("0.00")
	firstFlags := make([]bool, len(nights))
	for i, n := range nights {
		baseSum = baseSum.Add(n.BaseAmount).Round(2)
		extraSum = extraSum.Add(n.ExtraAmount).Round(2)
		firstFlags[i] = i == 0
	}
	total := baseSum.Add(extraSum).Round(2)
	nightTotals, err := SpreadByInclusions(total, firstFlags, inclusions, guests)
	if err != nil {
		return nil, err
	}
	if InclusionTotal(inclusions, guests, true).IsZero() {
		return nights, nil
	}
	extras := make([]numeric.Decimal, len(nights))
	if !extraSum.IsZero() {
		extras = core.AllocateDecimalByWeights(extraSum, nightTotals)
	} else {
		zero := numeric.MustParse("0.00")
		for i := range extras {
			extras[i] = zero
		}
	}
	out := make([]QuotedNight, len(nights))
	for i, n := range nights {
		out[i] = QuotedNight{
			Date:             n.Date,
			BaseAmount:       nightTotals[i].Sub(extras[i]).Round(2),
			ExtraAmount:      extras[i].Round(2),
			SupplementAmount: n.SupplementAmount,
			DiscountAmount:   n.DiscountAmount,
			Amount:           nightTotals[i].Round(2),
		}
	}
	return out, nil
}

func CheckNightlyInclusions(nights []QuotedNight, inclusions []models.RatePlanInclusion, guests int) error {
	if len(inclusions) == 0 || len(nights) == 0 {
		return nil
	}
	for i, n := range nights {
		preTotal := n.BaseAmount.Add(n.ExtraAmount).Add(n.SupplementAmount).Round(2)
		need := InclusionTotal(inclusions, guests, i == 0)
		if preTotal.Cmp(need) < 0 {
			return fmt.Errorf("%w (%s)", ErrRateBelowInclusions, n.Date)
		}
	}
	return nil
}

func QuotePackageStayWithParty(
	ctx context.Context,
	plan models.RatePlan,
	unitType models.UnitType,
	arrival, departure date.Date,
	adults, children int,
	childAges []int,
	party *QuoteParty,
) (StayQuote, error) {
	if !plan.IsPackage() || plan.IsDayPackage() {
		return StayQuote{}, ErrDayUsePlan
	}
	if !departure.After(arrival) {
		return StayQuote{}, ErrInvalidStayDates
	}
	if adults < 1 && !IsChildBed(unitType, adults, children) {
		return StayQuote{}, ErrStayAdultsInvalid
	}
	if !unitType.IsBedType() && adults > unitType.MaxAdults {
		return StayQuote{}, ErrAdultsExceedUnitMax
	}
	if unitType.MaxChildren > 0 && children > unitType.MaxChildren && !unitType.IsBedType() {
		return StayQuote{}, ErrChildAgesInvalid
	}
	if plan.PropertyID != unitType.PropertyID {
		return StayQuote{}, ErrRateUnitTypeNotLinked
	}
	if plan.IsArchived() {
		return StayQuote{}, ErrRatePlanArchived
	}
	linked, err := IsPlanLinkedToUnitType(ctx, plan.ID, unitType.ID)
	if err != nil {
		return StayQuote{}, err
	}
	if !linked {
		return StayQuote{}, ErrRateUnitTypeNotLinked
	}
	source, err := ratePlanPriceSource(ctx, plan, unitType.ID)
	if err != nil {
		return StayQuote{}, err
	}
	if source.FixedNights == nil || arrival.DaysUntil(departure) != *source.FixedNights {
		return StayQuote{}, ErrStayLengthMismatch
	}
	return quotePackageWithSource(ctx, plan, source, &unitType, arrival, departure, adults, children, childAges, party)
}

func quotePackageWithSource(
	ctx context.Context,
	plan, source models.RatePlan,
	unitType *models.UnitType,
	arrival, departure date.Date,
	adults, children int,
	childAges []int,
	party *QuoteParty,
) (StayQuote, error) {
	nightsCount := arrival.DaysUntil(departure)
	zero := numeric.MustParse("0.00")
	if plan.IsComplimentary {
		nights := make([]QuotedNight, nightsCount)
		for i := range nightsCount {
			nights[i] = QuotedNight{Date: arrival.AddDays(i), BaseAmount: zero, ExtraAmount: zero, SupplementAmount: zero, DiscountAmount: zero, Amount: zero}
		}
		return StayQuote{Nights: nights, DiscountAmount: zero, Total: zero}, nil
	}
	breakdown, guestCount, err := resolvePackageBreakdown(ctx, plan, source, unitType, arrival, adults, children, childAges, party)
	if err != nil {
		return StayQuote{}, err
	}
	if plan.Derivation != nil && *plan.Derivation == models.DeriveRatePercent && plan.DerivationValue != nil {
		breakdown = applyPackageDerivationToBreakdown(breakdown, *plan.DerivationValue)
	}
	baseTotal, extraTotal := zero, zero
	for _, part := range breakdown.Parts {
		if part.Extra {
			extraTotal = extraTotal.Add(part.Amount).Round(2)
		} else {
			baseTotal = baseTotal.Add(part.Amount).Round(2)
		}
	}
	bases := core.AllocateEvenCentsFloorToFirst(baseTotal, nightsCount)
	extras := core.AllocateEvenCentsFloorToFirst(extraTotal, nightsCount)
	nights := make([]QuotedNight, nightsCount)
	for i := range nightsCount {
		n := QuotedNight{
			Date:             arrival.AddDays(i),
			BaseAmount:       bases[i],
			ExtraAmount:      extras[i],
			SupplementAmount: zero,
			DiscountAmount:   zero,
			Amount:           bases[i].Add(extras[i]).Round(2),
		}
		nights[i] = n
	}
	inclusions, err := RatePlanInclusions(ctx, plan.PropertyID, plan.ID)
	if err != nil {
		return StayQuote{}, err
	}
	fitted, err := FitPackageInclusions(nights, inclusions, guestCount)
	if err != nil {
		return StayQuote{}, err
	}
	total := zero
	for _, n := range fitted {
		total = total.Add(n.Amount).Round(2)
	}
	return StayQuote{Nights: fitted, DiscountAmount: zero, Total: total}, nil
}

func resolvePackageBreakdown(
	ctx context.Context,
	plan, source models.RatePlan,
	unitType *models.UnitType,
	arrival date.Date,
	adults, children int,
	childAges []int,
	party *QuoteParty,
) (PackageBreakdown, int, error) {
	if len(childAges) == 0 && children > 0 {
		// When only children count is passed (without ages), keep children count for per_unit packages.
		if source.UsesChildPrices() {
			return PackageBreakdown{}, 0, ErrChildAgesInvalid
		}
	}
	if len(childAges) > 0 && children > 0 && len(childAges) != children {
		return PackageBreakdown{}, 0, ErrChildAgesInvalid
	}
	groups, err := core.PropertyAgeGroups(ctx, source.PropertyID)
	if err != nil {
		return PackageBreakdown{}, 0, err
	}
	mappedAdults, groupIDs, sharesWithChild, err := mapPackageGuests(groups, adults, childAges)
	if err != nil {
		return PackageBreakdown{}, 0, err
	}
	if unitType != nil && mappedAdults > adults && mappedAdults > unitType.MaxAdults {
		return PackageBreakdown{}, 0, ErrAdultsExceedUnitMax
	}
	childPrices, err := PlanChildPrices(ctx, source.PropertyID, source.ID)
	if err != nil {
		return PackageBreakdown{}, 0, err
	}
	payingPax, err := computePayingPax(groups, childPrices, mappedAdults, groupIDs, party)
	if err != nil {
		return PackageBreakdown{}, 0, err
	}
	row, err := findPackagePriceRow(ctx, source, unitType, arrival, payingPax)
	if err != nil {
		return PackageBreakdown{}, 0, err
	}
	childCount := len(groupIDs)
	if len(childAges) == 0 {
		childCount = max(0, children)
	}
	parts, err := buildPackageParts(source, unitType, row, groups, childPrices, mappedAdults, groupIDs, childCount, sharesWithChild || (unitType != nil && unitType.IsBedType()))
	if err != nil {
		return PackageBreakdown{}, 0, err
	}
	total := numeric.MustParse("0.00")
	for _, p := range parts {
		total = total.Add(p.Amount).Round(2)
	}
	return PackageBreakdown{
		Parts:     parts,
		PayingPax: payingPax,
		MinPax:    row.MinPax,
		MaxPax:    row.MaxPax,
		Total:     total,
	}, mappedAdults + childCount, nil
}
