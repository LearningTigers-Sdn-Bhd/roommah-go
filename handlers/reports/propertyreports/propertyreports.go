package propertyreports

import (
	"net/http"
	"slices"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/feature"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions/reports"
	"app/features"
	"app/guards"
	"app/handlers/reports/reportdownloads"
	"app/models"
)

type query struct {
	Tab           string   `json:"tab"`
	Facilities    string   `json:"facilities"`
	Statuses      string   `json:"statuses"`
	MarketSegment bool     `json:"market_segment"`
	SalesPerson   bool     `json:"sales_person"`
	Format        string   `json:"format"`
	From          string   `json:"from"`
	To            string   `json:"to"`
	Code          string   `json:"code"`
	Group         string   `json:"group"`
	Staff         int64    `json:"staff"`
	Refunds       bool     `json:"refunds"`
	Search        string   `json:"search"`
	Page          int      `json:"page"`
	Print         bool     `json:"print"`
	RowKeys       []string `json:"row_keys"`
}

func Index(r *web.Request) *web.Response {
	prop := guards.CurrentProperty(r)
	catalog := reports.Catalog()
	if !guards.HasPermission(r, models.PermCompanyView) {
		catalog = slices.DeleteFunc(catalog, func(report reports.Report) bool { return report.Key == reports.ArAgingKey })
	}
	if active, err := feature.For(prop).Active(r, features.Facilities); err != nil || !active {
		catalog = slices.DeleteFunc(catalog, func(report reports.Report) bool { return report.Key == reports.FacilityBookingsKey })
	}
	return inertia.Render("Reports/Index", inertia.Props{
		"catalog": catalog,
		"baseUrl": "/p/" + prop.Code + "/reports",
	})
}

func Show(r *web.Request) *web.Response {
	property := guards.CurrentProperty(r)
	report, ok := reports.Find(r.PathValue("report"))
	if !ok {
		return web.Abort(http.StatusNotFound)
	}
	if report.Key == reports.ArAgingKey {
		if !guards.HasPermission(r, models.PermCompanyView) {
			return web.Abort(http.StatusForbidden)
		}
		return web.Redirect("/p/" + property.Code + "/finance/city-ledger/aging")
	}
	if report.Key == reports.FacilityBookingsKey {
		if active, fErr := feature.For(property).Active(r, features.Facilities); fErr != nil || !active {
			return web.Abort(http.StatusNotFound)
		}
	}
	q, err := r.Query[query]()
	if err != nil || q.Page < 0 {
		return web.Invalid("from", "Enter valid report filters.")
	}
	f, err := reportFilters(report, property, q)
	if err != nil {
		return web.Invalid("from", err.Error())
	}
	result, err := reports.Build(r, property, report, f)
	if err != nil {
		return web.Fail(err)
	}
	pageSize := 50
	if report.Key == "activity-log" {
		pageSize = 25
	}
	page, pages := 1, 1
	if !q.Print && result.Filters.Tab != reports.RoomBooksChanges {
		page, pages = reports.PaginateSections(result.Sections, q.Page, pageSize)
	}
	props := inertia.Props{
		"result":       result,
		"baseUrl":      "/p/" + property.Code + "/reports",
		"propertyName": property.Name,
		"page":         page,
		"pages":        pages,
		"print":        q.Print,
	}
	if report.Key == reports.MealCountsKey || report.Key == reports.FacilityBookingsKey {
		props["presets"] = reports.MealCountsPresets(property.BusinessDate)
	}
	if report.Key == reports.FacilityBookingsKey {
		options, showTabs, err := reports.FacilityReportOptions(r, property.ID, f.FacilityTab)
		if err != nil {
			return web.Fail(err)
		}
		props["facilityReport"] = map[string]any{
			"tab": f.FacilityTab, "showTabs": showTabs, "options": options,
			"facilities": q.Facilities, "statuses": f.FacilityStatuses,
		}
	}
	return inertia.Render("Reports/Show", props)
}

func reportFilters(report reports.Report, p *models.Property, q query) (reports.Filters, error) {
	start, end := p.BusinessDate, p.BusinessDate
	var tab reports.RoomBooksTab
	if report.Key == "rooms-on-books" {
		tab = reports.ParseRoomBooksTab(q.Tab)
		if tab == reports.RoomBooksGrid {
			end = start.AddDays(14)
		}
	}
	if report.Key == "night-audit-packet" {
		start, end = start.AddDays(-1), end.AddDays(-1)
	}
	if report.Days == 366 && report.Category == "Revenue" && report.Key != "rooms-on-books" {
		start.Day = 1
	}
	if report.Key == "history-forecast" && q.From == "" && q.To == "" {
		end = date.Date{Year: start.Year, Month: start.Month, Day: 1}.AddMonths(1).AddDays(-1)
	}
	if report.Days == 1 && q.From != "" {
		q.To = q.From
	}
	if q.From != "" && q.To == "" {
		q.To = q.From
	}
	from, to, err := reports.ParseReportDateRange(q.From, q.To, start, end, report.Days)
	if err != nil {
		return reports.Filters{}, err
	}
	f := reports.Filters{From: from, To: to, Tab: tab}
	if report.Key == "arrivals" {
		f.MarketSegment = q.MarketSegment
		f.SalesPerson = q.SalesPerson
	}
	if report.Key == "booking-performance" && (q.Group == "market-segment" || q.Group == "sales-person") {
		f.Group = q.Group
	}
	if report.CodeFilter {
		f.Code = strings.TrimSpace(q.Code)
	}
	if report.Key == "activity-log" {
		f.Search = strings.TrimSpace(q.Search)
	}
	if report.Key == "payments" {
		f.Refunds, f.Staff = q.Refunds, q.Staff
		if q.Group == "staff" {
			f.Group = "staff"
		}
	}
	if q.Group == "month" && report.Category == "Revenue" {
		f.Group = "month"
	}
	if report.Key == reports.MealCountsKey && len(q.RowKeys) > 0 {
		f.RowKeys = q.RowKeys
	}
	if report.Key == reports.FacilityBookingsKey {
		f.FacilityTab = reports.ParseFacilityTab(q.Tab)
		f.FacilityIDs = reports.ParseFacilityIDs(q.Facilities)
		f.FacilityStatuses = reports.ParseFacilityStatuses(q.Statuses)
	}
	return f, nil
}

func Store(r *web.Request) *web.Response {
	property := guards.CurrentProperty(r)
	report, ok := reports.Find(r.PathValue("report"))
	if !ok {
		return web.Abort(http.StatusNotFound)
	}
	if report.Key == reports.ArAgingKey {
		return web.Abort(http.StatusNotFound)
	}
	if report.Key == reports.FacilityBookingsKey {
		if active, fErr := feature.For(property).Active(r, features.Facilities); fErr != nil || !active {
			return web.Abort(http.StatusNotFound)
		}
	}
	q, err := r.Bind[query]()
	if err != nil {
		return web.Invalid("from", "Enter valid report filters.")
	}
	f, err := reportFilters(report, property, q)
	if err != nil {
		return web.Invalid("from", err.Error())
	}
	if f.Tab == reports.RoomBooksOverview {
		return web.Invalid("tab", "Choose On the books or Changes to export.")
	}
	result, err := reports.Build(r, property, report, f)
	if err != nil {
		return web.Fail(err)
	}
	return reportdownloads.Send(r, property, reportdownloads.Download{
		Key: report.Key, Title: report.Title, Format: q.Format,
		From: f.From, To: f.To, Sections: result.Sections,
	})
}
