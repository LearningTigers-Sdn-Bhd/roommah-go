package owners

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/numeric"

	"app/actions/core"
	"app/models"
)

type freeStayWindow struct {
	StayID   int64
	UnitID   int64
	PeriodID int64
	Kind     models.FreeStayKind
	OwnerID  *int64
	First    date.Date
	Last     date.Date
	Nights   int
	Share    numeric.Decimal
}

type freeExpense struct {
	StayID   int64
	UnitID   int64
	Name     string
	Category models.PropertyCostCategory
	Amount   numeric.Decimal
	ChargeOn date.Date
}

func freeStayLines(ctx context.Context, propertyID, ownerID int64, first, last date.Date, forecast bool, shares map[int64][]models.UnitOwnershipShare, units map[int64]unitMetaInfo) ([]StatementLineFigures, error) {
	windows, err := loadFreeStayWindows(ctx, propertyID, ownerID, first, last, forecast)
	if err != nil || len(windows) == 0 {
		return nil, err
	}
	expenses, err := freeStayExpenses(ctx, propertyID, first, last)
	if err != nil {
		return nil, err
	}
	lines := make([]StatementLineFigures, 0, len(windows))
	byStay := map[[2]int64]int{}
	for _, w := range windows {
		key := [2]int64{w.StayID, w.UnitID}
		i, exists := byStay[key]
		if !exists {
			i = len(lines)
			byStay[key] = i
			lines = append(lines, StatementLineFigures{
				PeriodID: w.PeriodID, UnitID: w.UnitID, UnitName: units[w.UnitID].Name, UnitTypeName: units[w.UnitID].UnitTypeName,
				OwnedFrom: w.First.String(), OwnedTo: w.Last.String(), OwnershipSharePct: w.Share, FreeStayKind: w.Kind,
				Costs: []StatementCostSnapshotItem{},
			})
		}
		line := &lines[i]
		line.Nights += w.Nights
		line.OwnedTo = w.Last.String()
		for _, cost := range expenses[w.StayID] {
			if cost.UnitID != w.UnitID || cost.ChargeOn.Before(w.First) || w.Last.Before(cost.ChargeOn) {
				continue
			}
			cents := freeExpenseShare(cost, w, ownerID, shares[w.PeriodID])
			if cents == 0 {
				continue
			}
			part := core.CentsToDecimal(cents)
			line.Costs = append(line.Costs, StatementCostSnapshotItem{Name: cost.Name, Category: string(cost.Category), Amount: part.String()})
			line.CostsTotal = line.CostsTotal.Add(part)
			line.Net = line.CostsTotal.Neg()
			line.OwnerAmount = line.Net
		}
	}
	return lines, nil
}

func freeExpenseShare(cost freeExpense, w freeStayWindow, ownerID int64, shares []models.UnitOwnershipShare) int64 {
	cents := core.DecimalToCents(cost.Amount)
	if w.Kind == models.StayOwnerUse {
		if w.OwnerID != nil && *w.OwnerID == ownerID {
			return cents
		}
		return 0
	}
	weights := make([]core.WeightBucket, 0, len(shares))
	for _, share := range shares {
		weights = append(weights, core.WeightBucket{ID: share.UnitOwnerID, Weight: core.PercentToBasisPoints(share.SharePercent)})
	}
	return core.AllocateCentsLargestRemainder(cents, weights)[ownerID]
}

func loadFreeStayWindows(ctx context.Context, propertyID, ownerID int64, first, last date.Date, forecast bool) ([]freeStayWindow, error) {
	return db.Select[freeStayWindow](ctx, `
		select s.id as stay_id,n.unit_id,p.id as period_id,s.free_stay_kind as kind,
			s.owner_use_owner_id as owner_id,min(n.date) as first,max(n.date) as last,count(*) as nights,sh.share_percent as share
		from stays s join stay_nights n on n.stay_id=s.id
		join unit_ownership_periods p on p.property_id=s.property_id and p.unit_id=n.unit_id
			and p.starts_on<=n.date and (p.ends_on is null or p.ends_on>=n.date)
		join unit_ownership_shares sh on sh.property_id=p.property_id and sh.period_id=p.id and sh.unit_owner_id=?
		where s.property_id=? and s.free_stay_kind<>'standard' and not s.test_booking
			and (s.status in ('checked_in','checked_out') or (? and s.status='confirmed'))
			and n.date between ? and ?
		group by s.id,n.unit_id,p.id,sh.share_percent order by n.unit_id,min(n.date),s.id,p.id
	`, ownerID, propertyID, forecast, first, last)
}

func freeStayExpenses(ctx context.Context, propertyID int64, first, last date.Date) (map[int64][]freeExpense, error) {
	rows, err := db.Select[freeExpense](ctx, `
		select c.stay_id,u.unit_id,c.name,c.category,c.amount,
			least(greatest(c.starts_on,s.arrival_date),s.departure_date-1) as charge_on
		from property_costs c join stays s on s.id=c.stay_id and s.property_id=c.property_id
		join property_cost_units u on u.property_cost_id=c.id and u.property_id=c.property_id and u.unit_id=s.unit_id
		where c.property_id=? and c.archived_at is null and s.free_stay_kind<>'standard'
			and s.arrival_date<=? and s.departure_date>?
			and least(greatest(c.starts_on,s.arrival_date),s.departure_date-1) between ? and ?
		order by c.id
	`, propertyID, last, first, first, last)
	if err != nil {
		return nil, err
	}
	out := map[int64][]freeExpense{}
	for _, row := range rows {
		out[row.StayID] = append(out[row.StayID], row)
	}
	return out, nil
}
