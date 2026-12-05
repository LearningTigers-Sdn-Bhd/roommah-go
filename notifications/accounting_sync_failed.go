package notifications

import (
	"go.laravel.com/notification"

	"app/models"
)

type AccountingSyncFailed struct {
	SyncID int64
	StaffEventPayload
}

func (n AccountingSyncFailed) Messages(_ *models.User) (notification.Messages, error) {
	return n.mailMessage(), nil
}
