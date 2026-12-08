package channels

import (
	"context"
	"errors"
	"sort"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/numeric"

	"app/actions/inventory"
	"app/integrations/channex"
	"app/models"
)

type dateSpan struct{ from, to date.Date }

type pairKey struct{ unitTypeID, ratePlanID int64 }

func mergeRangesByUnitType(rows []models.ChannelARIChange) map[int64][]dateSpan {
	raw := map[int64][]dateSpan{}
	for _, r := range rows {
		raw[r.UnitTypeID] = append(raw[r.UnitTypeID], dateSpan{from: r.DateFrom, to: r.DateTo})
	}
	out := make(map[int64][]dateSpan, len(raw))
	for id, spans := range raw {
		out[id] = coalesceDateSpans(spans)
	}
	return out
}

func mergeRangesByPair(rows []models.ChannelARIChange) map[pairKey][]dateSpan {
	raw := map[pairKey][]dateSpan{}
	for _, r := range rows {
		if r.RatePlanID == nil {
			continue
		}
		k := pairKey{unitTypeID: r.UnitTypeID, ratePlanID: *r.RatePlanID}
		raw[k] = append(raw[k], dateSpan{from: r.DateFrom, to: r.DateTo})
	}
	out := make(map[pairKey][]dateSpan, len(raw))
	for k, spans := range raw {
		out[k] = coalesceDateSpans(spans)
	}
	return out
}

func coalesceDateSpans(spans []dateSpan) []dateSpan {
	if len(spans) <= 1 {
		return spans
	}
	sort.Slice(spans, func(i, j int) bool {
		if spans[i].from == spans[j].from {
			return spans[i].to.Before(spans[j].to)
		}
		return spans[i].from.Before(spans[j].from)
	})
	merged := []dateSpan{spans[0]}
	for _, s := range spans[1:] {
		last := &merged[len(merged)-1]
		if !s.from.After(last.to.AddDays(1)) {
			if s.to.After(last.to) {
				last.to = s.to
			}
			continue
		}
		merged = append(merged, s)
	}
	return merged
}

func compressAvailabilitySpans(extPropID, extRT string, nights []inventory.NightAvailability) []channex.AvailabilityValue {
	var out []channex.AvailabilityValue
	for _, n := range nights {
		day := n.Date.String()
		if len(out) > 0 {
			last := &out[len(out)-1]
			prevDate, _ := date.Parse(last.DateTo)
			if last.Availability == n.Available && prevDate.AddDays(1) == n.Date {
				last.DateTo = day
				continue
			}
		}
		out = append(out, channex.AvailabilityValue{
			PropertyID: extPropID, RoomTypeID: extRT, DateFrom: day, DateTo: day, Availability: n.Available,
		})
	}
	return out
}

func buildRestrictionDays(
	ctx context.Context,
	propID int64,
	extPropID string,
	rpm models.ChannelRatePlanMapping,
	plan models.RatePlan,
	ut models.UnitType,
	from, to date.Date,
) ([]channex.RestrictionValue, error) {
	dailyRows, err := db.Select[models.DailyRate](ctx, `
		select * from daily_rates
		where property_id = ? and unit_type_id = ? and rate_plan_id = ? and date >= ? and date <= ?
	`, propID, ut.ID, plan.ID, from, to)
	if err != nil {
		return nil, err
	}
	byDate := make(map[date.Date]models.DailyRate, len(dailyRows))
	for _, r := range dailyRows {
		byDate[r.Date] = r
	}
	if plan.ParentRatePlanID != nil {
		return buildDerivedRestrictionDays(ctx, extPropID, rpm, plan, ut, from, to, byDate)
	}

	var days []channex.RestrictionValue
	for d := from; !d.After(to); d = d.AddDays(1) {
		dr, hasDaily := byDate[d]
		days = append(days, buildSingleRestrictionDay(extPropID, rpm, plan, ut, d, dr, hasDaily))
	}
	return days, nil
}

