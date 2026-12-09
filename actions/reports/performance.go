package reports

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/numeric"

	"app/models"
)

type PerformanceFigures struct {
	Occupancy *numeric.Decimal `json:"occupancy"`
	ADR       *numeric.Decimal `json:"adr"`
	RevPAR    *numeric.Decimal `json:"revpar"`
}

type PerformancePoint struct {
	Label         string             `json:"label"`
	PreviousLabel string             `json:"previousLabel"`
	Current       PerformanceFigures `json:"current"`
	Previous      PerformanceFigures `json:"previous"`
}

type PerformanceSummary struct {
	Period   PerformancePeriod   `json:"period"`
	Figures  PerformanceFigures  `json:"figures"`
	Previous PerformanceFigures  `json:"previous"`
	Change   PerformanceFigures  `json:"change"`
	Trend    []PerformancePoint  `json:"trend"`
	HasStays bool                `json:"hasStays"`
	Channels PerformanceChannels `json:"channels"`
	LeadTime PerformanceLeadTime `json:"leadTime"`
}

func BuildPerformance(ctx context.Context, prop *models.Property, preset PerformancePreset, month string) (PerformanceSummary, error) {
	period, err := performancePeriod(ctx, prop, preset, month)
	if err != nil {
		return PerformanceSummary{}, err
	}
	current, err := RoomDays(ctx, prop, Filters{From: period.From, To: period.To}, false)
	if err != nil {
		return PerformanceSummary{}, err
	}
	previous, err := RoomDays(ctx, prop, Filters{From: period.PreviousFrom, To: period.PreviousTo}, false)
	if err != nil {
		return PerformanceSummary{}, err
	}
	channels, err := performanceChannels(ctx, prop, period)
	if err != nil {
		return PerformanceSummary{}, err
	}
	leads, err := performanceLeadTimes(ctx, prop, period)
	if err != nil {
		return PerformanceSummary{}, err
	}
	hasStays := channels.Nights > 0 || leads.HasArrivals
	currentTotal, previousTotal := sumPerformanceDays(current), sumPerformanceDays(previous)
	summary := PerformanceSummary{
		Period: period, HasStays: hasStays, Channels: channels, LeadTime: leads,
		Previous: reportPerformanceFigures(previousTotal),
		Trend:    performanceTrend(period, current, previous),
	}
	if hasStays {
		summary.Figures = reportPerformanceFigures(currentTotal)
		summary.Change = performanceChange(currentTotal, previousTotal)
	}
	return summary, nil
}

func sumPerformanceDays(days []RoomDay) RoomDay {
	var total RoomDay
	for _, day := range days {
		total.Add(day)
	}
	return total
}

func reportPerformanceFigures(d RoomDay) PerformanceFigures {
	if d.Available == 0 {
		return PerformanceFigures{}
	}
	return PerformanceFigures{new(d.Occupancy()), new(d.ADR()), new(d.RevPAR())}
}

func performanceChange(current, previous RoomDay) PerformanceFigures {
	if current.Available == 0 || previous.Available == 0 {
		return PerformanceFigures{}
	}
	ratio := func(amount numeric.Decimal, divisor int) numeric.Decimal {
		if divisor <= 0 {
			return numeric.FromInt(0)
		}
		return amount.Div(numeric.FromInt(int64(divisor)), 12)
	}
	occupancy := func(d RoomDay) numeric.Decimal {
		return ratio(numeric.FromInt(int64(d.Occupied)*100), d.Available)
	}
	adr := func(d RoomDay) numeric.Decimal { return ratio(d.Room, d.Occupied-d.Complimentary) }
	revpar := func(d RoomDay) numeric.Decimal { return ratio(d.Room, d.Available-d.Complimentary) }
	return PerformanceFigures{
		Occupancy: new(occupancy(current).Sub(occupancy(previous)).Round(2)),
		ADR:       performancePercentChange(adr(current), adr(previous)),
		RevPAR:    performancePercentChange(revpar(current), revpar(previous)),
	}
}

func performancePercentChange(current, previous numeric.Decimal) *numeric.Decimal {
	if previous.IsZero() {
		return nil
	}
	return new(current.Sub(previous).Mul(numeric.FromInt(100)).Div(previous, 2))
}

func performanceTrend(period PerformancePeriod, current, previous []RoomDay) []PerformancePoint {
	monthly := period.Preset == PerformanceYear
	currentDays := groupPerformanceDays(current, monthly)
	previousDays := groupPerformanceDays(previous, monthly)
	start, before := period.From, period.PreviousFrom
	var trend []PerformancePoint
	for d := start; !period.To.Before(d); {
		point := PerformancePoint{Label: performanceDateLabel(d, monthly), Current: reportPerformanceFigures(currentDays[d])}
		if !period.PreviousTo.Before(before) {
			point.PreviousLabel = performanceDateLabel(before, monthly)
			point.Previous = reportPerformanceFigures(previousDays[before])
		}
		trend = append(trend, point)
		if monthly {
			d, before = d.AddMonths(1), before.AddMonths(1)
		} else {
			d, before = d.AddDays(1), before.AddDays(1)
		}
	}
	return trend
}

func groupPerformanceDays(days []RoomDay, monthly bool) map[date.Date]RoomDay {
	buckets := make(map[date.Date]RoomDay, len(days))
	for _, day := range days {
		key := day.Day
		if monthly {
			key = startOfPerformanceMonth(key)
		}
		total := buckets[key]
		total.Add(day)
		buckets[key] = total
	}
	return buckets
}

func performanceDateLabel(d date.Date, monthly bool) string {
	if monthly {
		return d.Format("Jan 2006")
	}
	return d.Format("2 Jan")
}
