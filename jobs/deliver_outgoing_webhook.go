package jobs

import (
	"context"
	"time"

	"go.laravel.com/queue"

	"app/actions/core"
	"app/actions/ledger"
)

type DeliverOutgoingWebhook struct {
	PropertyID int64
	DeliveryID int64
}

func (DeliverOutgoingWebhook) JobOptions() queue.Options {
	return queue.Options{RetryFor: 24 * time.Hour, Backoff: []time.Duration{time.Minute}, Timeout: 20 * time.Second}
}

func (j DeliverOutgoingWebhook) Handle(ctx context.Context) error {
	delay, err := core.AttemptWebhook(ctx, j.PropertyID, j.DeliveryID)
	if err != nil {
		return err
	}
	if delay > 0 {
		return queue.Release(delay)
	}
	return nil
}

type SendStayWebhookWelcome struct {
	PropertyID int64
	StayID     int64
}

func (SendStayWebhookWelcome) JobOptions() queue.Options {
	return queue.Options{RetryFor: 45 * time.Minute, Backoff: []time.Duration{time.Minute}}
}

func (j SendStayWebhookWelcome) Handle(ctx context.Context) error {
	delay, err := ledger.RecordStayWelcomeWebhook(ctx, j.PropertyID, j.StayID)
	if err != nil {
		return err
	}
	if delay > 0 {
		return queue.Release(delay)
	}
	return nil
}
