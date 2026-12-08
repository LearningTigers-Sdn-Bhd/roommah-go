package inventory

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/models"
)

var (
	ErrRateMissing       = errors.New("no nightly rate is configured for one or more nights of this stay")
	ErrStayAdultsInvalid = errors.New("at least one adult is required")
	ErrStayBedsInvalid   = errors.New("at least one bed is required")
)

type QuotedNight struct {
	Date             date.Date       `json:"date"`
	BaseAmount       numeric.Decimal `json:"base_amount"`
	ExtraAmount      numeric.Decimal `json:"extra_amount"`
	SupplementAmount numeric.Decimal `json:"supplement_amount"`
	DiscountAmount   numeric.Decimal `json:"discount_amount"`
	Amount           numeric.Decimal `json:"amount"`
}

type StayQuote struct {
	Nights         []QuotedNight   `json:"nights"`
	DiscountAmount numeric.Decimal `json:"discount_amount"`
	Total          numeric.Decimal `json:"total"`
}

type RestrictionViolation struct {
	Code    string    `json:"code"`
	Date    date.Date `json:"date"`
	Message string    `json:"message"`
}

func QuoteStay(ctx context.Context, plan models.RatePlan, unitType models.UnitType, arrival, departure date.Date, adults, children int, childAges ...int) (StayQuote, error) {
	return QuoteStayWithGoLive(ctx, plan, unitType, arrival, departure, nil, adults, children, childAges...)
}

// QuoteBeds prices a per-bed stay for beds beds (at least 1).
func QuoteBeds(ctx context.Context, plan models.RatePlan, unitType models.UnitType, arrival, departure date.Date, beds int) (StayQuote, error) {
	if beds < 1 {
		return StayQuote{}, ErrStayBedsInvalid
	}
	return quoteStayInternal(ctx, plan, unitType, arrival, departure, nil, 1, 0, beds, nil)
}

// IsChildBed reports whether a party represents a child occupying their own dorm bed (0 adults, 1 child on a bed unit type).
func IsChildBed(unitType models.UnitType, adults, children int) bool {
	return unitType.IsBedType() && adults == 0 && children == 1
}

// QuoteStayWithGoLive prices a stay, allowing missing daily rates before goLive to fall back to 0.00 (never charged).
func QuoteStayWithGoLive(ctx context.Context, plan models.RatePlan, unitType models.UnitType, arrival, departure date.Date, goLive *date.Date, adults, children int, childAges ...int) (StayQuote, error) {
	return quoteStayInternal(ctx, plan, unitType, arrival, departure, goLive, adults, children, 1, childAges)
}

