package group

import (
	"context"
	"strconv"

	"go.laravel.com/db"

	"app/actions/core"
	"app/actions/reports"
)

func Dashboard(ctx context.Context, properties []PropertyAccess) ([]reports.Section, error) {
	today := reports.Section{Title: "Today by property",
		Columns: groupColumns("Property", "Business date", "Arrivals", "Departures", "Tonight occupied", "Tonight occupancy %", "New bookings"),
		Rows:    [][]string{},
	}
	for _, property := range properties {
		row, err := dashboardRow(ctx, property)
		if err != nil {
			return nil, err
		}
		today.Rows = append(today.Rows, row)
	}
	result := []reports.Section{today}
	if len(properties) == 0 {
		return result, nil
	}
	reporting := make([]PropertyAccess, 0, len(properties))
	for _, p := range properties {
		if p.Reports {
			reporting = append(reporting, p)
		}
	}
	if len(reporting) == 0 {
		return result, nil
	}
	first := core.MonthStart(reporting[0].BusinessDate)
	revenue, err := Performance(ctx, reporting, reports.Filters{From: first, To: first.AddMonths(1).AddDays(-1)}, false)
	if err != nil {
		return nil, err
	}
	revenue[0].Title = "This month"
	forecast, err := ForecastTables(ctx, reporting, first, 6)
	if err != nil {
		return nil, err
	}
	return append(append(result, revenue...), forecast...), nil
}

func dashboardRow(ctx context.Context, p PropertyAccess) ([]string, error) {
	row := []string{p.Name, p.BusinessDate.String(), "", "", "", "", ""}
	if p.Reservations {
		result, err := db.SelectOne[struct {
			Arrivals   int
			Departures int
			Booked     int
		}](ctx, `
			select count(*) filter(where arrival_date=? and status in ('confirmed','checked_in','checked_out')) as arrivals,
				count(*) filter(where departure_date=? and status in ('confirmed','checked_in','checked_out')) as departures,
				count(*) filter(where created_at::date=?) as booked
			from stays where property_id=? and not test_booking
				and (arrival_date=? or departure_date=? or created_at>=?::date)
		`, p.BusinessDate, p.BusinessDate, p.BusinessDate, p.ID, p.BusinessDate, p.BusinessDate, p.BusinessDate)
		if err != nil {
			return nil, err
		}
		row[2], row[3], row[6] = strconv.Itoa(result.Arrivals), strconv.Itoa(result.Departures), strconv.Itoa(result.Booked)
	}
	if p.Reports {
		property := p.Property()
		days, err := reports.RoomDays(ctx, &property, reports.Filters{From: p.BusinessDate, To: p.BusinessDate}, false)
		if err != nil {
			return nil, err
		}
		if len(days) > 0 {
			row[4], row[5] = strconv.Itoa(days[0].Occupied), decimal(days[0].Occupancy())
		}
	}
	return row, nil
}

func PropertyReports(ctx context.Context, properties []PropertyAccess, report reports.Report, f reports.Filters) ([]reports.Section, error) {
	out := make([]reports.Section, 0, len(properties))
	for _, access := range properties {
		p := access.Property()
		result, err := reports.Build(ctx, &p, report, f)
		if err != nil {
			return nil, err
		}
		for _, section := range result.Sections {
			if !access.Guests {
				for i, column := range section.Columns {
					if column.Label == "Guest" {
						for _, row := range section.Rows {
							row[i] = ""
						}
					}
				}
			}
			if section.Title != "" {
				section.Title = access.Name + " | " + section.Title
			} else {
				section.Title = access.Name
			}
			section.PropertyCode = access.Code
			if access.Reservations {
				if err := linkReportBookings(ctx, access.ID, report.Key, &section); err != nil {
					return nil, err
				}
			}
			out = append(out, section)
		}
	}
	return out, nil
}

func linkReportBookings(ctx context.Context, propertyID int64, key string, s *reports.Section) error {
	index := 0
	switch key {
	case "arrivals", "departures", "in-house", "checked-out":
	case "booking-changes":
		index = 2
	default:
		return nil
	}
	refs := make([]string, 0, len(s.Rows))
	for _, row := range s.Rows {
		refs = append(refs, row[index])
	}
	if len(refs) == 0 {
		return nil
	}
	bookings, err := db.Select[struct {
		ID        int64
		Reference string
	}](ctx,
		"select id,reference from stays where property_id=? and reference=any(?) and not test_booking", propertyID, refs)
	if err != nil {
		return err
	}
	s.BookingColumn = new(index)
	s.BookingIDs = make(map[string]int64, len(bookings))
	for _, b := range bookings {
		s.BookingIDs[b.Reference] = b.ID
	}
	return nil
}
