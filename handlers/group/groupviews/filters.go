package groupviews

import (
	"go.laravel.com/date"
	"go.laravel.com/web"

	"app/actions/core"
	"app/actions/group"
	"app/actions/reports"
	"app/models"
)

func loadForecast(r *web.Request, p *pageData) error {
	p.Title = "Forecast"
	p.Properties = p.Scope.Allowed(models.PermReportsView, p.Query.Property)
	if p.Query.Months == 0 {
		p.Query.Months = 6
	}
	if p.Query.Months < 1 || p.Query.Months > 24 {
		return reports.ErrReportRangeTooBig
	}
	start := core.MonthStart(today(r, p.Properties))
	if p.Query.From != "" {
		var err error
		start, err = date.Parse(p.Query.From + "-01")
		if err != nil {
			return reports.ErrReportDateInvalid
		}
	}
	p.Query.From = start.Format("2006-01")
	p.Query.To = start.AddMonths(p.Query.Months).AddDays(-1).String()
	var err error
	p.Sections, err = group.ForecastTables(r, p.Properties, start, p.Query.Months)
	return err
}

func loadReports(r *web.Request, p *pageData) error {
	p.Properties = p.Scope.Allowed(models.PermReportsView, p.Query.Property)
	p.Title = "Performance"
	days := 366
	report, known := reports.Find(p.Query.Report)
	if p.Surface == "property-reports" {
		p.Title = "Property reports"
		if p.Query.Report == "" {
			report, known = reports.Find("arrivals")
		}
		if !known || !reportAllowed(report.Key) {
			return group.ErrNotFound
		}
		p.Query.Report = report.Key
		days = report.Days
	} else if p.Query.Tab == "bookings" {
		report, _ = reports.Find("booking-changes")
	}
	end := today(r, p.Properties)
	start := end
	if p.Surface == "reports" && p.Query.Tab != "bookings" {
		start = core.MonthStart(end)
		end = start.AddMonths(1).AddDays(-1)
	}
	f := reports.Filters{Group: p.Query.Group}
	var err error
	if days == 1 && p.Query.From != "" {
		p.Query.To = p.Query.From
	}
	f.From, f.To, err = reports.ParseReportDateRange(p.Query.From, p.Query.To, start, end, days)
	if err != nil {
		return err
	}
	p.Query.From, p.Query.To = f.From.String(), f.To.String()
	if p.Surface == "property-reports" || p.Query.Tab == "bookings" {
		p.Sections, err = group.PropertyReports(r, p.Properties, report, f)
	} else {
		p.Sections, err = group.Performance(r, p.Properties, f, p.Query.Tab == "date")
	}
	return err
}

func loadTimeline(r *web.Request, p *pageData) error {
	p.Title = "Timeline"
	p.Properties = p.Scope.Allowed(models.PermReservationsView, p.Query.Property)
	start := today(r, p.Properties)
	from, to, err := reports.ParseReportDateRange(p.Query.From, p.Query.To, start, start.AddDays(13), 31)
	if err != nil {
		return err
	}
	p.Query.From, p.Query.To = from.String(), to.String()
	p.Timeline, err = group.TimelineRows(r, p.Properties, from, from.DaysUntil(to)+1)
	return err
}

func loadReservations(r *web.Request, p *pageData, export bool) error {
	p.Title = "Reservations"
	p.Properties = p.Scope.Allowed(models.PermReservationsView, p.Query.Property)
	f := group.ReservationFilters{Status: p.Query.Status, Search: p.Query.Search}
	if p.Query.From == "" && p.Query.Search == "" {
		p.Query.From = today(r, p.Properties).String()
	}
	if p.Query.From != "" {
		from, err := date.Parse(p.Query.From)
		if err != nil {
			return reports.ErrReportDateInvalid
		}
		f.From = &from
	}
	if p.Query.To != "" {
		to, err := date.Parse(p.Query.To)
		if err != nil {
			return reports.ErrReportDateInvalid
		}
		if f.From != nil && to.Before(*f.From) {
			return reports.ErrReportDateOrder
		}
		f.To = &to
	}
	limit, offset := 26, (p.Query.Page-1)*25
	if export {
		limit, offset = 5000, 0
	}
	rows, err := group.Reservations(r, p.Properties, f, limit, offset)
	if err != nil {
		return err
	}
	if export {
		p.Sections = reservationTables(rows)
		return nil
	}
	p.More = len(rows) > 25
	p.Reservations = rows[:min(len(rows), 25)]
	return nil
}

func groupReports() []reports.Report {
	out := []reports.Report{}
	for _, r := range reports.Catalog() {
		if reportAllowed(r.Key) {
			out = append(out, r)
		}
	}
	return out
}

func reportAllowed(key string) bool {
	switch key {
	case "arrivals", "departures", "in-house", "checked-out", "occupancy", "revenue", "daily-revenue", "tax", "payments",
		"outstanding-balance", "deposit-liability", "night-audit-history", "housekeeping-tasks", "booking-changes":
		return true
	default:
		return false
	}
}
