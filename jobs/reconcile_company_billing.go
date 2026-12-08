package jobs

import (
	"context"
	"strconv"
	"time"

	"go.laravel.com/queue"

	"app/actions/accounting"
)

type ReconcileCompanyBilling struct {
	PropertyID int64
}

func (j ReconcileCompanyBilling) DebounceID() string {
	return strconv.FormatInt(j.PropertyID, 10)
}

func (ReconcileCompanyBilling) JobOptions() queue.Options {
	return queue.Options{Timeout: 5 * time.Minute, RetryFor: 15 * time.Minute,
		Backoff: []time.Duration{30 * time.Second, time.Minute}, DebounceFor: 2 * time.Second, MaxWait: 15 * time.Second}
}

func (j ReconcileCompanyBilling) Handle(ctx context.Context) error {
	_, err := accounting.ReconcileCompanyBilling(ctx, j.PropertyID)
	return err
}