func quoteStayInternal(ctx context.Context, plan models.RatePlan, unitType models.UnitType, arrival, departure date.Date, goLive *date.Date, adults, children, beds int, childAges []int) (StayQuote, error) {
	if plan.PricingBasis == models.PricingDayUse || plan.IsDayPackage() {
		return StayQuote{}, ErrDayUsePlan
	}
	if plan.IsPackage() {
		return QuotePackageStayWithParty(ctx, plan, unitType, arrival, departure, adults, children, childAges, nil)
	}

	if !departure.After(arrival) {
		return StayQuote{}, ErrInvalidStayDates
	}
	if adults < 1 && !IsChildBed(unitType, adults, children) {
		return StayQuote{}, ErrStayAdultsInvalid
	}
	if plan.PricingBasis == models.PricingPerBed && beds < 1 {
		return StayQuote{}, ErrStayBedsInvalid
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
	party, err := resolveRateQuoteParty(ctx, source, adults, children, childAges)
	if err != nil {
		return StayQuote{}, err
	}
	party.beds = max(1, beds)
	if party.adults > adults && party.adults > unitType.MaxAdults {
		return StayQuote{}, ErrAdultsExceedUnitMax
	}
	ratesByDate, occByRate, hasAnyDaily, err := loadStayDailyRates(ctx, source.ID, unitType.ID, arrival, departure)
	if err != nil {
		return StayQuote{}, err
	}

	nights := make([]QuotedNight, 0, arrival.DaysUntil(departure))
	zero := numeric.FromInt(0).Round(2)
	for d := arrival; d.Before(departure); d = d.AddDays(1) {
		night, err := priceSingleNight(source, unitType, d, party, ratesByDate[d], occByRate, hasAnyDaily)
		if errors.Is(err, ErrRateMissing) && goLive != nil && d.Before(*goLive) {
			nights = append(nights, QuotedNight{Date: d, BaseAmount: zero, ExtraAmount: zero, SupplementAmount: zero, DiscountAmount: zero, Amount: zero})
			continue
		}
		if err != nil {
			return StayQuote{}, err
		}
		nights = append(nights, applyRateDerivation(night, plan, party.adults, party.children, party.beds))
	}

	if err := ensureNightlyInclusionsFit(ctx, plan, nights, party.adults+party.children); err != nil {
		return StayQuote{}, err
	}

	discounts, err := model.Query[models.RatePlanStayDiscount]().WhereEq("rate_plan_id", plan.ID).OrderBy("min_nights").Get(ctx)
	if err != nil {
		return StayQuote{}, err
	}

	return applyStayDiscounts(nights, discounts, discountUnitsForPlan(source.PricingBasis, party)), nil
}

func ensureNightlyInclusionsFit(ctx context.Context, plan models.RatePlan, nights []QuotedNight, guests int) error {
	if plan.IsComplimentary {
		return nil
	}
	inclusions, err := RatePlanInclusions(ctx, plan.PropertyID, plan.ID)
	if err != nil {
		return err
	}
	return CheckNightlyInclusions(nights, inclusions, guests)
}

func CheckRestrictions(ctx context.Context, planID, unitTypeID int64, arrival, departure date.Date) ([]RestrictionViolation, error) {
	if !departure.After(arrival) {
		return nil, nil
	}

	rows, err := db.Select[models.DailyRate](ctx, `
		select * from daily_rates
		where rate_plan_id = ? and unit_type_id = ? and date >= ? and date <= ?
		order by date asc
	`, planID, unitTypeID, arrival, departure)
	if err != nil {
		return nil, err
	}

	byDate := make(map[date.Date]models.DailyRate, len(rows))
	for _, r := range rows {
		byDate[r.Date] = r
	}

	var violations []RestrictionViolation
	stayLen := arrival.DaysUntil(departure)

	for d := arrival; d.Before(departure); d = d.AddDays(1) {
		if r, ok := byDate[d]; ok && r.StopSell {
			violations = append(violations, RestrictionViolation{Code: "stop_sell", Date: d, Message: fmt.Sprintf("Stop sell on %s", d)})
		}
	}
	if r, ok := byDate[arrival]; ok {
		if r.ClosedToArrival {
			violations = append(violations, RestrictionViolation{Code: "closed_to_arrival", Date: arrival, Message: fmt.Sprintf("Closed to arrival on %s", arrival)})
		}
		if r.MinStay != nil && stayLen < *r.MinStay {
			violations = append(violations, RestrictionViolation{Code: "min_stay", Date: arrival, Message: fmt.Sprintf("Minimum stay is %d nights", *r.MinStay)})
		}
		if r.MaxStay != nil && stayLen > *r.MaxStay {
			violations = append(violations, RestrictionViolation{Code: "max_stay", Date: arrival, Message: fmt.Sprintf("Maximum stay is %d nights", *r.MaxStay)})
		}
	}
	if r, ok := byDate[departure]; ok && r.ClosedToDeparture {
		violations = append(violations, RestrictionViolation{Code: "closed_to_departure", Date: departure, Message: fmt.Sprintf("Closed to departure on %s", departure)})
	}
	if weekdayErr, err := checkArrivalWeekday(ctx, planID, arrival); err != nil {
		return nil, err
	} else if weekdayErr != nil {
		violations = append(violations, *weekdayErr)
	}

	return violations, nil
}

func checkArrivalWeekday(ctx context.Context, planID int64, arrival date.Date) (*RestrictionViolation, error) {
	allowed, err := PlanArrivalWeekdays(ctx, planID)
	if err != nil || len(allowed) == 0 {
		return nil, err
	}
	day := models.WeekdayForDate(arrival)
	if slices.Contains(allowed, day) {
		return nil, nil
	}
	labels := make([]string, len(allowed))
	for i, w := range allowed {
		labels[i] = w.Label()
	}
	return &RestrictionViolation{
		Code:    "arrival_weekday",
		Date:    arrival,
		Message: fmt.Sprintf("Arrival on %s is not allowed. Allowed days: %s.", day.Label(), strings.Join(labels, ", ")),
	}, nil
}

func loadStayDailyRates(ctx context.Context, planID, unitTypeID int64, arrival, departure date.Date) (map[date.Date]*models.DailyRate, map[int64]map[int]numeric.Decimal, bool, error) {
	hasAny, err := db.SelectOne[bool](ctx, "select exists(select 1 from daily_rates where rate_plan_id = ? and unit_type_id = ?)", planID, unitTypeID)
	if err != nil {
		return nil, nil, false, err
	}

	rows, err := db.Select[models.DailyRate](ctx, `
		select * from daily_rates
		where rate_plan_id = ? and unit_type_id = ? and date >= ? and date < ?
	`, planID, unitTypeID, arrival, departure)
	if err != nil {
		return nil, nil, false, err
	}

	byDate := make(map[date.Date]*models.DailyRate, len(rows))
	occByRate := make(map[int64]map[int]numeric.Decimal, len(rows))
	for i := range rows {
		byDate[rows[i].Date] = &rows[i]
	}
	prices, err := db.Select[models.RateOccupancyPrice](ctx, `select o.* from rate_occupancy_prices o
		join daily_rates d on d.id = o.daily_rate_id where d.rate_plan_id = ? and d.unit_type_id = ? and d.date >= ? and d.date < ?`,
		planID, unitTypeID, arrival, departure)
	if err != nil {
		return nil, nil, false, err
	}
	for _, p := range prices {
		if occByRate[p.DailyRateID] == nil {
			occByRate[p.DailyRateID] = make(map[int]numeric.Decimal)
		}
		occByRate[p.DailyRateID][p.Adults] = p.Amount.Round(2)
	}

	return byDate, occByRate, hasAny, nil
}

func priceSingleNight(
	plan models.RatePlan,
	unitType models.UnitType,
	day date.Date,
	party rateQuoteParty,
	row *models.DailyRate,
	occByRate map[int64]map[int]numeric.Decimal,
	hasAnyDaily bool,
) (QuotedNight, error) {
	zero := numeric.MustParse("0.00")

	if plan.IsComplimentary {
		return QuotedNight{Date: day, BaseAmount: zero, ExtraAmount: zero, SupplementAmount: zero, DiscountAmount: zero, Amount: zero}, nil
	}
	var baseRate numeric.Decimal
	var occ map[int]numeric.Decimal
	switch {
	case row != nil && row.Amount != nil:
		baseRate = row.Amount.Round(2)
		occ = occByRate[row.ID]
	case !hasAnyDaily && plan.NightlyRate.Sign() > 0:
		baseRate = plan.NightlyRate.Round(2)
	default:
		return QuotedNight{}, fmt.Errorf("%w (%s)", ErrRateMissing, day)
	}

	childExtra := party.childAmount(plan, baseRate, occ)
	adults := party.adults
	var base, extra, supplement numeric.Decimal
	supplement = zero

	switch plan.PricingBasis {
	case models.PricingPerBed:
		beds := max(1, party.beds)
		base = baseRate.Mul(numeric.FromInt(int64(beds))).Round(2)
		extra = zero
	case models.PricingPerGuest:
		if occPrice, ok := occ[adults]; ok {
			base = occPrice.Round(2)
		} else {
			base = baseRate.Mul(numeric.FromInt(int64(adults))).Round(2)
			if adults == 1 && !party.sharesWithChild {
				supplement = plan.SingleSupplement.Round(2)
			}
		}
		extra = childExtra
	default:
		if occPrice, ok := occ[adults]; ok {
			base = occPrice.Round(2)
			extra = childExtra
		} else {
			base = baseRate
			extraAdults := max(0, adults-unitType.BaseOccupancy)
			adultExtra := plan.ExtraAdultAmount.Mul(numeric.FromInt(int64(extraAdults))).Round(2)
			extra = adultExtra.Add(childExtra).Round(2)
		}
	}

	total := base.Add(extra).Add(supplement).Round(2)
	return QuotedNight{
		Date:             day,
		BaseAmount:       base,
		ExtraAmount:      extra,
		SupplementAmount: supplement,
		DiscountAmount:   zero,
		Amount:           total,
	}, nil
}

func discountUnitsForPlan(basis models.PricingBasis, party rateQuoteParty) int {
	if basis == models.PricingPerBed {
		return max(1, party.beds)
	}
	return 1
}

func applyStayDiscounts(nights []QuotedNight, rules []models.RatePlanStayDiscount, discountUnits int) StayQuote {
	stayLen := len(nights)
	var active *models.RatePlanStayDiscount
	for i := range rules {
		if rules[i].MinNights <= stayLen {
			active = &rules[i]
		}
	}

	hundred := numeric.FromInt(100)
	units := numeric.FromInt(int64(max(1, discountUnits)))
	totalDisc := numeric.MustParse("0.00")
	totalAmt := numeric.MustParse("0.00")

	for i := range nights {
		preTotal := nights[i].BaseAmount.Add(nights[i].ExtraAmount).Add(nights[i].SupplementAmount).Round(2)
		disc := numeric.MustParse("0.00")
		if active != nil && (i+1) >= active.FromNight {
			if active.DiscountType == models.StayDiscountPercent {
				disc = preTotal.Mul(active.Value).Div(hundred, 2)
			} else {
				disc = active.Value.Mul(units).Round(2)
			}
			if disc.Cmp(preTotal) > 0 {
				disc = preTotal
			}
		}
		nights[i].DiscountAmount = disc
		nights[i].Amount = preTotal.Sub(disc).Round(2)
		totalDisc = totalDisc.Add(disc).Round(2)
		totalAmt = totalAmt.Add(nights[i].Amount).Round(2)
	}

	return StayQuote{Nights: nights, DiscountAmount: totalDisc, Total: totalAmt}
}
