package accountingsyncretries

import (
	"context"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions/accounting"
	"app/actions/core"
	"app/guards"
	"app/handlers/settings/accountingconnections"
	"app/jobs"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	p := guards.CurrentProperty(r)
	id, err := r.PathInt("sync")
	if err != nil {
		return web.Fail(err)
	}
	row, err := accounting.FindSync(r, p.ID, id)
	if err != nil {
		return web.Fail(err)
	}
	location := accountingconnections.Path(p) + "/history"
	if row.Status.Final() {
		return web.Redirect(location)
	}
	c, err := accounting.Connection(r, p.ID)
	if err != nil {
		return web.Fail(err)
	}
	if !accounting.Ready(r, c) {
		return web.Invalid("accounting", accounting.ErrConnection.Error())
	}
	err = db.Transaction(r, func(ctx context.Context) error {
		if err := core.LogActivity(ctx, &p.ID, models.CurrentUser(r), "accounting.retry_queued", "accounting_sync", id, nil); err != nil {
			return err
		}
		return jobs.QueueDailyJournal(ctx, p.ID, row.BusinessDateID)
	})
	if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Journal retry queued.")
	return web.Redirect(location)
}
