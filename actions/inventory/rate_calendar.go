package inventory

import (
	"context"
	"errors"
	"math"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/models"
)

var ErrCalendarRangeTooLong = errors.New("rate calendar range cannot exceed 62 days")

type RateCalendarCell struct {
	Date              date.Date        `json:"date"`
	Amount            *numeric.Decimal `json:"amount"`
	MinStay           *int             `json:"min_stay"`
	MaxStay           *int             `json:"max_stay"`
	ClosedToArrival   bool             `json:"closed_to_arrival"`
	ClosedToDeparture bool             `json:"closed_to_departure"`
	StopSell          bool             `json:"stop_sell"`
}

type RateCalendarPlanRow struct {
	Derived  bool               `json:"derived"`
	PlanID   int64              `json:"plan_id"`
	PlanName string             `json:"plan_name"`
	Cells    []RateCalendarCell `json:"cells"`
}

type RateCalendarGroup struct {
	UnitTypeID   int64                 `json:"unit_type_id"`
	UnitTypeName string                `json:"unit_type_name"`
	Availability []NightAvailability   `json:"availability"`
	Plans        []RateCalendarPlanRow `json:"plans"`
}

type OccupancyDay struct {
	Date    date.Date `json:"date"`
	Sold    int       `json:"sold"`
	Open    int       `json:"open"`
	Units   int       `json:"units"`
	Percent int       `json:"percent"`
}

type RateCalendarData struct {
	From      date.Date           `json:"from"`
	To        date.Date           `json:"to"`
	Dates     []date.Date         `json:"dates"`
	Groups    []RateCalendarGroup `json:"groups"`
	Occupancy []OccupancyDay      `json:"occupancy"`
}

func BuildRateCalendar(ctx context.Context, prop *models.Property, from, to date.Date) (RateCalendarData, error) {
	if to.Before(from) {
		return RateCalendarData{}, ErrRateRangeInvalid
	}
	if from.DaysUntil(to)+1 > 62 {
		return RateCalendarData{}, ErrCalendarRangeTooLong
	}

	unitTypes, err := model.Query[models.UnitType]().WhereEq("property_id", prop.ID).WhereNull("archived_at").OrderBy("position").Get(ctx)
	if err != nil {
		return RateCalendarData{}, err
	}
	plans, err := model.Query[models.RatePlan]().WhereEq("property_id", prop.ID).WhereEq("active", true).WhereNull("archived_at").OrderBy("position").OrderBy("id").Get(ctx)
	if err != nil {
		return RateCalendarData{}, err
	}

	typeIDs := make([]int64, len(unitTypes))
	for i, ut := range unitTypes {
		typeIDs[i] = ut.ID
	}
	availMap, err := UnitTypeAvailability(ctx, prop.ID, typeIDs, from, to.AddDays(1))
	if err != nil {
		return RateCalendarData{}, err
	}

	rates, err := db.Select[models.DailyRate](ctx, `
		select * from daily_rates where property_id = ? and date >= ? and date <= ?
	`, prop.ID, from, to)
	if err != nil {
		return RateCalendarData{}, err
	}

	rateMap := make(map[calendarRateKey]models.DailyRate, len(rates))
	for _, r := range rates {
		rateMap[calendarRateKey{utID: r.UnitTypeID, planID: r.RatePlanID, day: r.Date}] = r
	}

	var dates []date.Date
	for d := from; !d.After(to); d = d.AddDays(1) {
		dates = append(dates, d)
	}

	groups, err := buildCalendarGroups(ctx, unitTypes, plans, dates, availMap, rateMap)
	if err != nil {
		return RateCalendarData{}, err
	}
	return RateCalendarData{
		From:      from,
		To:        to,
		Dates:     dates,
		Groups:    groups,
		Occupancy: buildOccupancyFooter(dates, groups),
	}, nil
}

type calendarRateKey struct {
	utID, planID int64
	day          date.Date
}

