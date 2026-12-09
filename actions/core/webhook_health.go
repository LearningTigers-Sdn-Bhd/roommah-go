package core

import (
	"context"
	"fmt"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/notifications"
)

func updateWebhookHealth(ctx context.Context, sentTo models.WebhookEndpoint, succeeded bool, now time.Time, reason string) error {
	endpoint, err := WebhookEndpointQuery(sentTo.PropertyID).WhereEq("id", sentTo.ID).LockForUpdate().First(ctx)
	if err != nil || endpoint.URL != sentTo.URL || endpoint.IsActive != sentTo.IsActive {
		return err
	}
	if succeeded {
		if endpoint.FailingSince == nil {
			return nil
		}
		return model.Update(ctx, &endpoint, db.Values{"failing_since": nil})
	}
	if endpoint.FailingSince == nil {
		return model.Update(ctx, &endpoint, db.Values{"failing_since": now})
	}
	if !endpoint.IsActive || now.Sub(*endpoint.FailingSince) < 72*time.Hour {
		return nil
	}
	reason = "No successful delivery for three days. Latest result: " + reason
	if err := model.Update(ctx, &endpoint, db.Values{"is_active": false, "disabled_at": now, "disabled_reason": reason}); err != nil {
		return err
	}
	return notifyWebhookDisabled(ctx, endpoint, reason)
}

func notifyWebhookDisabled(ctx context.Context, endpoint models.WebhookEndpoint, reason string) error {
	owners, err := ActivePropertyOwners(ctx, endpoint.PropertyID)
	if err != nil || len(owners) == 0 {
		return err
	}
	prop, err := model.Find[models.Property](ctx, endpoint.PropertyID)
	if err != nil {
		return err
	}
	payload := notifications.StaffEventPayload{
		PropertyName: prop.Name,
		Title:        "Webhook endpoint disabled",
		Body:         fmt.Sprintf("%s was turned off. %s", endpoint.Name, reason),
		ActionLabel:  "Manage webhooks",
		ActionURL:    "/p/" + prop.Code + "/settings/webhooks",
	}
	return DispatchStaffNotification(ctx, prop.ID, nil, nil, models.NotifWebhookEndpointDisabled, owners, payload,
		notifications.WebhookEndpointDisabled{StaffEventPayload: payload})
}
