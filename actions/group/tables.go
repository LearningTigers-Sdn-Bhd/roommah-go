package group

import (
	"context"
	"slices"
	"strconv"

	"go.laravel.com/date"
	"go.laravel.com/numeric"

	"app/actions/core"
	"app/actions/reports"
)

type forecastTotals struct {
	current  reports.RoomDay
	previous reports.RoomDay
	actual   bool
	future   bool
}

func (t *forecastTotals) add(day reports.RoomDay) {
	t.current.Add(day)
	t.actual = t.actual || day.Basis == "Actual"
	t.future = t.future || day.Basis != "Actual"
}

func (t *forecastTotals) merge(other forecastTotals) {
	t.current.Add(other.current)
	t.previous.Add(other.previous)
	t.actual = t.actual || other.actual
	t.future = t.future || other.future
}

func ForecastTables(ctx context.Context, properties []PropertyAccess, first date.Date, months int) ([]reports.Section, error) {
	shared := groupCurrency(properties)
	combined := make([]forecastTotals, months)
	tables := make([]reports.Section, 0, len(properties)+1)
	for _, p := range properties {
		values, err := propertyForecast(ctx, p, first, months)
		if err != nil {
			return nil, err
		}
		tables = append(tables, forecastTable(p.Name, p.Currency, first, values))
		for i, value := range values {
			combined[i].merge(value)
		}
	}
	if len(properties) > 1 {
		tables = append(tables, forecastTable("All properties", shared, first, combined))
	}
	return tables, nil
}

func propertyForecast(ctx context.Context, access PropertyAccess, first date.Date, months int) ([]forecastTotals, error) {
	rows, err := MonthForecast(ctx, access, first, months)
	if err != nil {
		return nil, err
	}
	p := access.Property()
	oldStart := first.AddMonths(-12)
	oldEnd := oldStart.AddMonths(months).AddDays(-1)
	if !oldEnd.Before(p.BusinessDate) {
		oldEnd = p.BusinessDate.AddDays(-1)
	}
	lastYear, err := reports.RoomDays(ctx, &p, reports.Filters{From: oldStart, To: oldEnd}, false)
	if err != nil {
		return nil, err
	}
	totals := make([]forecastTotals, months)
	for _, day := range rows {
		i := monthOffset(first, day.Day)
		totals[i].add(day)
	}
	for _, day := range lastYear {
		i := monthOffset(oldStart, day.Day)
		totals[i].previous.Add(day)
	}
	return totals, nil
}

func forecastTable(title, currency string, first date.Date, months []forecastTotals) reports.Section {
	section := reports.Section{
		Title: title, Columns: groupColumns("Month", "Basis", "Available", "Occupied", "Occupancy %", "Last year %", "Change (pp)", "ADR", "Guests", "Room revenue", "Total revenue", "Room revenue last year"),
		Rows: make([][]string, 0, len(months)),
	}
	for _, i := range []int{7, 9, 10, 11} {
		currencyHeading(&section.Columns[i], currency)
	}
	for i, t := range months {
		d, last := t.current, t.previous
		basis := "On the books"
		if t.actual && t.future {
			basis = "Actual + on the books"
		} else if t.actual {
			basis = "Actual"
		}
		previous, change, previousRevenue := "", "", ""
		if last.Available > 0 {
			previous = decimal(last.Occupancy())
			change = decimal(d.Occupancy().Sub(last.Occupancy()))
			previousRevenue = money(last.Room, currency)
		}
		section.Rows = append(section.Rows, []string{first.AddMonths(i).Format("2006-01"), basis,
			strconv.Itoa(d.Available), strconv.Itoa(d.Occupied), decimal(d.Occupancy()), previous, change, money(d.ADR(), currency),
			strconv.Itoa(d.Guests), money(d.Room, currency), money(d.Room.Add(d.Extras), currency), previousRevenue})
	}
	return section
}

func Performance(ctx context.Context, properties []PropertyAccess, f reports.Filters, byDate bool) ([]reports.Section, error) {
	currency := groupCurrency(properties)
	section := reports.Section{Columns: groupColumns("Property", "Available", "Occupied", "Complimentary", "Occupancy %", "ADR", "RevPAR", "Guests", "Room revenue", "Extra charges", "Tax", "Receipts"), Rows: [][]string{}}
	if byDate {
		section.Columns[0].Label = "Date"
	}
	for _, i := range []int{5, 6, 8, 9, 10, 11} {
		currencyHeading(&section.Columns[i], currency)
	}
	if len(properties) == 0 {
		return []reports.Section{section}, nil
	}
	total := reports.RoomDay{}
	byDay := map[date.Date]reports.RoomDay{}
	for _, p := range properties {
		data, err := performanceDays(ctx, p, f)
		if err != nil {
			return nil, err
		}
		part := reports.RoomDay{}
		for _, d := range data {
			part.Add(d)
			if byDate {
				point := byDay[d.Day]
				point.Add(d)
				byDay[d.Day] = point
			}
		}
		if !byDate {
			section.Rows = append(section.Rows, performanceRow(p.Name, part, currency))
		}
		total.Add(part)
	}
	if byDate {
		for d := f.From; !f.To.Before(d); d = d.AddDays(1) {
			if row, ok := byDay[d]; ok {
				section.Rows = append(section.Rows, performanceRow(d.String(), row, currency))
			}
		}
	}
	section.Totals = performanceRow("All properties", total, currency)
	return []reports.Section{section}, nil
}

func performanceDays(ctx context.Context, p PropertyAccess, f reports.Filters) ([]reports.RoomDay, error) {
	start := core.MonthStart(f.From)
	months := monthOffset(start, f.To) + 1
	days, err := MonthForecast(ctx, p, start, months)
	if err != nil {
		return nil, err
	}
	return slices.DeleteFunc(days, func(d reports.RoomDay) bool { return d.Day.Before(f.From) || f.To.Before(d.Day) }), nil
}

func performanceRow(label string, d reports.RoomDay, currency string) []string {
	return []string{label, strconv.Itoa(d.Available), strconv.Itoa(d.Occupied), strconv.Itoa(d.Complimentary), decimal(d.Occupancy()),
		money(d.ADR(), currency), money(d.RevPAR(), currency), strconv.Itoa(d.Guests), money(d.Room, currency),
		money(d.Extras, currency), money(d.Tax, currency), money(d.Receipts, currency)}
}

func groupColumns(labels ...string) []reports.Column {
	out := make([]reports.Column, len(labels))
	for i, label := range labels {
		out[i] = reports.Column{Label: label, Numeric: i > 0}
	}
	return out
}

func groupCurrency(properties []PropertyAccess) string {
	if len(properties) == 0 {
		return ""
	}
	currency := properties[0].Currency
	for _, p := range properties {
		if p.Currency != currency {
			return ""
		}
	}
	return currency
}

func currencyHeading(column *reports.Column, currency string) {
	if currency != "" {
		column.Label += " (" + currency + ")"
	}
}

func money(amount numeric.Decimal, currency string) string {
	if currency == "" {
		return ""
	}
	return decimal(amount)
}

func decimal(amount numeric.Decimal) string { return amount.Round(2).String() }

func monthOffset(first, day date.Date) int {
	return (day.Year-first.Year)*12 + int(day.Month-first.Month)
}
