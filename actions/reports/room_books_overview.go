package reports

import (
	"context"
	"strconv"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/numeric"

	"app/models"
)

type bookingImpact struct {
	Rooms, Nights int
	Revenue       numeric.Decimal
}

func (p *bookingImpact) add(other bookingImpact) {
	p.Rooms += other.Rooms
	p.Nights += other.Nights
	p.Revenue = p.Revenue.Add(other.Revenue)
}

func (p bookingImpact) cells(label string) []string {
	return []string{label, strconv.Itoa(p.Rooms), strconv.Itoa(p.Nights), p.Revenue.Round(2).String(), ratio(p.Revenue, absNights(p.Nights)).Abs().String()}
}

func absNights(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

func roomBooksOverview(ctx context.Context, prop *models.Property, f Filters) ([]Section, error) {
	changes, err := roomBooksChangeRows(ctx, prop, f)
	if err != nil {
		return nil, err
	}
	days, err := bookedRoomDays(ctx, prop.ID, prop.BusinessDate, prop.BusinessDate.AddDays(29))
	if err != nil {
		return nil, err
	}
	recent, err := bookRecentDays(ctx, prop)
	if err != nil {
		return nil, err
	}
	return []Section{bookChangeImpact(changes, true), bookPace(days), recent, bookPickup(changes)}, nil
}

func bookChangeImpact(changes []bookedChange, detail bool) Section {
	section := Section{Title: "Impact of changes", Columns: labels("Change|#Rooms|#Room nights|$Revenue|=ARR"), Rows: [][]string{}, Totals: []string{}}
	totals := make(map[roomBookChangeKind]bookingImpact)
	for _, entry := range changes {
		row := bookingImpact{Nights: entry.NightChange}
		if entry.RevenueChange != nil {
			row.Revenue = *entry.RevenueChange
		}
		switch entry.Kind {
		case bookChangeNew:
			row.Rooms = 1
		case bookChangeCancel, bookChangeNoShow:
			row.Rooms = -1
		}
		current := totals[entry.Kind]
		current.add(row)
		totals[entry.Kind] = current
	}
	var net bookingImpact
	for _, kind := range bookChangeLabels {
		impact := totals[kind.kind]
		if detail {
			section.Rows = append(section.Rows, impact.cells(kind.label))
		}
		net.add(impact)
	}
	section.Rows = append(section.Rows, net.cells("Net"))
	return section
}

func bookPace(days []bookedRoomDay) Section {
	section := Section{Title: "Pace", Columns: labels("Period|#Room nights|%Rooms per day|%Occupancy %"), Rows: [][]string{}, Totals: []string{}}
	periods := []struct {
		label      string
		first, end int
	}{
		{"Next 10 days", 0, 10}, {"Days 11–20", 10, 20}, {"Days 21–30", 20, 30}, {"Next 30 days", 0, 30},
	}
	for _, period := range periods {
		var nights, supply int
		for _, day := range days[period.first:period.end] {
			nights += day.Occupied
			supply += day.Available
		}
		count := numeric.FromInt(int64(nights))
		section.Rows = append(section.Rows, []string{period.label, strconv.Itoa(nights), ratio(count, period.end-period.first).String(),
			ratio(count.Mul(numeric.FromInt(100)), supply).String()})
	}
	return section
}

func bookRecentDays(ctx context.Context, prop *models.Property) (Section, error) {
	type recent struct {
		BusinessDate   date.Date
		UnitsSold      int
		UnitsAvailable int
	}
	rows, err := db.Select[recent](ctx, `
		select business_date, units_sold, units_available from daily_statistics
		where property_id = ? and business_date between ? and ? order by business_date desc
	`, prop.ID, prop.BusinessDate.AddDays(-10), prop.BusinessDate.AddDays(-1))
	section := Section{Title: "Last 10 days", Columns: labels("Date|#Units sold|%Occupancy %"), Rows: [][]string{}, Totals: []string{}}
	for _, day := range rows {
		section.Rows = append(section.Rows, []string{day.BusinessDate.String(), strconv.Itoa(day.UnitsSold),
			ratio(numeric.FromInt(int64(day.UnitsSold)*100), day.UnitsAvailable).String()})
	}
	return section, err
}

func bookPickup(changes []bookedChange) Section {
	section := Section{Title: "Pick-up by length of stay", Columns: labels("Stay length|#Rooms|#Room nights|$Revenue|=ARR"), Rows: [][]string{}, Totals: []string{}}
	var groups [4]bookingImpact
	for _, change := range changes {
		if change.Kind != bookChangeNew {
			continue
		}
		size := change.NightChange
		switch {
		case size <= 3:
			groups[0].add(bookingImpact{1, size, change.Revenue})
		case size <= 7:
			groups[1].add(bookingImpact{1, size, change.Revenue})
		case size <= 10:
			groups[2].add(bookingImpact{1, size, change.Revenue})
		default:
			groups[3].add(bookingImpact{1, size, change.Revenue})
		}
	}
	for i, label := range []string{"1–3", "4–7", "8–10", "11+"} {
		section.Rows = append(section.Rows, groups[i].cells(label))
	}
	return section
}
