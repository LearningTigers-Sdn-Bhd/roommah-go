package bookingplans

import (
	"context"
	"net/http"
	"strconv"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions/core"
	"app/guards"
	"app/models"
)

type OnlineRate struct {
	Bookable bool `json:"bookable_online"`
}

func Update(r *web.Request) *web.Response {
	prop := guards.CurrentProperty(r)
	id, err := strconv.ParseInt(r.PathValue("plan"), 10, 64)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	form, err := r.Bind[OnlineRate]()
	if err != nil {
		return web.Fail(err)
	}
	err = db.Transaction(r, func(ctx context.Context) error {
		plan, err := model.Query[models.RatePlan]().
			WhereEq("id", id).WhereEq("property_id", prop.ID).WhereEq("company_access", models.RatePlanEveryone).
			WhereNull("archived_at").LockForUpdate().First(ctx)
		if err != nil {
			return err
		}
		if _, err := db.Exec(ctx, "update rate_plans set bookable_online = ?, updated_at = now() where property_id = ? and id = ?", form.Bookable, prop.ID, id); err != nil {
			return err
		}
		return core.LogActivity(ctx, &prop.ID, models.CurrentUser(r), "booking-website.online-rate-updated", "rate_plan", plan.ID, map[string]any{"bookable_online": form.Bookable})
	})
	if db.IsNotFound(err) {
		return web.Abort(http.StatusNotFound)
	}
	if err != nil {
		return web.Fail(err)
	}
	return web.Back()
}
