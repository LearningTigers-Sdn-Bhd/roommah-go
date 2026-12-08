package operations

import (
	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions/operations"
	"app/guards"
	"app/models"
)

type Query struct {
	Tab  string `json:"tab"`
	Date string `json:"date"`
}

func Index(r *web.Request) *web.Response {
	prop := guards.CurrentProperty(r)
	q, _ := r.Query[Query]()

	target := prop.BusinessDate
	if q.Date != "" {
		if parsed, err := date.Parse(q.Date); err == nil {
			target = parsed
		}
	}

	data, err := operations.BuildDailyOperations(r, prop, q.Tab, target)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Operations/Index", inertia.Props{
		"operations":        data,
		"canOverrideCredit": guards.HasPermission(r, models.PermCompanyCreditOverride),
		"canManage":         guards.HasPermission(r, models.PermReservationsManage),
		"baseUrl":           "/p/" + prop.Code,
	})
}
