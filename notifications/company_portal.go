package notifications

import (
	"go.laravel.com/notification"

	"app/models"
)

type CompanyPortalEvent struct {
	StaffEventPayload
}

func (n CompanyPortalEvent) Messages(_ *models.User) (notification.Messages, error) {
	return n.mailMessage(), nil
}
