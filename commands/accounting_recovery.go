package commands

import (
	"context"
	"errors"

	"go.laravel.com/console"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions/accounting"
	"app/jobs"
	"app/models"
)

type RecoverAccountingJournals struct{}

func (*RecoverAccountingJournals) Name() string { return "accounting:recover" }

func (*RecoverAccountingJournals) Description() string {
	return "Queue closed dates that missed their Bukku dispatch"
}

func (*RecoverAccountingJournals) Run(ctx context.Context, _ *console.Console) error {
	dates, err := db.Select[models.BusinessDate](ctx, `
        select b.* from business_dates b join accounting_connections c on b.property_id = c.property_id
        where c.enabled and b.status = 'closed' and b.closed_at >= c.enabled_at
        and b.closed_at < ? - interval '5 minutes'
        and not exists (select 1 from accounting_syncs x where x.property_id = b.property_id and x.business_date_id = b.id)
        order by b.id limit 500
    `, date.Now(ctx))
	if err != nil {
		return err
	}
	var failed error
	for _, day := range dates {
		failed = errors.Join(failed, recoverJournal(ctx, day))
	}
	return failed
}

func recoverJournal(ctx context.Context, day models.BusinessDate) error {
	p, err := model.Find[models.Property](ctx, day.PropertyID)
	if err != nil {
		return err
	}
	enabled, err := accounting.Active(ctx, &p)
	if err != nil || !enabled {
		return err
	}
	connection, err := accounting.Connection(ctx, p.ID)
	if err != nil || !accounting.Ready(ctx, connection) {
		return err
	}
	return jobs.QueueDailyJournal(ctx, p.ID, day.ID)
}
