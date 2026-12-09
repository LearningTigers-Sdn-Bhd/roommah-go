package reports

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/numeric"

	"app/models"
)

type Report struct {
	Key        string `json:"key"`
	Title      string `json:"title"`
	Category   string `json:"category"`
	Days       int    `json:"days"`
	CodeFilter bool   `json:"codeFilter"`
	load       func(context.Context, *models.Property, Filters) ([]Section, error)
}

type Filters struct {
	Tab              RoomBooksTab `json:"tab,omitempty"`
	FacilityTab      string       `json:"facility_tab,omitempty"`
	FacilityIDs      []int64      `json:"facility_ids,omitempty"`
	FacilityStatuses []string     `json:"facility_statuses,omitempty"`
	MarketSegment    bool         `json:"market_segment"`
	SalesPerson      bool         `json:"sales_person"`
	From             date.Date    `json:"from"`
	To               date.Date    `json:"to"`
	Code             string       `json:"code"`
	Group            string       `json:"group"`
	Refunds          bool         `json:"refunds"`
	Staff            int64        `json:"staff"`
	Search           string       `json:"search"`
	RowKeys          []string     `json:"row_keys,omitempty"`
}

type Column struct {
	Label   string `json:"label"`
	Numeric bool   `json:"numeric"`
	Money   bool   `json:"-"`
	sum     bool
}

type Section struct {
	PropertyCode     string            `json:"propertyCode,omitempty"`
	BookingColumn    *int              `json:"bookingColumn,omitempty"`
	BookingIDs       map[string]int64  `json:"bookingIds,omitempty"`
	FirstColumnLinks map[string]string `json:"firstColumnLinks,omitempty"`
	Title            string            `json:"title"`
	Columns          []Column          `json:"columns"`
	Rows             [][]string        `json:"rows"`
	Totals           []string          `json:"totals,omitempty"`
	Note             string            `json:"note,omitempty"`
	EmptyMessage     string            `json:"emptyMessage,omitempty"`
}

type Result struct {
	Report   Report    `json:"report"`
	Filters  Filters   `json:"filters"`
	Sections []Section `json:"sections"`
	Charts   []Chart   `json:"charts,omitempty"`
}

func Catalog() []Report {
	return []Report{
		{"arrivals", "Arrivals", "Guest list", 31, false, stayMovements("arrivals")},
		{"departures", "Departures", "Guest list", 31, false, stayMovements("departures")},
		{"in-house", "In-house", "Guest list", 1, false, stayMovements("in-house")},
		{"checked-out", "Checked out", "Guest list", 31, false, stayMovements("checked-out")},
		{"occupancy", "Occupancy, ADR and RevPAR", "Revenue", 366, false, roomStatistics(false)},
		{"history-forecast", "History and forecast", "Revenue", 366, false, roomStatistics(true)},
		{"rooms-on-books", "Rooms on books", "Revenue", 366, false, roomsOnBooks},
		{"daily-revenue", "Daily revenue", "Revenue", 366, false, ledgerSummary("daily-revenue")},
		{"revenue", "Revenue by transaction code", "Revenue", 366, false, ledgerSummary("revenue")},
		{"tax", "Tax", "Revenue", 366, false, ledgerSummary("tax")},
		{"daily-charges", "Daily charges", "Revenue", 31, false, ledgerLines(true)},
		{ArAgingKey, ArAgingTitle, "Finance", 1, false, arAgingReport},
		{"payments", "Payments", "Finance", 366, false, paymentReport},
		{AgentPaymentsKey, AgentPaymentsTitle, "Finance", 1, false, agentPaymentsReport},
		{"outstanding-balance", "Outstanding balance", "Finance", 1, false, balances(false)},
		{"deposit-liability", "Deposit liability", "Finance", 1, false, balances(true)},
		{"folio-ledger", "Folio ledger", "Finance", 31, true, ledgerLines(false)},
		{"booking-changes", "Booking changes", "Reservations", 366, false, bookingChanges},
		{"booking-performance", "Booking performance", "Reservations", 366, false, bookingPerformance},
		{"house-status", "House status", "Operations", 1, false, houseStatus},
		{"housekeeping-log", "Housekeeping log", "Operations", 31, false, activityReport("housekeeping-log")},
		{"housekeeping-tasks", "Housekeeping tasks", "Operations", 1, false, housekeepingTasks},
		{FacilityBookingsKey, FacilityBookingsTitle, "Operations", 31, false, facilityBookingsReport},
		{MealCountsKey, MealCountsTitle, "Kitchen", 31, false, mealCountsReport},
		{"night-audit-history", "Night audit history", "Audit", 366, false, nightAuditHistory},
		{"night-audit-packet", "Night audit packet", "Audit", 1, false, nightAuditPacket},
		{"activity-log", "Activity log", "Audit", 31, false, activityReport("activity-log")},
	}
}

