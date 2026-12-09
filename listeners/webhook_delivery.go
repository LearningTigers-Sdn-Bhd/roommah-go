package listeners

import (
	"context"

	"go.laravel.com/queue"

	"app/actions/core"
	"app/events"
	"app/jobs"
	"app/models"
)

func QueueWebhookDelivery(ctx context.Context, e events.WebhookDeliveryReady) error {
	_, err := queue.Dispatch(ctx, jobs.DeliverOutgoingWebhook{PropertyID: e.PropertyID, DeliveryID: e.DeliveryID})
	return err
}

func QueueWebhookWelcome(ctx context.Context, e events.StayWebhookWelcomeNeeded) error {
	_, err := queue.Dispatch(ctx, jobs.SendStayWebhookWelcome{PropertyID: e.PropertyID, StayID: e.StayID})
	return err
}

func RecordAIEscalationWebhook(ctx context.Context, e events.AIEscalated) error {
	return core.RecordWebhook(ctx, e.PropertyID, models.WebhookAIEscalated, map[string]any{
		"thread": map[string]any{"id": e.ThreadID, "place": e.Place, "status": "escalated",
			"reservation_id": e.ReservationID, "escalated_at": e.EscalatedAt},
		"summary": e.Summary,
	})
}
