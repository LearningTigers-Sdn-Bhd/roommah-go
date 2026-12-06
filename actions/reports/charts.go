package reports

import (
	"cmp"
	"slices"
	"strconv"

	"go.laravel.com/date"
	"go.laravel.com/numeric"
)

type Chart struct {
	Title  string       `json:"title"`
	Unit   string       `json:"unit"`
	Points []ChartPoint `json:"points"`
}

type ChartPoint struct {
	Label string          `json:"label"`
	Value numeric.Decimal `json:"value"`
	Basis string          `json:"basis,omitempty"`
}

func reportCharts(key, currency string, f Filters, sections []Section) []Chart {
	if len(sections) == 0 {
		return nil
	}
	switch key {
	case "occupancy", "history-forecast":
		return roomCharts(currency, f, sections[0].Rows)
	case "revenue":
		return revenueCharts(currency, f, sections[0].Rows)
	}
	return nil
}

func roomCharts(currency string, f Filters, rows [][]string) []Chart {
	var keys []string
	periods := make(map[string]RoomDay)
	for _, row := range rows {
		key := row[0]
		if f.From.DaysUntil(f.To)+1 > 62 {
			key = key[:7]
		}
		point, exists := periods[key]
		if !exists {
			keys = append(keys, key)
			point.Basis = row[1]
		} else if point.Basis != row[1] {
			point.Basis = "Today"
		}
		available, _ := strconv.Atoi(row[2])
		occupied, _ := strconv.Atoi(row[3])
		free, _ := strconv.Atoi(row[4])
		room, _ := numeric.Parse(row[8])
		point.Add(RoomDay{Available: available, Occupied: occupied, Complimentary: free, Room: room})
		periods[key] = point
	}
	charts := []Chart{{Title: "Occupancy", Unit: "%"}, {Title: "ADR", Unit: currency}, {Title: "RevPAR", Unit: currency}, {Title: "Room revenue", Unit: currency}}
	for _, key := range keys {
		r := periods[key]
		values := []numeric.Decimal{r.Occupancy(), r.ADR(), r.RevPAR(), r.Room}
		for i, value := range values {
			charts[i].Points = append(charts[i].Points, ChartPoint{Label: key, Basis: r.Basis, Value: value})
		}
	}
	return charts
}

func revenueCharts(currency string, f Filters, rows [][]string) []Chart {
	codes := map[string]numeric.Decimal{}
	periods := map[string]numeric.Decimal{}
	for _, row := range rows {
		amount, _ := numeric.Parse(row[4])
		key := periodKey(row[0], f.Group)
		periods[key] = periods[key].Add(amount)
		codes[row[1]] = codes[row[1]].Add(amount)
	}
	rank := Chart{Title: "Revenue by code", Unit: currency}
	for key, amount := range codes {
		rank.Points = append(rank.Points, ChartPoint{Label: key, Value: amount})
	}
	slices.SortFunc(rank.Points, func(a, b ChartPoint) int {
		if order := b.Value.Cmp(a.Value); order != 0 {
			return order
		}
		return cmp.Compare(a.Label, b.Label)
	})
	if len(rank.Points) > 9 {
		other := ChartPoint{Label: "Other codes"}
		for _, point := range rank.Points[8:] {
			other.Value = other.Value.Add(point.Value)
		}
		rank.Points = append(rank.Points[:8], other)
	}
	trend := Chart{Title: "Revenue by period", Unit: currency}
	for d := f.From; !f.To.Before(d); d = nextChartDate(d, f.Group) {
		key := periodKey(d.String(), f.Group)
		trend.Points = append(trend.Points, ChartPoint{Label: key, Value: periods[key]})
	}
	return []Chart{rank, trend}
}

func periodKey(key, group string) string {
	if group == "month" {
		return key[:7]
	}
	return key
}

func nextChartDate(d date.Date, group string) date.Date {
	if group == "month" {
		return date.Date{Year: d.Year, Month: d.Month, Day: 1}.AddMonths(1)
	}
	return d.AddDays(1)
}
