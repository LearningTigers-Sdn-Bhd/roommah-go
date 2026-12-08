package owners

import (
	"context"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/actions/core"
	"app/models"
)

type CostMonthContext struct {
	PropertyID   int64
	Month        date.Date
	DaysInMonth  int
	Base         models.OwnerRevenueBase
	ForecastMode bool
	Costs        []models.PropertyCost
	Pools        map[int64][]int64
	NightsByUnit map[int64]int64
}

type PeriodDayWindow struct {
	PeriodID int64
	UnitID   int64
	From     date.Date
	To       date.Date
	HeldDays int64
}

type AllocatedCostLine struct {
	CostID   int64
	Name     string
	Category models.PropertyCostCategory
	Cents    int64
}

func PrepareCostMonthContext(ctx context.Context, propertyID int64, month date.Date, base models.OwnerRevenueBase, forecastMode bool) (CostMonthContext, error) {
	firstDay := core.MonthStart(month)
	lastDay := monthEnd(firstDay)
	daysInMonth := firstDay.DaysUntil(lastDay) + 1

	costs, err := queryCostsApplyingToMonth(ctx, propertyID, firstDay, true)
	if err != nil {
		return CostMonthContext{}, err
	}
	mctx := CostMonthContext{
		PropertyID:   propertyID,
		Month:        firstDay,
		DaysInMonth:  daysInMonth,
		Base:         base,
		ForecastMode: forecastMode,
		Costs:        costs,
		Pools:        map[int64][]int64{},
		NightsByUnit: map[int64]int64{},
	}
	if len(costs) == 0 {
		return mctx, nil
	}

	activeUnitIDs, chosenByCost, err := loadCostPoolUnits(ctx, propertyID, firstDay, lastDay)
	if err != nil {
		return CostMonthContext{}, err
	}

	needsNights := false
	for _, c := range costs {
		if c.Scope == models.CostScopeAllUnits {
			mctx.Pools[c.ID] = activeUnitIDs
		} else {
			mctx.Pools[c.ID] = chosenByCost[c.ID]
		}
		if c.Allocation == models.CostAllocByNights {
			needsNights = true
		}
	}

	if needsNights {
		nights, err := loadPoolNightsByUnit(ctx, propertyID, firstDay, lastDay, forecastMode)
		if err != nil {
			return CostMonthContext{}, err
		}
		mctx.NightsByUnit = nights
	}

	return mctx, nil
}

func loadCostPoolUnits(ctx context.Context, propertyID int64, firstDay, lastDay date.Date) ([]int64, map[int64][]int64, error) {
	loc := core.PropertyLocation(ctx, propertyID)
	monthStart := time.Date(firstDay.Year, time.Month(firstDay.Month), firstDay.Day, 0, 0, 0, 0, loc)
	nextDay := lastDay.AddDays(1)
	nextMonthStart := time.Date(nextDay.Year, time.Month(nextDay.Month), nextDay.Day, 0, 0, 0, 0, loc)

	activeUnitIDs, err := db.Select[int64](ctx, `
		select id from units
		where property_id = ?
		  and created_at < ?
		  and (archived_at is null or archived_at >= ?)
		order by id asc
	`, propertyID, nextMonthStart, monthStart)
	if err != nil {
		return nil, nil, err
	}
	activeSet := make(map[int64]bool, len(activeUnitIDs))
	for _, id := range activeUnitIDs {
		activeSet[id] = true
	}

	chosenLinks, err := db.Select[models.PropertyCostUnit](ctx, `
		select property_cost_id, unit_id, property_id from property_cost_units
		where property_id = ? order by unit_id asc
	`, propertyID)
	if err != nil {
		return nil, nil, err
	}
	chosenByCost := map[int64][]int64{}
	for _, l := range chosenLinks {
		if activeSet[l.UnitID] {
			chosenByCost[l.PropertyCostID] = append(chosenByCost[l.PropertyCostID], l.UnitID)
		}
	}
	return activeUnitIDs, chosenByCost, nil
}

