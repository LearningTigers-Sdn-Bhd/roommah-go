package groupviews

import (
	"errors"
	"fmt"
	"net/http"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions/group"
	"app/actions/reports"
	"app/models"
)

type query struct {
	From     string `json:"from"`
	To       string `json:"to"`
	Months   int    `json:"months"`
	Group    string `json:"group"`
	Tab      string `json:"tab"`
	Report   string `json:"report"`
	Property string `json:"property"`
	Search   string `json:"search"`
	Status   string `json:"status"`
	Page     int    `json:"page"`
}

type pageData struct {
	Scope        group.Scope
	Properties   []group.PropertyAccess
	Query        query
	Surface      string
	Title        string
	Sections     []reports.Section
	Timeline     []group.Timeline
	Reservations []group.Reservation
	More         bool
}

func Show(r *web.Request) *web.Response {
	page, err := loadPage(r, false)
	if err != nil {
		return pageError(err)
	}
	if page.Surface == "property-reports" || (page.Surface == "reports" && page.Query.Tab == "bookings") {
		page.Sections, page.More = pageGroupTable(page.Sections, page.Query.Page)
	}
	return inertia.Render("Group/Show", inertia.Props{
		"group": page.Scope, "properties": page.Properties, "propertyOptions": propertyOptions(page), "query": page.Query, "surface": page.Surface, "title": page.Title,
		"sections": page.Sections, "timeline": page.Timeline, "reservations": page.Reservations, "more": page.More,
		"reports": groupReports(), "navigation": groupNavigation(page.Scope),
	})
}

func loadPage(r *web.Request, export bool) (pageData, error) {
	id, err := r.PathInt("group")
	if err != nil {
		return pageData{}, group.ErrNotFound
	}
	user := models.CurrentUser(r)
	if user == nil {
		return pageData{}, group.ErrNotFound
	}
	scope, err := group.Find(r, user.ID, id)
	if err != nil {
		return pageData{}, err
	}
	q, err := r.Query[query]()
	if err != nil {
		return pageData{}, reports.ErrReportDateInvalid
	}
	page := pageData{Scope: scope, Query: q, Surface: r.PathValue("surface")}
	if page.Surface == "" {
		page.Surface = "dashboard"
	}
	if page.Query.Page < 1 || page.Query.Page > 200 {
		page.Query.Page = 1
	}
	switch page.Surface {
	case "dashboard":
		page.Title = "Dashboard"
		page.Properties = scope.DashboardProperties()
		page.Sections, err = group.Dashboard(r, page.Properties)
	case "forecast":
		err = loadForecast(r, &page)
	case "reports", "property-reports":
		err = loadReports(r, &page)
	case "timeline":
		err = loadTimeline(r, &page)
	case "reservations":
		err = loadReservations(r, &page, export)
	default:
		return pageData{}, group.ErrNotFound
	}
	if err == nil && q.Property != "" && len(page.Properties) == 0 {
		return pageData{}, group.ErrNotFound
	}
	return page, err
}

func propertyOptions(page pageData) []group.PropertyAccess {
	switch page.Surface {
	case "reservations", "timeline":
		return page.Scope.Allowed(models.PermReservationsView, "")
	case "dashboard":
		return page.Properties
	default:
		return page.Scope.Allowed(models.PermReportsView, "")
	}
}

func groupNavigation(s group.Scope) []map[string]string {
	base := fmt.Sprintf("/g/%d", s.ID)
	out := []map[string]string{{"label": "Dashboard", "area": "Overview", "href": base + "/dashboard"}}
	if len(s.Allowed(models.PermReservationsView, "")) > 0 {
		out = append(out, map[string]string{"label": "Reservations", "area": "Overview", "href": base + "/reservations"}, map[string]string{"label": "Timeline", "area": "Overview", "href": base + "/timeline"})
	}
	if len(s.Allowed(models.PermReportsView, "")) > 0 {
		out = append(out, map[string]string{"label": "Forecast", "area": "Reports", "href": base + "/forecast"}, map[string]string{"label": "Performance", "area": "Reports", "href": base + "/reports"},
			map[string]string{"label": "Reports", "area": "Reports", "href": base + "/property-reports"})
	}
	return out
}

func pageError(err error) *web.Response {
	switch {
	case db.IsNotFound(err) || errors.Is(err, group.ErrNotFound):
		return web.Abort(http.StatusNotFound)
	case errors.Is(err, reports.ErrReportDateInvalid) || errors.Is(err, reports.ErrReportDateOrder) || errors.Is(err, reports.ErrReportRangeTooBig):
		return web.Invalid("from", err.Error())
	default:
		return web.Fail(err)
	}
}

func today(r *web.Request, properties []group.PropertyAccess) date.Date {
	if len(properties) > 0 {
		return properties[0].BusinessDate
	}
	return date.Today(r)
}

func pageGroupTable(sections []reports.Section, page int) ([]reports.Section, bool) {
	const size = 50
	offset, remaining := (page-1)*size, size
	out := make([]reports.Section, 0, len(sections))
	more := false
	for _, section := range sections {
		if len(section.Rows) == 0 {
			if page == 1 {
				out = append(out, section)
			}
			continue
		}
		if offset >= len(section.Rows) {
			offset -= len(section.Rows)
			continue
		}
		if remaining == 0 {
			more = true
			break
		}
		end := min(offset+remaining, len(section.Rows))
		more = more || end < len(section.Rows)
		section.Rows = section.Rows[offset:end]
		remaining -= len(section.Rows)
		offset = 0
		out = append(out, section)
	}
	return out, more
}
