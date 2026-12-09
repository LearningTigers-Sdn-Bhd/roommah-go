package commands

import (
	"context"
	"time"

	"go.laravel.com/console"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/queue"

	"app/jobs"
)

type RecoverOutgoingWebhooks struct{}

func (*RecoverOutgoingWebhooks) Name() string { return "webhooks:recover" }
func (*RecoverOutgoingWebhooks) Description() string {
	return "Queue overdue outgoing webhook deliveries"
}

func (*RecoverOutgoingWebhooks) Run(ctx context.Context, _ *console.Console) error {
	// Leave time for the original job on a healthy queue before enqueueing a recovery job.
	type dueDelivery struct {
		ID         int64
		PropertyID int64
	}
	due, err := db.Select[dueDelivery](ctx, `
		select id, property_id from webhook_deliveries
		where next_attempt_at <= ?
		order by next_attempt_at, id limit 200
	`, date.Now(ctx).Add(-5*time.Minute))
	if err != nil {
		return err
	}
	for _, delivery := range due {
		if _, err := queue.Dispatch(ctx, jobs.DeliverOutgoingWebhook{PropertyID: delivery.PropertyID, DeliveryID: delivery.ID}); err != nil {
			return err
		}
	}
	return nil
}

type PruneOutgoingWebhooks struct{}

func (*PruneOutgoingWebhooks) Name() string { return "webhooks:prune" }
func (*PruneOutgoingWebhooks) Description() string {
	return "Prune outgoing webhook deliveries older than 30 days"
}

func (*PruneOutgoingWebhooks) Run(ctx context.Context, _ *console.Console) error {
	_, err := db.Table("webhook_deliveries").Where("created_at", "<", date.Now(ctx).AddDate(0, 0, -30)).Delete(ctx)
	return err
}
