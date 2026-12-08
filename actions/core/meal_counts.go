package core

import (
	"cmp"
	"context"
	"slices"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/models"
)

type MealCount struct {
	Date           date.Date `json:"date"`
	MealPeriodID   int64     `json:"meal_period_id"`
	MealPeriodName string    `json:"meal_period_name"`
	Adults         int       `json:"adults"`
	Children       int       `json:"children"`
	Guests         int       `json:"guests"`
}

type StayMealInput struct {
	Status        models.StayStatus
	IsDayUse      bool
	TestBooking   bool
	ArrivalDate   date.Date
	DepartureDate date.Date
	Adults        int
	Children      int
	ArrivalTime   *string
	DepartureTime *string
	Inclusions    []models.MealInclusion
}

type mealCountKey struct {
	date     date.Date
	periodID int64
}

type mealCountTotals struct {
	date     date.Date
	periodID int64
	adults   int
	children int
}

func AggregateMealCounts(
	stays []StayMealInput,
	periods []models.MealPeriod,
	from, to date.Date,
	trimByTimes bool,
) []MealCount {
	periodByID := indexMealPeriods(periods)
	totals := make(map[mealCountKey]*mealCountTotals)
	for _, stay := range stays {
		accumulateStayMeals(stay, periodByID, from, to, trimByTimes, totals)
	}
	return buildSortedMealCounts(totals, periodByID)
}

func MealCountsForDate(
	ctx context.Context,
	property *models.Property,
	day date.Date,
	inclusionsByPlan map[int64][]models.MealInclusion,
	trimByTimes bool,
) ([]MealCount, error) {
	return MealCountsBetween(ctx, property, day, day, inclusionsByPlan, trimByTimes)
}

func MealCountsBetween(
	ctx context.Context,
	property *models.Property,
	from, to date.Date,
	inclusionsByPlan map[int64][]models.MealInclusion,
	trimByTimes bool,
) ([]MealCount, error) {
	planIDs := activeInclusionPlanIDs(inclusionsByPlan)
	if len(planIDs) == 0 {
		return []MealCount{}, nil
	}
	stays, err := db.Select[models.Stay](ctx, `
		select * from stays
		where property_id = ?
			and not test_booking
			and status in ('confirmed', 'checked_in', 'checked_out')
			and arrival_date <= ?
			and departure_date >= ?
			and rate_plan_id = any(?)
	`, property.ID, to, from, planIDs)
	if err != nil {
		return nil, err
	}
	periods, err := MealPeriods(ctx, property.ID)
	if err != nil {
		return nil, err
	}
	return AggregateMealCounts(stayMealInputs(stays, inclusionsByPlan), periods, from, to, trimByTimes), nil
}

func accumulateStayMeals(
	stay StayMealInput,
	periodByID map[int64]models.MealPeriod,
	from, to date.Date,
	trimByTimes bool,
	totals map[mealCountKey]*mealCountTotals,
) {
	if !stayCountsForMeals(stay, from, to) {
		return
	}
	var arrTime, depTime *string
	if trimByTimes {
		arrTime, depTime = stay.ArrivalTime, stay.DepartureTime
	}
	entitlements := ResolveMealEntitlements(
		stay.ArrivalDate, stay.DepartureDate, stay.Adults+stay.Children, stay.Inclusions, arrTime, depTime,
	)
	for _, ent := range entitlements {
		if ent.Date.Before(from) || ent.Date.After(to) {
			continue
		}
		if _, ok := periodByID[ent.MealPeriodID]; !ok {
			continue
		}
		key := mealCountKey{date: ent.Date, periodID: ent.MealPeriodID}
		row := totals[key]
		if row == nil {
			row = &mealCountTotals{date: ent.Date, periodID: ent.MealPeriodID}
			totals[key] = row
		}
		row.adults += stay.Adults
		row.children += stay.Children
	}
}

func buildSortedMealCounts(totals map[mealCountKey]*mealCountTotals, periodByID map[int64]models.MealPeriod) []MealCount {
	out := make([]MealCount, 0, len(totals))
	for _, row := range totals {
		period := periodByID[row.periodID]
		out = append(out, MealCount{
			Date:           row.date,
			MealPeriodID:   row.periodID,
			MealPeriodName: period.Name,
			Adults:         row.adults,
			Children:       row.children,
			Guests:         row.adults + row.children,
		})
	}
	slices.SortFunc(out, func(a, b MealCount) int {
		if c := compareDates(a.Date, b.Date); c != 0 {
			return c
		}
		if c := strings.Compare(timeHHMM(periodByID[a.MealPeriodID].StartsAt), timeHHMM(periodByID[b.MealPeriodID].StartsAt)); c != 0 {
			return c
		}
		return cmp.Compare(a.MealPeriodID, b.MealPeriodID)
	})
	return out
}

func activeInclusionPlanIDs(inclusionsByPlan map[int64][]models.MealInclusion) []int64 {
	ids := make([]int64, 0, len(inclusionsByPlan))
	for planID, incs := range inclusionsByPlan {
		if len(incs) > 0 {
			ids = append(ids, planID)
		}
	}
	return ids
}

func stayMealInputs(stays []models.Stay, inclusionsByPlan map[int64][]models.MealInclusion) []StayMealInput {
	inputs := make([]StayMealInput, len(stays))
	for i, s := range stays {
		inputs[i] = StayMealInput{
			Status:        s.Status,
			IsDayUse:      s.IsDayUse(),
			TestBooking:   s.TestBooking,
			ArrivalDate:   s.ArrivalDate,
			DepartureDate: s.DepartureDate,
			Adults:        s.Adults,
			Children:      s.Children,
			Inclusions:    inclusionsByPlan[s.RatePlanID],
		}
	}
	return inputs
}

func stayCountsForMeals(stay StayMealInput, from, to date.Date) bool {
	if stay.TestBooking || stay.IsDayUse || len(stay.Inclusions) == 0 {
		return false
	}
	if !stay.Status.HoldsInventory() {
		return false
	}
	return !stay.ArrivalDate.After(to) && !stay.DepartureDate.Before(from)
}
