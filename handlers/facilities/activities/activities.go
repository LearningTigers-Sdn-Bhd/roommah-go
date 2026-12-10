// Package activities renders the Activity Calendar: the week board and the Day view run sheet.
package activities

import (
	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions/operations"
	"app/guards"
	"app/handlers/facilities/facilityresponses"
	"app/models"
)

type query struct {
	Date string `json:"date"`
	View string `json:"view"`
}

func Index(r *web.Request) *web.Response {
	prop := guards.CurrentProperty(r)
	q, _ := r.Query[query]()
	day := prop.BusinessDate
	if q.Date != "" {
		if parsed, err := date.Parse(q.Date); err == nil {
			day = parsed
		}
	}
	view, build := "week", operations.BuildActivityWeek
	if q.View == "day" {
		view, build = "day", operations.BuildActivityRunSheet
	}
	sheet, err := build(r, prop, day)
	if err != nil {
		return web.Fail(err)
	}
	base := facilityresponses.Base(r)
	return inertia.Render("Operations/Activities", inertia.Props{
		"sheet":        sheet,
		"view":         view,
		"businessDate": prop.BusinessDate.String(),
		"canAssign":    guards.HasPermission(r, models.PermFacilitiesBook),
		"canReport":    guards.HasPermission(r, models.PermReportsView),
		"urls": map[string]string{
			"index":  base + "/activities",
			"report": base + "/reports/facility-bookings",
		},
	})
}
