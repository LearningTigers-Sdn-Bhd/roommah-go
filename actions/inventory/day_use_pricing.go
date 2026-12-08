package inventory

import (
	"context"
	"errors"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/models"
)

var (
	ErrDayUseTimes   = errors.New("Choose a start on the hour or half hour and whole hours ending before midnight.")
	ErrDayUseWindow  = errors.New("This block is outside the hours sold by the day-use plan.")
	ErrDayUsePrice   = errors.New("This plan has no price for the selected date and hours.")
	ErrDayUseAmount  = errors.New("Enter a price between 0.00 and 9999999999.99 with up to two decimals.")
	ErrDayUsePlan    = errors.New("Choose a day-use plan or enter a price on a public nightly plan.")
	ErrDayUseBedType = errors.New("Choose a unit type sold as a whole unit for day use.")
)

type DayUseOffer struct {
	Hours  int             `json:"hours"`
	Amount numeric.Decimal `json:"amount"`
}

func DayUseOffers(ctx context.Context, plan models.RatePlan, unitTypeID int64, day date.Date, start int, ignoreWindow, overrideStopSell bool) ([]DayUseOffer, error) {
	if err := CheckDayUseUnitType(ctx, plan.PropertyID, unitTypeID); err != nil {
		return nil, err
	}
	return dayUseOffers(ctx, plan, unitTypeID, day, start, ignoreWindow, overrideStopSell)
}

func dayUseOffers(ctx context.Context, plan models.RatePlan, unitTypeID int64, day date.Date, start int, ignoreWindow, overrideStopSell bool) ([]DayUseOffer, error) {
	if plan.PricingBasis != models.PricingDayUse || plan.IsArchived() {
		return nil, ErrDayUsePlan
	}
	rate, err := model.Query[models.DailyRate]().WhereEq("property_id", plan.PropertyID).WhereEq("unit_type_id", unitTypeID).
		WhereEq("rate_plan_id", plan.ID).WhereEq("date", day).First(ctx)
	if db.IsNotFound(err) {
		return []DayUseOffer{}, nil
	}
	if err != nil {
		return nil, err
	}
	if rate.StopSell && !overrideStopSell {
		return nil, ErrRestrictionBlocked
	}
	offers, err := db.Select[DayUseOffer](ctx, "select hours, amount from rate_hour_prices where daily_rate_id = ? order by hours", rate.ID)
	if err != nil {
		return nil, err
	}
	eligible := make([]DayUseOffer, 0, len(offers))
	for _, offer := range offers {
		if start+offer.Hours*60 < 1440 && (ignoreWindow || DayUsePlanSells(plan, start, offer.Hours)) {
			eligible = append(eligible, offer)
		}
	}
	return eligible, nil
}

func DayUsePlanSells(plan models.RatePlan, start, hours int) bool {
	return plan.DayUseMinHours != nil && plan.DayUseMaxHours != nil &&
		hours >= *plan.DayUseMinHours && hours <= *plan.DayUseMaxHours &&
		(plan.DayUseFrom == nil || start >= *plan.DayUseFrom) &&
		(plan.DayUseUntil == nil || start+hours*60 <= *plan.DayUseUntil)
}

func QuoteDayUse(ctx context.Context, plan models.RatePlan, unitTypeID int64, day date.Date, start, hours int, entered *numeric.Decimal, ignoreWindow, overrideStopSell bool) (numeric.Decimal, error) {
	return QuoteDayUseWithParty(ctx, plan, unitTypeID, day, start, hours, 1, nil, entered, ignoreWindow, overrideStopSell)
}

func QuoteDayUseWithParty(ctx context.Context, plan models.RatePlan, unitTypeID int64, day date.Date, start, hours, adults int, childAges []int, entered *numeric.Decimal, ignoreWindow, overrideStopSell bool) (numeric.Decimal, error) {
	if err := CheckDayUseUnitType(ctx, plan.PropertyID, unitTypeID); err != nil {
		return numeric.Decimal{}, err
	}
	if entered != nil && !ValidDayUseAmount(*entered) {
		return numeric.Decimal{}, ErrDayUseAmount
	}
	if plan.IsDayPackage() {
		if !overrideStopSell {
			if violations, err := CheckRestrictions(ctx, plan.ID, unitTypeID, day, day.AddDays(1)); err != nil {
				return numeric.Decimal{}, err
			} else if len(violations) != 0 {
				return numeric.Decimal{}, ErrRestrictionBlocked
			}
		}
		breakdown, err := QuoteDayPackage(ctx, plan, day, adults, childAges)
		if err != nil {
			return numeric.Decimal{}, err
		}
		amount := breakdown.Total
		if entered != nil {
			amount = entered.Round(2)
		}
		inclusions, err := RatePlanInclusions(ctx, plan.PropertyID, plan.ID)
		if err != nil {
			return numeric.Decimal{}, err
		}
		if amount.Cmp(InclusionTotal(inclusions, adults+len(childAges), true)) < 0 {
			return numeric.Decimal{}, ErrPackageBelowInclusions
		}
		return amount, nil
	}
	if plan.PricingBasis != models.PricingDayUse {
		if (plan.PricingBasis != models.PricingPerUnit && plan.PricingBasis != models.PricingPerGuest) || plan.CompanyAccess != models.RatePlanEveryone && plan.CompanyAccess != "" {
			return numeric.Decimal{}, ErrDayUsePlan
		}
		if entered == nil {
			return numeric.Decimal{}, ErrDayUseAmount
		}
		return entered.Round(2), nil
	}
	if !ignoreWindow && !DayUsePlanSells(plan, start, hours) {
		return numeric.Decimal{}, ErrDayUseWindow
	}
	offers, err := dayUseOffers(ctx, plan, unitTypeID, day, start, ignoreWindow, overrideStopSell)
	if err != nil {
		return numeric.Decimal{}, err
	}
	for _, offer := range offers {
		if offer.Hours == hours {
			if entered != nil {
				return entered.Round(2), nil
			}
			return offer.Amount, nil
		}
	}
	return numeric.Decimal{}, ErrDayUsePrice
}

func CheckDayUseUnitType(ctx context.Context, propertyID, unitTypeID int64) error {
	sellUnit, err := db.SelectOne[models.SellUnit](ctx, "select sell_unit from unit_types where property_id = ? and id = ?", propertyID, unitTypeID)
	if err != nil {
		return err
	}
	if sellUnit == models.SellUnitBed {
		return ErrDayUseBedType
	}
	return nil
}

func ValidDayUseAmount(amount numeric.Decimal) bool {
	return amount.Sign() >= 0 && amount.Cmp(numeric.FromInt(10_000_000_000)) < 0 && amount.Equal(amount.Round(2))
}
