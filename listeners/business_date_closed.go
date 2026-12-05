package listeners

import (
	"context"

	"go.laravel.com/model"

	"app/actions/accounting"
	"app/events"
	"app/jobs"
	"app/models"
)

func HandleBusinessDateClosed(ctx context.Context, row events.BusinessDateClosed) error {
	p, err := model.Find[models.Property](ctx, row.PropertyID)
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
	return jobs.QueueDailyJournal(ctx, p.ID, row.BusinessDateID)
}