// AllocateCostsToPeriods deterministically allocates every applicable property cost across its pool units
// and then across each unit's ownership periods (leaving unowned days with the operator).
func AllocateCostsToPeriods(mctx CostMonthContext, periodsByUnit map[int64][]PeriodDayWindow) map[int64][]AllocatedCostLine {
	allocated := map[int64][]AllocatedCostLine{}

	for _, cost := range mctx.Costs {
		pool := mctx.Pools[cost.ID]
		if len(pool) == 0 {
			continue
		}

		unitBuckets := buildCostUnitWeights(cost.Allocation, pool, mctx.NightsByUnit)
		unitCents := core.AllocateCentsLargestRemainder(core.DecimalToCents(cost.Amount), unitBuckets)

		for _, unitID := range pool {
			uCents := unitCents[unitID]
			windows := periodsByUnit[unitID]
			if len(windows) == 0 {
				continue
			}
			periodCents := allocateUnitCostAcrossPeriods(uCents, int64(mctx.DaysInMonth), windows)
			for _, w := range windows {
				allocated[w.PeriodID] = append(allocated[w.PeriodID], AllocatedCostLine{
					CostID:   cost.ID,
					Name:     cost.Name,
					Category: cost.Category,
					Cents:    periodCents[w.PeriodID],
				})
			}
		}
	}

	return allocated
}

func buildCostUnitWeights(alloc models.CostAllocation, pool []int64, nightsByUnit map[int64]int64) []core.WeightBucket {
	buckets := make([]core.WeightBucket, 0, len(pool))
	var poolNights int64
	if alloc == models.CostAllocByNights {
		for _, uid := range pool {
			poolNights += nightsByUnit[uid]
		}
	}
	for _, uid := range pool {
		w := int64(1)
		if alloc == models.CostAllocByNights && poolNights > 0 {
			w = nightsByUnit[uid]
		}
		buckets = append(buckets, core.WeightBucket{ID: uid, Weight: w})
	}
	return buckets
}

func allocateUnitCostAcrossPeriods(unitCents, daysInMonth int64, windows []PeriodDayWindow) map[int64]int64 {
	var heldTotal int64
	buckets := make([]core.WeightBucket, 0, len(windows)+1)
	for _, w := range windows {
		heldTotal += w.HeldDays
		buckets = append(buckets, core.WeightBucket{ID: w.PeriodID, Weight: w.HeldDays})
	}
	if unowned := daysInMonth - heldTotal; unowned > 0 {
		// Negative bucket ID represents unowned operator days so operator's share never spills onto owners.
		buckets = append(buckets, core.WeightBucket{ID: -1, Weight: unowned})
	}
	return core.AllocateCentsLargestRemainder(unitCents, buckets)
}

func loadPoolNightsByUnit(ctx context.Context, propertyID int64, firstDay, lastDay date.Date, forecastMode bool) (map[int64]int64, error) {
	type row struct {
		UnitID int64 `db:"unit_id"`
		Nights int64 `db:"nights"`
	}
	var rows []row
	var err error

	if forecastMode {
		rows, err = db.Select[row](ctx, `
			select sn.unit_id, count(*)::bigint as nights
			from stay_nights sn
			join stays s on s.id = sn.stay_id
			where s.property_id = ?
			  and s.status in ('confirmed', 'checked_in', 'checked_out')
			  and sn.unit_id is not null
			  and sn.date >= ? and sn.date <= ?
			group by sn.unit_id
		`, propertyID, firstDay, lastDay)
	} else {
		rows, err = db.Select[row](ctx, `
			select sn.unit_id, count(distinct sn.id)::bigint as nights
			from folio_lines fl
			join folios f on f.id = fl.folio_id
			join stay_nights sn on sn.id = fl.source_id
			where f.property_id = ? and f.status <> 'voided'
			  and fl.kind = 'charge' and fl.source_type = 'stay_night'
			  and fl.reversal_of_id is null
			  and not exists (select 1 from folio_lines rev where rev.reversal_of_id = fl.id)
			  and sn.unit_id is not null
			  and sn.date >= ? and sn.date <= ?
			group by sn.unit_id
		`, propertyID, firstDay, lastDay)
	}
	if err != nil {
		return nil, err
	}

	out := make(map[int64]int64, len(rows))
	for _, r := range rows {
		out[r.UnitID] = r.Nights
	}
	return out, nil
}