func Find(key string) (Report, bool) {
	for _, report := range Catalog() {
		if report.Key == key {
			return report, true
		}
	}
	return Report{}, false
}

func Build(ctx context.Context, property *models.Property, report Report, filters Filters) (Result, error) {
	if filters.To.Before(filters.From) || filters.From.DaysUntil(filters.To)+1 > report.Days {
		return Result{}, ErrReportRangeTooBig
	}
	sections, err := report.load(ctx, property, filters)
	if err != nil {
		return Result{}, fmt.Errorf("build %s report: %w", report.Key, err)
	}
	for i := range sections {
		section := &sections[i]
		if section.Totals == nil {
			section.Totals = sumColumns(section.Columns, section.Rows)
		}
		labelMoneyColumns(section, property.Currency)
	}
	return Result{Report: report, Filters: filters, Sections: sections, Charts: reportCharts(report.Key, property.Currency, filters, sections)}, nil
}

func PaginateSections(sections []Section, page, limit int) (int, int) {
	pages := 1
	for _, section := range sections {
		pages = max(pages, (len(section.Rows)+limit-1)/limit)
	}
	page = min(max(1, page), pages)
	for i := range sections {
		s := &sections[i]
		start := min((page-1)*limit, len(s.Rows))
		s.Rows = s.Rows[start:min(start+limit, len(s.Rows))]
		if len(s.FirstColumnLinks) > 0 {
			links := make(map[string]string, len(s.Rows))
			for _, row := range s.Rows {
				if url, ok := s.FirstColumnLinks[row[0]]; ok {
					links[row[0]] = url
				}
			}
			s.FirstColumnLinks = links
		}
	}
	return page, pages
}

func labelMoneyColumns(section *Section, currency string) {
	for i := range section.Columns {
		if section.Columns[i].Money {
			section.Columns[i].Label += " (" + currency + ")"
		}
	}
}

func labels(names string) []Column {
	parts := strings.Split(names, "|")
	columns := make([]Column, len(parts))
	for i, part := range parts {
		columns[i] = Column{Label: part}
		switch prefix := part[0]; prefix {
		case '$', '#', '%', '=':
			columns[i] = Column{Label: part[1:], Numeric: true, Money: prefix == '$' || prefix == '=', sum: prefix == '$' || prefix == '#'}
		}
	}
	return columns
}

func sumColumns(columns []Column, rows [][]string) []string {
	totals := make([]string, len(columns))
	totals[0] = "Total"
	hasTotals := false
	for i, column := range columns {
		if !column.sum {
			continue
		}
		hasTotals = true
		var total numeric.Decimal
		for _, row := range rows {
			value, err := numeric.Parse(row[i])
			if err == nil {
				total = total.Add(value)
			}
		}
		if column.Money {
			totals[i] = total.Round(2).String()
		} else {
			totals[i] = total.String()
		}
	}
	if !hasTotals {
		return nil
	}
	return totals
}

func table(ctx context.Context, columns, query string, args ...any) ([]Section, error) {
	columnList := labels(columns)
	raw, err := db.Select[string](ctx, query, args...)
	if err != nil {
		return nil, err
	}
	rows := make([][]string, 0, len(raw))
	for _, value := range raw {
		row, err := decodeReportRow(value, len(columnList))
		if err != nil {
			return nil, err
		}
		for i, column := range columnList {
			if column.Money && row[i] != "" {
				value, err := numeric.Parse(row[i])
				if err != nil {
					return nil, err
				}
				row[i] = value.Round(2).String()
			}
		}
		rows = append(rows, row)
	}
	return []Section{{Columns: columnList, Rows: rows}}, nil
}

func decodeReportRow(value string, width int) ([]string, error) {
	var cells []json.RawMessage
	if err := json.Unmarshal([]byte(value), &cells); err != nil {
		return nil, err
	}
	if len(cells) != width {
		return nil, fmt.Errorf("report has %d columns and %d values", width, len(cells))
	}
	row := make([]string, width)
	for i, cell := range cells {
		if cell[0] == '"' {
			if err := json.Unmarshal(cell, &row[i]); err != nil {
				return nil, err
			}
		} else if string(cell) != "null" {
			row[i] = string(cell)
		}
	}
	return row, nil
}

func timestampRange(ctx context.Context, propertyID int64, f Filters) (string, time.Time, time.Time) {
	location, name := LoadPropertyLocation(ctx, propertyID)
	return name, localMidnight(f.From, location), localMidnight(f.To.AddDays(1), location)
}

func localMidnight(day date.Date, location *time.Location) time.Time {
	return time.Date(day.Year, day.Month, day.Day, 0, 0, 0, 0, location)
}
