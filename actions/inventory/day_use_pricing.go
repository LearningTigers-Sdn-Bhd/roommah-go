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
	ErrDayUseTimes  = errors.New("Choose a start on the hour or half hour and whole hours ending before midnight.")
	ErrDayUseWindow = errors.New("This block is outside the hours sold by the day-use plan.")
	ErrDayUsePrice  = errors.New("This plan has no price for the selected date and hours.")
	ErrDayUseAmount = errors.New("Enter a price between 0.00 and 9999999999.99 with up to two decimals.")
	ErrDayUsePlan   = errors.New("Choose a day-use plan or enter a price on a public nightly plan.")
)

type DayUseOffer struct {
	Hours  int             `json:"hours"`
	Amount numeric.Decimal `json:"amount"`
}

func DayUseOffers(ctx context.Context, plan models.RatePlan, unitTypeID int64, day date.Date, start int, ignoreWindow, overrideStopSell bool) ([]DayUseOffer, error) {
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
	if entered != nil && !ValidDayUseAmount(*entered) {
		return numeric.Decimal{}, ErrDayUseAmount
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
	offers, err := DayUseOffers(ctx, plan, unitTypeID, day, start, ignoreWindow, overrideStopSell)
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

func ValidDayUseAmount(amount numeric.Decimal) bool {
	return amount.Sign() >= 0 && amount.Cmp(numeric.FromInt(10_000_000_000)) < 0 && amount.Equal(amount.Round(2))
}
