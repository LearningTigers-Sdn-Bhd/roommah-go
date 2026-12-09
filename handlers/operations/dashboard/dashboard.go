package dashboard

import (
	"context"
	"net/http"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions/operations"
	"app/actions/reports"
	"app/guards"
	"app/models"
)

type tab string

const (
	today       tab = "today"
	performance tab = "performance"
)

type filters struct {
	Tab    tab                       `json:"tab"`
	Period reports.PerformancePreset `json:"period"`
	Month  string                    `json:"month"`
}

func Show(r *web.Request) *web.Response {
	prop := guards.CurrentProperty(r)
	canViewToday := guards.HasPermission(r, models.PermReservationsView)
	canViewPerformance := guards.HasPermission(r, models.PermReportsView)
	if !canViewToday && !canViewPerformance {
		return web.Abort(http.StatusForbidden)
	}
	query, _ := r.Query[filters]()
	props := inertia.Props{
		"canRunAudit":   guards.HasPermission(r, models.PermNightAuditRun),
		"currency":      prop.Currency,
		"dashboardUrl":  "/p/" + prop.Code + "/dashboard",
		"nightAuditUrl": "/p/" + prop.Code + "/night-audit",
	}
	if canViewToday && canViewPerformance {
		props["tabs"] = []models.EnumOption{
			{Value: string(performance), Label: "Performance"},
			{Value: string(today), Label: "Today"},
		}
	}
	if canViewPerformance && (query.Tab != today || !canViewToday) {
		props["tab"] = performance
		props["alert"] = inertia.Lazy(func(ctx context.Context) (*operations.DashboardAlert, error) {
			return operations.BuildDashboardAlert(ctx, prop)
		})
		props["performance"] = inertia.Defer(func(ctx context.Context) (reports.PerformanceSummary, error) {
			return reports.BuildPerformance(ctx, prop, query.Period, query.Month)
		})
		return inertia.Render("Dashboard/Show", props)
	}
	return showToday(r, prop, props)
}

func showToday(r *web.Request, prop *models.Property, props inertia.Props) *web.Response {
	canViewCleaning := guards.HasPermission(r, models.PermCleaningView)
	data, err := operations.BuildDashboard(r, prop, canViewCleaning)
	if err != nil {
		return web.Fail(err)
	}

	props["tab"] = today
	props["dashboard"] = data
	props["canManage"] = guards.HasPermission(r, models.PermReservationsManage)
	props["createUrl"] = "/p/" + prop.Code + "/stays/create"
	props["calendarUrl"] = "/p/" + prop.Code + "/calendar"
	props["staysUrl"] = "/p/" + prop.Code + "/stays"
	return inertia.Render("Dashboard/Show", props)
}
