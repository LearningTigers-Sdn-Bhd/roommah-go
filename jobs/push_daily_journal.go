package jobs

import (
	"context"
	"time"

	"go.laravel.com/queue"

	"app/actions/accounting"
)

type PushDailyJournal struct {
	PropertyID     int64
	BusinessDateID int64
}

func (PushDailyJournal) JobOptions() queue.Options {
	return queue.Options{Tries: 3, Backoff: []time.Duration{time.Minute, 5 * time.Minute}}
}

func (j PushDailyJournal) Handle(ctx context.Context) error {
	return accounting.PushDailyJournal(ctx, j.PropertyID, j.BusinessDateID)
}

func QueueDailyJournal(ctx context.Context, propertyID, businessDateID int64) error {
	_, err := queue.Dispatch(ctx, PushDailyJournal{PropertyID: propertyID, BusinessDateID: businessDateID})
	return err
}
