package calendar

import (
	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	appmiddleware "app/middleware"
	"app/models"
)

type Query struct {
	Start string `json:"start"`
	Days  int    `json:"days"`
}

func Index(r *web.Request) *web.Response {
	prop := appmiddleware.CurrentProperty(r)
	q, _ := r.Query[Query]()

	start := prop.BusinessDate
	if q.Start != "" {
		if parsed, err := date.Parse(q.Start); err == nil {
			start = parsed
		}
	}
	days := q.Days
	if days == 0 {
		days = 14
	}

	cal, err := actions.BuildStayCalendar(r, prop, start, days)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Calendar/Index", inertia.Props{
		"calendar":            cal,
		"canManage":           appmiddleware.HasPermission(r, models.PermReservationsManage),
		"canOverrideRate":     appmiddleware.HasPermission(r, models.PermRatesOverride),
		"canBlock":            appmiddleware.HasPermission(r, models.PermUnitsBlock),
		"blockReasons":        models.UnitBlockReasonOptions(),
		"housekeepingOptions": models.HousekeepingStatusOptions(),
		"baseUrl":             "/p/" + prop.Code,
	})
}
