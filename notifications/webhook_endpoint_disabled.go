package notifications

import (
	"go.laravel.com/notification"

	"app/models"
)

type WebhookEndpointDisabled struct {
	StaffEventPayload
}

func (n WebhookEndpointDisabled) Messages(_ *models.User) (notification.Messages, error) {
	return n.mailMessage(), nil
}