func buildCalendarGroups(
	ctx context.Context,
	unitTypes []models.UnitType,
	plans []models.RatePlan,
	dates []date.Date,
	availMap map[int64][]NightAvailability,
	rateMap map[calendarRateKey]models.DailyRate,
) ([]RateCalendarGroup, error) {
	groups := make([]RateCalendarGroup, 0, len(unitTypes))
	for _, ut := range unitTypes {
		var planRows []RateCalendarPlanRow
		for _, p := range plans {
			if p.IsDayPackage() {
				continue
			}
			linked, err := IsPlanLinkedToUnitType(ctx, p.ID, ut.ID)
			if err != nil {
				return nil, err
			}
			if !linked {
				continue
			}
			cells, err := buildCalendarPlanCells(ctx, p, ut, dates, rateMap)
			if err != nil {
				return nil, err
			}
			planRows = append(planRows, RateCalendarPlanRow{PlanID: p.ID, PlanName: p.Name, Derived: p.ParentRatePlanID != nil, Cells: cells})
		}
		groups = append(groups, RateCalendarGroup{
			UnitTypeID:   ut.ID,
			UnitTypeName: ut.Name,
			Availability: availMap[ut.ID],
			Plans:        planRows,
		})
	}
	return groups, nil
}

func buildCalendarPlanCells(ctx context.Context, plan models.RatePlan, unitType models.UnitType, dates []date.Date, rateMap map[calendarRateKey]models.DailyRate) ([]RateCalendarCell, error) {
	if plan.IsPackage() {
		cells := make([]RateCalendarCell, 0, len(dates))
		for _, d := range dates {
			r := rateMap[calendarRateKey{utID: unitType.ID, planID: plan.ID, day: d}]
			amount, err := PackageCalendarAmount(ctx, plan, unitType.ID, d)
			if err != nil && !errors.Is(err, ErrRatePlanArchived) && !errors.Is(err, ErrRateUnitTypeNotLinked) {
				return nil, err
			}
			cells = append(cells, RateCalendarCell{Date: d, Amount: amount, MinStay: r.MinStay, MaxStay: r.MaxStay,
				ClosedToArrival: r.ClosedToArrival, ClosedToDeparture: r.ClosedToDeparture, StopSell: r.StopSell})
		}
		return cells, nil
	}
	var inherited map[date.Date]map[int]numeric.Decimal
	adults := calendarPriceOccupancy(plan, unitType)
	if plan.ParentRatePlanID != nil {
		var err error
		inherited, err = QuoteDailyRateAmounts(ctx, plan, unitType, dates[0], dates[len(dates)-1], []int{adults})
		if err != nil && !errors.Is(err, ErrRatePlanArchived) && !errors.Is(err, ErrRateUnitTypeNotLinked) {
			return nil, err
		}
	}
	cells := make([]RateCalendarCell, 0, len(dates))
	for _, d := range dates {
		r := rateMap[calendarRateKey{utID: unitType.ID, planID: plan.ID, day: d}]
		amount := r.Amount
		if plan.ParentRatePlanID != nil {
			amount = nil
			if price, ok := inherited[d][adults]; ok {
				amount = &price
			}
		}
		cells = append(cells, RateCalendarCell{Date: d, Amount: amount, MinStay: r.MinStay, MaxStay: r.MaxStay,
			ClosedToArrival: r.ClosedToArrival, ClosedToDeparture: r.ClosedToDeparture, StopSell: r.StopSell})
	}
	return cells, nil
}

func buildOccupancyFooter(dates []date.Date, groups []RateCalendarGroup) []OccupancyDay {
	footer := make([]OccupancyDay, len(dates))
	for i, d := range dates {
		var sold, open, units int
		for _, g := range groups {
			if i < len(g.Availability) {
				a := g.Availability[i]
				sold += a.Booked
				open += a.Available
				units += max(0, a.Total-a.Blocked)
			}
		}
		pct := 0
		if units > 0 {
			pct = int(math.Round(float64(sold) * 100 / float64(units)))
		}
		footer[i] = OccupancyDay{Date: d, Sold: sold, Open: open, Units: units, Percent: pct}
	}
	return footer
}