func buildDerivedRestrictionDays(ctx context.Context, extPropID string, rpm models.ChannelRatePlanMapping, plan models.RatePlan, ut models.UnitType, from, to date.Date, byDate map[date.Date]models.DailyRate) ([]channex.RestrictionValue, error) {
	occupancies := []int{max(1, ut.BaseOccupancy)}
	if ut.IsBedType() || plan.PricingBasis == models.PricingPerBed {
		occupancies = []int{1}
	} else if rpm.SellMode == models.SellModePerPerson {
		occupancies = make([]int, max(1, ut.MaxAdults))
		for i := range occupancies {
			occupancies[i] = i + 1
		}
	}
	prices, err := inventory.QuoteDailyRateAmounts(ctx, plan, ut, from, to, occupancies)
	if err != nil && !errors.Is(err, inventory.ErrRatePlanArchived) && !errors.Is(err, inventory.ErrRateUnitTypeNotLinked) {
		return nil, err
	}
	days := make([]channex.RestrictionValue, 0, from.DaysUntil(to)+1)
	for day := from; !day.After(to); day = day.AddDays(1) {
		daily, ok := byDate[day]
		daily.Amount = nil
		plan.NightlyRate = prices[day][occupancies[0]]
		value := buildSingleRestrictionDay(extPropID, rpm, plan, ut, day, daily, ok)
		if len(value.Rates) != 0 {
			for i, occupancy := range occupancies {
				amount := prices[day][occupancy]
				if amount.Sign() <= 0 {
					value.StopSell, value.Rates = true, nil
					break
				}
				value.Rates[i].Rate = amount.String()
			}
		}
		days = append(days, value)
	}
	return days, nil
}

func buildSingleRestrictionDay(
	extPropID string,
	rpm models.ChannelRatePlanMapping,
	plan models.RatePlan,
	ut models.UnitType,
	d date.Date,
	dr models.DailyRate,
	hasDaily bool,
) channex.RestrictionValue {
	baseAmt := plan.NightlyRate.Round(2)
	if hasDaily && dr.Amount != nil {
		baseAmt = dr.Amount.Round(2)
	}
	val := channex.RestrictionValue{
		PropertyID: extPropID, RatePlanID: rpm.ExternalRatePlanID,
		DateFrom: d.String(), DateTo: d.String(),
		MinStayArrival: 1, MaxStay: 0,
	}
	if hasDaily {
		val.StopSell = dr.StopSell
		val.ClosedToArrival = dr.ClosedToArrival
		val.ClosedToDeparture = dr.ClosedToDeparture
		if dr.MinStay != nil && *dr.MinStay > 0 {
			val.MinStayArrival = *dr.MinStay
		}
		if dr.MaxStay != nil && *dr.MaxStay > 0 {
			val.MaxStay = *dr.MaxStay
		}
	}
	// Channex refuses rate 0; mark stop_sell instead of sending a zero price.
	if baseAmt.Sign() <= 0 {
		val.StopSell = true
		return val
	}
	if rpm.SellMode == models.SellModePerPerson {
		val.Rates = buildPerPersonRates(baseAmt, plan, ut)
		return val
	}
	rateStr := baseAmt.String()
	val.Rate = &rateStr
	return val
}

func buildPerPersonRates(baseAmt numeric.Decimal, plan models.RatePlan, ut models.UnitType) []channex.RestrictionRate {
	maxAdults := max(1, ut.MaxAdults)
	baseOcc := max(1, ut.BaseOccupancy)
	rates := make([]channex.RestrictionRate, 0, maxAdults)
	for occ := 1; occ <= maxAdults; occ++ {
		amt := baseAmt
		if plan.PricingBasis == models.PricingPerGuest {
			amt = baseAmt.Mul(numeric.FromInt(int64(occ))).Round(2)
		} else if occ > baseOcc {
			extra := plan.ExtraAdultAmount.Mul(numeric.FromInt(int64(occ - baseOcc))).Round(2)
			amt = baseAmt.Add(extra).Round(2)
		}
		rates = append(rates, channex.RestrictionRate{Occupancy: occ, Rate: amt.String()})
	}
	return rates
}

func compressRestrictionSpans(days []channex.RestrictionValue) []channex.RestrictionValue {
	var out []channex.RestrictionValue
	for _, cur := range days {
		if len(out) > 0 {
			last := &out[len(out)-1]
			prevDate, _ := date.Parse(last.DateTo)
			curDate, _ := date.Parse(cur.DateFrom)
			if prevDate.AddDays(1) == curDate && sameRestrictionValues(*last, cur) {
				last.DateTo = cur.DateTo
				continue
			}
		}
		out = append(out, cur)
	}
	return out
}

func sameRestrictionValues(a, b channex.RestrictionValue) bool {
	if a.StopSell != b.StopSell || a.ClosedToArrival != b.ClosedToArrival ||
		a.ClosedToDeparture != b.ClosedToDeparture || a.MinStayArrival != b.MinStayArrival ||
		a.MaxStay != b.MaxStay || len(a.Rates) != len(b.Rates) {
		return false
	}
	if (a.Rate == nil) != (b.Rate == nil) || (a.Rate != nil && *a.Rate != *b.Rate) {
		return false
	}
	for i := range a.Rates {
		if a.Rates[i] != b.Rates[i] {
			return false
		}
	}
	return true
}
