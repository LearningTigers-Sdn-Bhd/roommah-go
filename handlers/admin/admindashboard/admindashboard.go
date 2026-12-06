package admindashboard

import (
	"context"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions/platform"
)

func Show(r *web.Request) *web.Response {
	return inertia.Render("Admin/Dashboard", inertia.Props{
		"todo": inertia.Defer(func(ctx context.Context) ([]platform.DashboardTodo, error) {
			return platform.DashboardTasks(ctx)
		}),
		"summary": inertia.Defer(summary),
	})
}

func summary(ctx context.Context) (map[string]any, error) {
	statuses, recent, err := platform.DashboardProperties(ctx)
	if err != nil {
		return nil, err
	}
	growth, commissions, payouts, err := platform.DashboardTrends(ctx)
	if err != nil {
		return nil, err
	}
	return map[string]any{"statuses": statuses, "recent": recent, "growth": growth, "commissions": commissions, "payouts": payouts}, nil
}
